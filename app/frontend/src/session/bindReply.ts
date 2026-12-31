import { journal } from "../journal";
import type { Services } from "../sessionActions";
import type { Connection } from "../sessionState";
import { query } from "./query";
import { saveMoves } from "./saveMoves";
import { showPartner } from "./showPartner";
import { showSync } from "./showSync";
import { statusText } from "./status";

function showState(isActive: boolean, stop: string) {
	if (isActive && journal.isEnabled) {
		journal.recordMoves?.();
	}

	const phase = isActive
		? "遠隔操作中"
		: "共有中・相手の画面表示を待っています";
	statusText(`${phase} · ${stop}`);
	query("#identity").textContent = "";
}

export function bindReply(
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
			case "hostMoves":
				if (session.active && session.role === "host") {
					saveMoves(reply.value);
				}

				break;
			case "clipboard":
				if (session.active) {
					showSync("host");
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
				showState(session.active, stop);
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
