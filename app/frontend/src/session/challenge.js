import { query } from "./query";
export async function challenge(
	session,
	{ connection, options, msg, payload, id, ws },
) {
	const { role, nonce } = session;
	const { request, finish } = options;

	if (msg.lease !== true) {
		connection.listening = false;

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
		challenge: role + "/" + id + "/" + msg.nonce,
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
				name: query("#nickname").value.trim(),
				key: signed.self.key,
				signature: signed.signature,
			}),
		);
	}
}
