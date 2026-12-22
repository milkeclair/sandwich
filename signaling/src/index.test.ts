import { exports } from "cloudflare:workers";
import { describe, expect, it } from "vitest";

const forbidden = 403;
const normalClose = 1_000;
const notFound = 404;
const switchingProtocols = 101;

declare global {
	namespace Cloudflare {
		interface GlobalProps {
			mainModule: typeof import("./index");
			durableNamespaces: "Room";
		}
	}
}

const origin = "https://sandwich.example";
const headers = {
	Origin: origin,
	Upgrade: "websocket",
	"X-Verified-Email": "test@example.com",
};

describe("仲介先の振り分け", () => {
	it("Accessの本人情報がなければメールヘッダーだけで接続を許可しない", async () => {
		const response = await exports.default.fetch(
			`${origin}/v2/host/ABCD-EFGH-JKMN`,
			{ headers },
		);

		expect(response.status).toBe(forbidden);
	});

	it("更新情報にもAccessの本人確認が必要", async () => {
		const response = await exports.default.fetch(
			origin + "/updates/windows-amd64.txt",
			{ headers },
		);
		expect(response.status).toBe(forbidden);
	});

	it("待機中のホストがいない部屋は操作側に404を返す", async () => {
		const room = exports.Room.getByName("v2:PQRT-ABCD-EFGH");

		const response = await room.fetch(`${origin}/v2/viewer/PQRT-ABCD-EFGH`, {
			headers,
		});

		expect(response.status).toBe(notFound);
	});

	it("ホストが切断すると同じ部屋で再び受付を開始できる", async () => {
		const room = exports.Room.getByName("v2:ABCD-EFGH-JKMN");
		const url = `${origin}/v2/host/ABCD-EFGH-JKMN`;
		const first = await room.fetch(url, { headers });
		const socket = first.webSocket;

		if (!socket) {
			throw Error("ホストの受付に失敗");
		}

		socket.accept();
		const closed = new Promise<void>((resolve) => {
			socket.addEventListener("close", () => resolve(), { once: true });
		});

		socket.close(normalClose);
		await closed;
		const next = await room.fetch(url, { headers });
		next.webSocket?.accept();
		next.webSocket?.close(normalClose);

		expect(next.status).toBe(switchingProtocols);
	});
});
