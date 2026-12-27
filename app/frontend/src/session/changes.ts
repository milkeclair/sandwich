import type { Services } from "../sessionActions";
import type { Connection, Session } from "../sessionState";

import { closeMessage } from "./closeMessage";
import { statusText } from "./status";

type ChangesOptions = {
	session: Session;
	peer: RTCPeerConnection;
	retry: Services["retry"];
	finish: Services["finish"];
};

export function changes(
	connection: Pick<Connection, "current">,
	{ session, peer, retry, finish }: ChangesOptions,
) {
	return () => {
		if (session !== connection.current) {
			return;
		}

		if (peer.connectionState === "connected" && !session.enabled) {
			statusText("操作の準備中…");
		}

		if (
			(session.active || session.resume) &&
			["failed", "disconnected"].includes(peer.connectionState)
		) {
			return retry(session, peer.connectionState);
		}

		if (["failed", "disconnected", "closed"].includes(peer.connectionState)) {
			finish(
				session.active
					? "通信が途切れたため終了しました。"
					: closeMessage(session, "端末間の直接通信を確立できません。"),
			);
		}
	};
}
