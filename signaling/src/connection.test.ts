/// <reference types="@cloudflare/vitest-plugin/types" />
import { runInDurableObject } from "cloudflare:test";
import { expect, it } from "vitest";
import { readSession } from "./connection";
import { saveSession } from "./saveSession";
import { waiting } from "./tests/waiting";

it("休止中の接続が保存した平坦な登録情報を読み戻し、同じ形式で保持する", async () => {
	const host = await waiting();
	try {
		await runInDurableObject(host.room, (_room, ctx) => {
			const [socket] = ctx.getWebSockets("host");

			if (!socket) {
				throw Error("受付中の接続がない");
			}

			const previous = socket.deserializeAttachment();
			const attachment = {
				role: "host",
				target: host.id,
				email: host.email,
				origin: `${host.origin}/`,
				stage: "active",
				nonce: host.nonce,
				expires: 0,
				partner: crypto.randomUUID(),
				session: crypto.randomUUID(),
				device: { id: host.id, key: host.key },
				generation: crypto.randomUUID(),
				permission: crypto.randomUUID(),
				receiverKey: host.key,
				viewerRevocation: true,
				lease: true,
			};
			try {
				socket.serializeAttachment(attachment);
				saveSession(socket, readSession(socket));
				expect(socket.deserializeAttachment()).toStrictEqual(attachment);
			} finally {
				socket.serializeAttachment(previous);
			}
		});
	} finally {
		host.ws.close();
	}
});
