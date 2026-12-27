import type { Finish, Services } from "../sessionActions";
import type { Connection, Session } from "../sessionState";
import type { Signal, Wire } from "../sessionTypes";

type Challenge = {
	connection: Pick<Connection, "current" | "listening">;
	options: Pick<Services, "request"> & { finish?: Finish };
	msg: Pick<Signal, "lease" | "nonce">;
	payload: string;
	id: string;
	ws: Pick<Wire, "send">;
};
type ChallengeOptions = Readonly<Challenge>;

export async function challenge(
	session: Pick<
		Session,
		"challenge" | "exchanging" | "login" | "nonce" | "role"
	>,
	{ connection, options, msg, payload, id, ws }: ChallengeOptions,
) {
	const { role, nonce } = session;
	const { request, finish } = options;

	if (msg.lease !== true) {
		connection.listening = false;

		if (!finish) {
			throw Error();
		}

		return finish("端末登録の確認に対応した仲介サーバーに更新してください。", {
			pause: true,
			level: "エラー",
		});
	}

	if (role !== "viewer") {
		throw Error();
	}

	if (window.sandwichAndroid && session.login && document.hidden) {
		session.challenge = payload;

		return;
	}

	session.login = false;
	const signed = await request("sign", {
		challenge: `${role}/${id}/${msg.nonce}`,
	});

	if (connection.current !== session || nonce !== session.nonce) {
		return;
	}

	session.exchanging = true;
	const { commitment } = await request("invite", {
		challenge: id,
		exchange: {
			local: nonce,
		},
	});

	if (connection.current === session && nonce === session.nonce) {
		ws.send(
			JSON.stringify({
				type: "proof",
				lease: true,
				viewerRevocation: false,
				commitment,
				nonce,
				name: signed.nickname ?? "",
				key: signed.self.key,
				signature: signed.signature,
			}),
		);
	}
}
