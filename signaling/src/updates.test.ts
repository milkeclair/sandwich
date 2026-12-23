import { expect, it } from "vitest";
import { download } from "./updates";

const notFound = 404;

const base = "https://desk.example.org/updates/";
const binary = `${base}windows-amd64.bin`;

it("配布設定がない場合は更新ファイルを公開しない", async () => {
	expect((await download(new Request(binary))).status).toBe(notFound);
});

it("配布先にAccessの認証情報を渡さない", async () => {
	const headers = {
		Cookie: "CF_Authorization=test",
		"X-Verified-Email": "test@example.org",
	};
	const result = await download(new Request(binary, { headers }), {
		async fetch(input) {
			const req = new Request(input);
			expect(Array.from(req.headers)).toEqual([]);

			return new Response(req.url);
		},
	});
	expect(await result.text()).toBe("https://updates.invalid/windows-amd64.bin");
});

const available = {
	async fetch() {
		return new Response("index");
	},
};

it("更新情報をキャッシュしない", async () => {
	const result = await download(
		new Request(`${base}android-arm64.txt`),
		available,
	);
	expect(result.headers.get("Cache-Control")).toBe("private, no-store");
});

it("署名に使用するファイルは配信しない", async () => {
	expect(
		(await download(new Request(`${base}sign.pem`), available)).status,
	).toBe(notFound);
});

it("クエリ付きの取得を拒否する", async () => {
	expect((await download(new Request(`${binary}?v=2`), available)).status).toBe(
		notFound,
	);
});

it("ファイルへの書き込みを拒否する", async () => {
	const req = new Request(binary, { method: "POST" });
	expect((await download(req, available)).status).toBe(notFound);
});

it("配布元のリダイレクトを返さない", async () => {
	const result = await download(new Request(binary), {
		async fetch() {
			return Response.redirect("https://elsewhere.example.org/");
		},
	});
	expect(result.status).toBe(notFound);
});
