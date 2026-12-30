import type { Host, Services } from "../sessionActions";
import type { Connection, Session } from "../sessionState";
import type { Bridge } from "../sessionTypes";

import { query } from "./query";
import { showPartner } from "./showPartner";
import { statusText } from "./status";

type BindConsentOptions = {
	bridge: Bridge;
	finish: Services["finish"];
	request: Services["request"];
	approve: Host["approve"];
};
type BindHostOptions = {
	bridge: Bridge;
	tray: Services["tray"];
	request: Services["request"];
	finish: Services["finish"];
	retry: Services["retry"];
};

function bindReply(
	connection: Pick<Connection, "current">,
	{
		tray,
		retry,
		finish,
		stop,
	}: {
		stop: string;
		tray: Services["tray"];
		retry: Services["retry"];
		finish: Services["finish"];
	},
) {
	window.sandwichReply = (reply) => {
		const session = connection.current;

		if (!session?.token || session.token !== reply.id) {
			return;
		}

		switch (reply.kind) {
			case "clipboard":
				if (session.active) {
					document.querySelector("#textSync")?.removeAttribute("hidden");
				}

				break;
			case "blocked":
				session.blockReason = reply.value;
				break;
			case "sharing":
			case "active": {
				tray("sharing");
				session.sharing = true;
				session.active = reply.kind === "active";
				showPartner(session);
				const phase = session.active
					? "遠隔操作中"
					: "共有中・相手の画面表示を待っています";
				statusText(`${phase} · ${stop}`);
				query("#identity").textContent = "";
				break;
			}
			case "viewer_revoked":
				session.viewerRevoked?.();
				break;
			case "revoked":
			case "expired":
				session.halt?.(reply.kind);
				break;
			case "lost":
				retry(session);
				break;
			case "end":
				finish(reply.value ?? "");
				break;
		}
	};
}

function bindConsent(
	connection: Pick<Connection, "current">,
	{ bridge, finish, request, approve }: BindConsentOptions,
) {
	query("#share").onclick = (event) => {
		if (
			!event.isTrusted ||
			!bridge ||
			connection.current?.role !== "host" ||
			connection.current.token ||
			!connection.current.device
		) {
			return;
		}

		const session = connection.current;

		if (query("#prompt").hidden) {
			return;
		}

		query("#prompt").hidden = true;
		statusText("相手の確認を待っています…");
		consent(session).catch(() => {
			if (connection.current === session) {
				finish("許可を確認できません。");
			}
		});
	};
	async function consent(session: Pick<Session, "device" | "nonce">) {
		const { ready } = await request("consent", {
			device: session.device,
			exchange: {
				local: session.nonce,
			},
		});

		if (ready && window.sandwichAndroid) {
			approve(session);
		}
	}
}

export function bindHost(
	connection: Pick<Connection, "current" | "platform">,
	{ bridge, tray, request, finish, retry }: BindHostOptions,
) {
	const stop =
		connection.platform === "windows" || connection.platform === "darwin"
			? "F12 で切断"
			: "「切断」で共有停止";
	bindReply(connection, { tray, retry, finish, stop });

	if (connection.platform === "linux") {
		bindStopKey(connection);
	}

	bindConsent(connection, { bridge, finish, request, approve });
	function approve(
		session: Pick<Session, "device" | "nonce" | "role" | "token">,
	) {
		if (
			session !== connection.current ||
			session.role !== "host" ||
			session.token ||
			!session.device
		) {
			return;
		}

		query("#prompt").hidden = true;
		query("#comparison").hidden = true;
		query("#digits").textContent = "";
		session.token = session.nonce;
		tray("connecting");

		if (window.sandwichAndroid) {
			native(session, "allow");
			statusText("Androidの共有許可を待っています…");

			return;
		}

		statusText("端末間の通信を確立しています…");
	}
	query("#reject").onclick = () => {
		if (!connection.current?.ws) {
			return;
		}

		connection.current.pending = false;
		connection.current.ws.send('{"type":"reject"}');
	};
	function native(session: Pick<Session, "token">, kind: string) {
		bridge.postMessage(
			`sandwich:${JSON.stringify({ kind, id: session.token })}`,
		);
	}

	return { approve, native };
}

function bindStopKey(connection: Pick<Connection, "current">) {
	document.addEventListener("keydown", (event) => {
		if (
			event.isTrusted &&
			event.key === "F12" &&
			connection.current?.role === "host" &&
			connection.current.sharing
		) {
			event.preventDefault();
			query("#end").click();
		}
	});
}
