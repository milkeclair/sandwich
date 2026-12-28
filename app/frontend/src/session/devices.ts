import type { Services } from "../sessionActions";
import type { Connection } from "../sessionState";
import type { Bridge, Change, Device, Request } from "../sessionTypes";

import { bindDirectory } from "./directory";
import { bindEndpoint } from "./endpoint";
import { query } from "./query";
import { bindRegistered } from "./registered";
import { statusText } from "./status";

type EnrollmentOptions = {
	home: HTMLElement;
	change: Change;
	connect: Services["connect"];
	clear: () => () => boolean;
};
type BindDevicesOptions = {
	bridge: Bridge | null;
	home: HTMLElement;
	request: Services["request"];
	connect: Services["connect"];
	finish: Services["finish"];
};

function enrollment(
	connection: Pick<
		Connection,
		"cancelled" | "current" | "enrollment" | "opening"
	>,
	{ home, change, connect, clear }: EnrollmentOptions,
) {
	const enroll = query("#enroll");
	enroll.onclick = async (event) => {
		if (
			!event.isTrusted ||
			enroll.hidden ||
			home.inert ||
			connection.current ||
			connection.opening
		) {
			return;
		}

		const role = connection.enrollment;

		if (role !== "host" && role !== "viewer") {
			return;
		}

		connection.enrollment = undefined;
		enroll.hidden = true;
		clear();

		connection.cancelled = undefined;
		query("#self").textContent = "";

		try {
			const { self } = await change(role === "host" ? "enroll-host" : "enroll");
			query("#self").textContent = `この端末 ${self.id}`;
			statusText("この端末を登録しました。");

			if (role === "host") {
				connect("host");
			}
		} catch {
			statusText(
				"登録結果を確認できません。もう一度受信または接続を試してください。",
			);
		}
	};
}

function logout(
	connection: Pick<Connection, "current" | "listening" | "opening">,
	{
		clear,
		bridge,
		finish,
	}: {
		clear: () => () => boolean;
		bridge: Bridge | null;
		finish: Services["finish"];
	},
) {
	const enroll = query("#enroll");
	query("#logout").onclick = (event) => {
		if (
			!event.isTrusted ||
			connection.opening ||
			(connection.current && !connection.current.waiting)
		) {
			return;
		}

		clear();
		connection.listening = false;

		if (connection.current) {
			finish("受信を停止しました。", { pause: true });
		}

		enroll.hidden = true;
		bridge?.postMessage("sandwich:logout");
	};
	window.logoutReply = (ok, saved) => {
		if (connection.current || connection.opening) {
			return;
		}

		const result = ok
			? "アプリからログアウトしました。"
			: "ログイン情報を削除できません。";

		if (saved) {
			statusText(`${result}受信を停止しました。`);
		} else {
			statusText(
				result +
					"停止設定を保存できず、次回起動時に受信が再開する可能性があります。",
				"エラー",
			);
		}
	};
}

function revocation(
	connection: Pick<Connection, "current" | "listening">,
	{ change, finish }: { change: Change; finish: Services["finish"] },
) {
	query("#revoke").onclick = revoke;
	query("#forget").onclick = revoke;
	async function revoke() {
		const device = connection.current?.device;

		if (!device) {
			return;
		}

		connection.listening = false;
		finish("登録を解除中です。");

		try {
			await change("revoke", device);

			if (!connection.current) {
				statusText("登録を解除しました。");
			}
		} catch {
			if (!connection.current) {
				statusText("登録を解除できません。");
			}
		}
	}
}

export function bindDevices(
	connection: Pick<
		Connection,
		| "current"
		| "opening"
		| "pendingRetry"
		| "cancelled"
		| "enrollment"
		| "deferredCheck"
		| "listening"
		| "administrative"
	>,
	{ bridge, home, request, connect, finish }: BindDevicesOptions,
) {
	const peers = query("#peers");
	const view = { revision: 0 };

	function clear() {
		const revision = ++view.revision;
		peers.replaceChildren();

		// 一覧を切り替えた後に届いた応答や、古い行からの操作を反映しない。
		return () => view.revision === revision;
	}

	async function change(action: Parameters<Request>[0], device?: Device) {
		home.inert = true;

		try {
			return await request(action, { device });
		} finally {
			home.inert = false;
		}
	}

	bindDirectory(connection, { home, request, clear });
	bindRegistered(connection, { clear, request, connect, change });
	bindEndpoint(connection, { home, bridge, clear, request });
	enrollment(connection, { home, change, connect, clear });
	logout(connection, { clear, bridge, finish });
	revocation(connection, { change, finish });
}
