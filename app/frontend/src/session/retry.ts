import type { Services } from "../sessionActions";
import type { Connection, Session } from "../sessionState";
import type { Device, Pending, Plan } from "../sessionTypes";

import { closeMessage } from "./closeMessage";
import { query } from "./query";
import { screenUnavailable } from "./screenUnavailable";
import { statusText } from "./status";

type ScheduleOptions = {
	pending: Pending;
	device: Device;
	local: string | undefined;
	retry: Plan;
	connect: Services["connect"];
};

const msPerSecond = 1000;

function interruption(
	session: Pick<Session, "role" | "blockReason" | "channel" | "active">,
	reason: string,
) {
	return reason === "screen_unavailable"
		? screenUnavailable
		: closeMessage(session, "通信が途切れたため終了しました。");
}

function schedule(
	connection: Pick<Connection, "pendingRetry">,
	{ pending, device, local, retry, connect }: ScheduleOptions,
) {
	const { seconds, attempt, limit, desktopOnly } = retry;
	const prefix = desktopOnly
		? "通常画面の受付を待っています。"
		: "通信が途切れました。";
	statusText(`${prefix}${seconds}秒後に再接続します（${attempt}/${limit}）。`);
	pending.timer = setTimeout(() => {
		if (connection.pendingRetry !== pending) {
			return;
		}

		connection.pendingRetry = undefined;
		connect(pending.role, {
			id: pending.role === "viewer" ? device.id : undefined,
			resume: {
				device,
				local,
			},
		});
	}, seconds * msPerSecond);
}

function confirm(
	connection: Pick<Connection, "pendingRetry">,
	{
		finish,
		connect,
	}: { finish: Services["finish"]; connect: Services["connect"] },
) {
	return (
		{
			pending,
			device,
			local,
			message,
		}: {
			pending: Pending;
			device: Device;
			local?: string;
			message: string;
		},
		{ known, retry }: { known?: boolean; retry?: Plan },
	) => {
		// 登録の照合中にも利用者が取り消せる。
		if (connection.pendingRetry !== pending) {
			return;
		}

		if (!known) {
			return finish("登録が解除されたため再接続を中止しました。");
		}

		if (!retry) {
			return finish(message);
		}

		schedule(connection, { pending, device, local, retry, connect });
	};
}

export function recovery(
	connection: Pick<Connection, "current" | "pendingRetry">,
	{
		request,
		connect,
		finish,
	}: {
		request: Services["request"];
		connect: Services["connect"];
		finish: Services["finish"];
	},
) {
	const handleDecision = confirm(connection, { finish, connect });

	return async function retry(
		session: Pick<Session, "active" | "device" | "nonce" | "resume" | "role">,
		reason = "lost",
	) {
		if (connection.current !== session) {
			return;
		}

		const device = session.resume?.device ?? session.device;
		const message = interruption(session, reason);

		if (!session.role || !device || (!session.active && !session.resume)) {
			return finish(message);
		}

		finish("再接続を確認しています…", { reconnecting: true });
		query("#home").hidden = true;
		query("#end").hidden = false;
		const pending = { role: session.role, timer: undefined };
		connection.pendingRetry = pending;

		try {
			// 再試行中は通信ごとにnonceが変わるため、映像が届くまで元の接続を引き継ぐ。
			const local = session.active ? session.nonce : session.resume?.local;
			const decision = await request("retry", {
				device,
				exchange: {
					local,
					reason,
				},
			});
			handleDecision({ pending, device, local, message }, decision);
		} catch {
			if (connection.pendingRetry === pending) {
				finish("再接続の登録情報を確認できません。");
			}
		}
	};
}
