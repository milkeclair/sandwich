// @vitest-environment happy-dom
import { screen } from "@testing-library/react";
import { expect, it, vi } from "vitest";
import { device } from "./tests/device";
import { dial } from "./tests/dial";
import { listening } from "./tests/listener";

const expiredMs = 121000;

it("失効時は再接続を行わず、遠隔操作を終了する", async () => {
	const host = await listening({ token: "test", automatic: true });
	host.event(
		"message",
		JSON.stringify({ type: "request", device, nonce: crypto.randomUUID() }),
	);
	await screen.findByText("端末間の通信を確立しています…");
	host.native("active");
	host.event("close", "revoked");
	expect(
		screen.getByText("端末の登録が失効したため接続を終了しました。"),
	).toBeTruthy();
});

it("失効による共有停止が仲介先の切断通知に先行しても受信を再開しない", async () => {
	const host = await listening({ token: "test", automatic: true });
	host.event(
		"message",
		JSON.stringify({ type: "request", device, nonce: crypto.randomUUID() }),
	);
	await screen.findByText("端末間の通信を確立しています…");
	host.native("active");
	host.native("revoked");
	host.event("close", "revoked");
	await Promise.resolve();
	expect(host.log.modes.at(-1)).toBe("idle");
});

it("Goで共有が続いている間は画面の通知遅延だけで切断しない", async () => {
	const host = await listening({ token: "test", automatic: true });
	host.event(
		"message",
		JSON.stringify({ type: "request", device, nonce: crypto.randomUUID() }),
	);
	await screen.findByText("端末間の通信を確立しています…");
	host.native("active");
	vi.useFakeTimers();
	host.event("message", '{"type":"lease"}');
	await vi.advanceTimersByTimeAsync(expiredMs);
	expect(host.log.modes.at(-1)).toBe("sharing");
});

it("ホストが登録の確認期限を過ぎたときに通常終了と区別する", async () => {
	const host = await listening({ token: "test", automatic: true });
	host.event(
		"message",
		JSON.stringify({ type: "request", device, nonce: crypto.randomUUID() }),
	);
	await screen.findByText("端末間の通信を確立しています…");
	host.native("active");
	host.native("expired");
	expect(
		screen.getByText("端末登録を確認できないため接続を終了しました。"),
	).toBeTruthy();
});

it("仲介通信が切れた後もGoの確認期限で接続を終了する", async () => {
	const host = await listening({ token: "test", automatic: true });
	host.event(
		"message",
		JSON.stringify({ type: "request", device, nonce: crypto.randomUUID() }),
	);
	await screen.findByText("端末間の通信を確立しています…");
	host.native("active");
	host.event("close", "failed");
	host.event("close", "expired");
	expect(
		screen.getByText("端末登録を確認できないため接続を終了しました。"),
	).toBeTruthy();
});

it("初回描画の前も仲介終了で共有中の停止案内を消さない", async () => {
	const host = await listening({ token: "test", automatic: true });
	host.event(
		"message",
		JSON.stringify({ type: "request", device, nonce: crypto.randomUUID() }),
	);
	await screen.findByText("端末間の通信を確立しています…");
	host.native("sharing");
	host.event("close", "ended");
	expect(
		screen.getByText("共有中・相手の画面表示を待っています · F12 で切断"),
	).toBeTruthy();
});

it("初回描画が完了したら遠隔操作中と表示する", async () => {
	const host = await listening({ token: "test", automatic: true });
	host.event(
		"message",
		JSON.stringify({ type: "request", device, nonce: crypto.randomUUID() }),
	);
	await screen.findByText("端末間の通信を確立しています…");
	host.native("sharing");
	host.native("active");
	expect(screen.getByText("遠隔操作中 · F12 で切断")).toBeTruthy();
});

it("仲介通信の切断後に共有期限が切れたら、新しい受付を開始する", async () => {
	const host = await listening({ token: "test", automatic: true });
	host.event(
		"message",
		JSON.stringify({ type: "request", device, nonce: crypto.randomUUID() }),
	);
	await screen.findByText("端末間の通信を確立しています…");
	host.native("active");
	host.event("close", "failed");
	host.native("expired");
	await vi.waitFor(() => expect(host.log.routes.connections).toHaveLength(2));
});

it("発信した接続の確認期限が切れたら再発信せず元の受付に戻る", async () => {
	const host = await listening({ token: "test" });
	await dial();
	host.event("close", "expired");
	await vi.waitFor(() =>
		expect(host.log.routes.paths).toEqual([
			host.log.routes.paths[0],
			`/v2/viewer/${device.id}`,
			host.log.routes.paths[0],
		]),
	);
});

it("受信を停止してから発信した場合は確認期限が切れても受付を始めない", async () => {
	const host = await listening({ token: "test" });
	window.stopSession?.();
	await dial();
	host.event("close", "expired");
	await Promise.resolve();
	expect(host.log.modes.at(-1)).toBe("idle");
});

it("操作側の登録が失効したときは受付を再開しない", async () => {
	const host = await listening({ token: "test" });
	await dial();
	host.event("close", "revoked");
	await Promise.resolve();
	expect(host.log.modes.at(-1)).toBe("idle");
});

it("Linuxでは利用できない全体ショートカットを案内しない", async () => {
	const host = await listening({
		platform: "linux",
		token: "test",
		automatic: true,
	});
	host.event(
		"message",
		JSON.stringify({ type: "request", device, nonce: crypto.randomUUID() }),
	);
	await screen.findByText("端末間の通信を確立しています…");
	host.native("active");
	expect(screen.getByText("遠隔操作中 · 「切断」で共有停止")).toBeTruthy();
});
