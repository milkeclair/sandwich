// @vitest-environment happy-dom
import { act, screen } from "@testing-library/react";
import { expect, it } from "vitest";
import { device } from "./tests/device";
import { dial } from "./tests/dial";
import { listening } from "./tests/listener";

it("操作端末の失効で共有を終了し新しい受付に戻る", async () => {
	const host = await listening({ token: "test", automatic: true });
	host.event(
		"message",
		JSON.stringify({ type: "request", device, nonce: crypto.randomUUID() }),
	);
	await screen.findByText("端末間の通信を確立しています…");
	host.native("active");
	host.event("close", "viewer_revoked");
	await screen.findByText("接続中…");
	expect(host.log.routes.connections).toHaveLength(2);
});

it("ホスト側の共有停止が先に届いても受付を一度だけ再開する", async () => {
	const host = await listening({ token: "test", automatic: true });
	host.event(
		"message",
		JSON.stringify({ type: "request", device, nonce: crypto.randomUUID() }),
	);
	await screen.findByText("端末間の通信を確立しています…");
	host.native("active");
	host.native("viewer_revoked");
	host.event("close", "viewer_revoked");
	await screen.findByText("接続中…");
	expect(host.log.routes.connections).toHaveLength(2);
});

it("発信への切り替え後に受信停止が通知されても発信は維持する", async () => {
	const host = await listening({ token: "test" });
	host.ready();
	await dial();
	window.listeningStopped?.();
	expect(host.log.sent).toEqual(["close"]);
});

it("現地で承認できなかった要求を次の受付に引き継がない", async () => {
	const host = await listening();
	host.event(
		"message",
		JSON.stringify({ type: "request", device, nonce: crypto.randomUUID() }),
	);
	act(() => host.event("close", "approval_required"));
	await screen.findByText("接続中…");
	expect(host.log.routes.connections).toHaveLength(2);
});

it("操作側には現地の承認が必要だと案内する", async () => {
	const host = await listening({ token: "test" });
	await dial();
	act(() => host.event("close", "approval_required"));
	expect(
		screen.getByText(
			"接続先で承認が必要です。相手が応答できるときに接続してください。",
		),
	).toBeTruthy();
});

it("操作側には共有できる画面がないことを案内する", async () => {
	const host = await listening({ token: "test" });
	await dial();
	act(() => host.event("close", "screen_unavailable"));
	expect(
		screen.getByText(
			"接続先で共有できる画面がありません。ログイン状態と画面ロックを確認してください。",
		),
	).toBeTruthy();
});
