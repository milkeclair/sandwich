import { playback } from "../audio";
import { identifier } from "../identifier";
import type { Services, Target } from "../sessionActions";
import type { Connection } from "../sessionState";
import type { Attempt, Device, Previous, Resume } from "../sessionTypes";

import { query } from "./query";
import { statusText } from "./status";
import { trayMode } from "./trayMode";

type CheckOptions = {
	connection: Pick<Connection, "opening">;
	request: Services["request"];
	finish: Services["finish"];
	start: Services["start"];
};

function prepare(
	connection: Pick<Connection, "cancelled" | "listening" | "opening" | "sound">,
	{ attempt, tray }: { attempt: Attempt; tray: Services["tray"] },
) {
	const { role, resume } = attempt;
	const previous = connection.cancelled;

	if (role === "host") {
		connection.listening = true;
	} else if (role === "viewer") {
		query("#outcome").textContent = "";
		connection.cancelled = undefined;
	}

	connection.opening = attempt;
	tray(trayMode(role, resume));

	if (role === "viewer" && !resume) {
		connection.sound = playback(query("#sound"));
	}

	query("#home").hidden = true;
	query("#end").hidden = false;
	statusText("端末鍵を確認中です。");

	return previous;
}

function selected(
	devices: Device[],
	{
		previous,
		target,
	}: {
		previous?: Pick<Previous, "key" | "binding">;
		target: string | undefined;
	},
) {
	// 取り消した要求は再送しない。利用者が同じ登録先を選び直したときだけ受付再開を待つ。

	return devices.find(
		(item) =>
			item.id === target &&
			item.key === previous?.key &&
			item.binding === previous?.binding,
	);
}

function lookup(
	request: Services["request"],
	{
		resume,
		previous,
		target,
	}: {
		resume?: Resume | undefined;
		previous?: Previous | undefined;
		target: string | undefined;
	},
) {
	const restarting =
		previous && previous.id === target && performance.now() < previous.until;
	const local = restarting ? identifier() : undefined;
	const result = resume
		? request("list")
		: request("begin", {
				device: restarting ? previous : undefined,
				exchange: { local },
			});

	return { result, local, restarting };
}

async function check(
	{ connection, request, finish, start }: CheckOptions,
	{
		attempt,
		previous,
		target,
		shouldVerify,
	}: {
		attempt: Attempt;
		previous?: Previous | undefined;
		target: string | undefined;
		shouldVerify: boolean;
	},
) {
	const { role, resume } = attempt;

	// 受付通知が届く前に opening を解除するため、start から finally までの間に await を挟まない。
	try {
		const { result, local, restarting } = lookup(request, {
			resume,
			previous,
			target,
		});
		const { self, devices } = await result;

		if (connection.opening !== attempt) {
			return;
		}

		if (target === self.id) {
			return finish("この端末自身には接続できません。");
		}

		if (resume) {
			const { known } = await request("known", { device: resume.device });

			if (connection.opening !== attempt) {
				return;
			}

			if (!known) {
				return finish("登録が解除されたため再接続を中止しました。");
			}
		}

		const saved = restarting && selected(devices, { previous, target });
		start(role, {
			id: target ?? self.id,
			resume: saved ? { device: saved, local } : resume,
			shouldVerify,
		});
	} catch {
		if (connection.opening === attempt) {
			finish("OSの鍵保管と登録情報を確認してください。");
		}
	} finally {
		if (connection.opening === attempt) {
			connection.opening = undefined;
		}
	}
}

export function opening(
	connection: Pick<Connection, "current" | "opening">,
	options: Pick<Services, "home" | "tray" | "finish" | "request" | "start">,
) {
	const { home, tray, finish } = options;

	return async function connect(
		role: string,
		{ id: target, resume, shouldVerify = false }: Target = {},
	) {
		if (role === "viewer" && connection.current?.waiting && !home.inert) {
			finish("発信に切り替えます。", { pause: true });
		}

		if (connection.current || connection.opening || home.inert) {
			return;
		}

		const attempt = { role, resume };
		const previous = prepare(connection, { attempt, tray });

		return check(
			{ connection, ...options },
			{ attempt, previous, target, shouldVerify },
		);
	};
}
