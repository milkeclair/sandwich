// @vitest-environment happy-dom
import { act, fireEvent, screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { journal } from "./journal";
import { clear } from "./samples/clear";
import { text } from "./samples/text";
import { device } from "./tests/device";
import { listening } from "./tests/listener";

afterEach(() => {
	journal.isEnabled = false;
	journal.entries = [];
	delete journal.motion;
	delete journal.recordMoves;
	clear();
});

async function connect() {
	const host = await listening({ token: "test", automatic: true });
	host.event(
		"message",
		JSON.stringify({ type: "request", device, nonce: crypto.randomUUID() }),
	);
	await screen.findByText("端末間の通信を確立しています…");
	host.native("active");

	return host;
}

it("相手が性能表示を開かなくても共有元の移動結果を記録する", async () => {
	const host = await connect();
	fireEvent.click(screen.getByLabelText("この起動中に記録"));
	act(() =>
		host.native(
			"hostMoves",
			JSON.stringify({
				moveReceived: 3,
				moveMatched: 2,
				moveFailed: 1,
				x: 10,
				raw: "private",
			}),
		),
	);
	expect(JSON.parse(text())).toEqual({
		timeMs: expect.any(Number),
		moveReceived: 3,
		moveMatched: 2,
		moveFailed: 1,
	});
});

it("共有元の記録オフ中は計測値を保存しない", async () => {
	const host = await connect();
	host.native("hostMoves", JSON.stringify({ moveReceived: 3 }));
	expect(text()).toBe("");
});

it("停止した直後に届いた報告は保存しない", async () => {
	const host = await connect();
	const toggle = screen.getByLabelText("この起動中に記録");
	fireEvent.click(toggle);
	fireEvent.click(toggle);
	host.native("hostMoves", JSON.stringify({ moveReceived: 3 }));
	expect(text()).toBe("");
});

it("記録を開始すると共有元の診断欄から件数を確認できる", async () => {
	const host = await connect();
	fireEvent.click(screen.getByLabelText("この起動中に記録"));
	act(() =>
		host.native(
			"hostMoves",
			JSON.stringify({
				moveReceived: 5,
				moveGate: 4,
				moveMatched: 3,
				moveMismatch: 1,
			}),
		),
	);
	expect(screen.getByText(/5\/4\/3\/1\/0/)).toBeTruthy();
	fireEvent.click(screen.getByRole("button", { name: "クリア" }));
	expect(screen.queryByText(/マウス累計/)).toBeNull();
});

it("共有を始める前から有効な記録設定をホストに通知する", async () => {
	journal.isEnabled = true;
	const host = await listening({ token: "test", automatic: true });
	const webview = window.chrome?.webview;

	if (!webview) {
		throw Error("通信先が未登録です");
	}

	const post = vi.spyOn(webview, "postMessage");
	host.event(
		"message",
		JSON.stringify({ type: "request", device, nonce: crypto.randomUUID() }),
	);
	await screen.findByText("端末間の通信を確立しています…");
	host.native("active");
	expect(post).toHaveBeenCalledWith(
		expect.stringContaining('"kind":"recordMoves"'),
	);
});
