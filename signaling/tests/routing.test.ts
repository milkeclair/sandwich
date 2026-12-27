import { strict as assert } from "node:assert";
import { once } from "node:events";
import { get } from "node:http";
import { test } from "node:test";

const notFound = 404;

const origin = `http://127.0.0.1:${Number(process.env.PORT)}`;

test("仲介先のルートはアプリの識別名だけを返す", async () => {
	const response = await fetch(origin);

	assert.equal(await response.text(), "sandwich");
});

test("別のオリジンからのWebSocket接続を受け付けない", {
	timeout: 5000,
}, async (context) => {
	const request = get(`${origin}/v2/host/ABCD-EFGH-JKMN`, {
		headers: {
			Connection: "Upgrade",
			Upgrade: "websocket",
			Origin: "https://other.example",
			"Sec-WebSocket-Version": "13",
			"Sec-WebSocket-Key": "dGhlIHNhbXBsZSBub25jZQ==",
		},
	});
	context.after(() => {
		request.destroy();
	});
	request.on("upgrade", (_response, socket) => {
		socket.destroy();
		request.destroy(Error("別のオリジンで接続が成立"));
	});

	const [response] = await once(request, "response");
	response.resume();

	assert.equal(response.statusCode, notFound);
});
