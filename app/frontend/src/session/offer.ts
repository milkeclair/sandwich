import type { Services } from "../sessionActions";
import type { Connection, Session } from "../sessionState";
import type { Signal } from "../sessionTypes";

import { query } from "./query";

type OfferOptions = {
	request: Services["request"];
	prepare: Services["prepare"];
	prepareLinux: Services["prepareLinux"];
	platform?: Services["platform"];
	send: Services["send"];
};

export function offer(
	connection: Pick<Connection, "current">,
	{ request, prepare, prepareLinux, platform, send }: OfferOptions,
) {
	async function verify(
		session: Pick<Session, "device" | "nonce" | "remote">,
		msg: Pick<Signal, "sdp" | "signature" | "type">,
	) {
		if (!session.nonce || !session.remote) {
			throw Error();
		}

		await request("verify", {
			device: session.device,
			description: {
				type: msg.type,
				sdp: msg.sdp,
				signature: msg.signature,
				local: session.nonce,
				remote: session.remote,
			},
		});
	}

	return async (
		session: Pick<Session, "device" | "matched" | "peer">,
		msg: Pick<Signal, "sdp" | "signature" | "type">,
	) => {
		if (!session.device || !session.matched) {
			throw Error();
		}

		query("#comparison").hidden = true;
		query("#digits").textContent = "";
		await verify(session, msg);

		if (connection.current !== session) {
			return;
		}

		if (platform === "linux") {
			prepareLinux(session, msg.sdp);

			return;
		}

		prepare(session);

		if (
			!session.peer ||
			!("setRemoteDescription" in session.peer) ||
			msg.type !== "offer"
		) {
			throw Error();
		}

		await session.peer.setRemoteDescription({ type: msg.type, sdp: msg.sdp });
		await send(session);
	};
}
