// @vitest-environment happy-dom

import { afterEach, describe, expect, it } from "vitest";
import { devices } from "./devices";
import { replies } from "./replies";

const device = {
	id: "ABCD-EFGH-JKMN",
	key: "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA",
};
function setup() {
	const sent: string[] = [];
	const request = devices({
		postMessage(raw) {
			sent.push(JSON.parse(raw.slice("sandwich:devices:".length)).action);
		},
	});
	function reply(seq: number, { failed = false } = {}) {
		replies.deviceReply?.({
			seq,
			failed,
			self: device,
			known: false,
			devices: [],
			automatic: false,
			signature: "",
		});
	}

	return { sent, request, reply };
}
afterEach(() => {
	delete replies.deviceReply;
});

describe("登録変更の順序", () => {
	it("登録の保存を待ってから解除する", async () => {
		const { sent, request, reply } = setup();
		const saved = request("register", { device });
		const removed = request("revoke", { device });
		await Promise.resolve();
		const before = sent.slice();
		reply(1);
		await saved;
		reply(2);
		await removed;
		expect(before).toEqual(["register"]);
	});
	it("解除の反映前に次の接続で登録情報を参照しない", async () => {
		const { sent, request, reply } = setup();
		const removed = request("revoke", { device });
		const lookup = request("known", { device });
		await Promise.resolve();
		const before = sent.slice();
		reply(1);
		await removed;
		reply(2);
		await lookup;
		expect(before).toEqual(["revoke"]);
	});
	it("毎回確認への変更が完了してから登録一覧を読む", async () => {
		const { sent, request, reply } = setup();
		const changed = request("confirm", { device });
		const list = request("list");
		await Promise.resolve();
		const before = sent.slice();
		reply(1);
		await changed;
		reply(2);
		await list;
		expect(before).toEqual(["confirm"]);
	});
	it("登録に失敗しても次の解除を実行する", async () => {
		const { sent, request, reply } = setup();
		const saved = request("register", { device });
		const removed = request("revoke", { device });
		await Promise.resolve();
		reply(1, { failed: true });
		await expect(saved).rejects.toThrow();
		reply(2);
		await removed;
		expect(sent).toEqual(["register", "revoke"]);
	});
});

it("映像設定は登録先と発信番号を同じ要求に含める", async () => {
	const sent: string[] = [];
	const request = devices({ postMessage: (raw) => sent.push(raw) });
	const video = { resolution: "720p", fps: 60 };
	const exchange = { local: "viewer" };
	const saved = request("video", { device, video, exchange });
	replies.deviceReply?.({
		seq: 1,
		failed: false,
		self: device,
		devices: [],
		known: true,
		automatic: false,
	});
	await saved;
	expect(sent).toEqual([
		"sandwich:devices:" +
			JSON.stringify({ action: "video", seq: 1, device, exchange, video }),
	]);
});
