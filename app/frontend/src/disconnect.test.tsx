// @vitest-environment jsdom
import { act, fireEvent, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { device } from "./tests/device";
import { dial } from "./tests/dial";
import { listening } from "./tests/listener";

const approvalTimeoutMs = 60000;

describe("仲介先からの切断通知", () => {
	it("未登録の通知でこの端末の登録ボタンを表示する", async () => {
		const host = await listening();
		act(() => host.event("close", "unregistered"));
		expect(
			screen.getByRole("button", { name: "受信用にこの端末を登録" }),
		).toBeTruthy();
	});
	it("端末登録の確認に対応しない仲介先では更新を案内する", async () => {
		const host = await listening();
		host.event("retry", "1");
		host.event("open");
		host.event("close", "unsupported");
		expect(
			screen.getByText(
				"端末登録の確認に対応した仲介サーバーに更新してください。",
			),
		).toBeTruthy();
	});
	it("仲介先が端末登録の確認を無効と通知したら署名しない", async () => {
		const host = await listening();
		host.event("retry", "1");
		host.event("open");
		host.event(
			"message",
			JSON.stringify({
				type: "challenge",
				lease: false,
				nonce: crypto.randomUUID(),
			}),
		);
		expect(host.log.pending).toHaveLength(0);
	});
	it("承認期限切れを診断ログのエラーに表示する", async () => {
		const host = await listening();
		fireEvent.click(screen.getByText("診断ログ"));
		const recording = screen.getByLabelText("この起動中に記録");
		fireEvent.click(recording);
		host.event(
			"message",
			JSON.stringify({ type: "request", device, nonce: crypto.randomUUID() }),
		);
		await screen.findByText("60秒以内に応答してください。");
		act(() => host.event("close", "timeout"));
		fireEvent.click(recording);
		fireEvent.change(screen.getByLabelText("レベル"), {
			target: { value: "エラー" },
		});
		expect(
			screen.getByText(/^エラー .* 承認の期限が切れました。$/),
		).toBeTruthy();
	});
	it("共有中の終了通知だけで停止方法の案内を消さない", async () => {
		const host = await listening({ token: "test", automatic: true });
		host.event(
			"message",
			JSON.stringify({ type: "request", device, nonce: crypto.randomUUID() }),
		);
		await screen.findByText("端末間の通信を確立しています…");
		host.native("active");
		host.event("close", "ended");
		expect(screen.getByText("遠隔操作中 · F12 で切断")).toBeTruthy();
	});

	it("共有中の仲介終了を診断ログに情報として残す", async () => {
		const host = await listening({ token: "test", automatic: true });
		host.event(
			"message",
			JSON.stringify({ type: "request", device, nonce: crypto.randomUUID() }),
		);
		await screen.findByText("端末間の通信を確立しています…");
		host.native("active");
		fireEvent.click(screen.getByText("診断ログ"));
		const recording = screen.getByLabelText("この起動中に記録");
		fireEvent.click(recording);
		act(() => host.event("close", "ended"));
		fireEvent.click(recording);
		expect(
			screen.getByText(/情報 .* 仲介用の通信が終了しました。/),
		).toBeTruthy();
	});

	it("操作開始前の終了通知では待機を終了する", async () => {
		const host = await listening();
		host.event("close", "ended");
		expect(screen.getByText("相手が切断しました。")).toBeTruthy();
	});

	it("承認待ちで操作側が取り消すと受信を再開する", async () => {
		const host = await listening();
		host.event(
			"message",
			JSON.stringify({ type: "request", device, nonce: crypto.randomUUID() }),
		);
		await screen.findByText("60秒以内に応答してください。");
		host.event("close", "ended");
		host.ready();
		expect(
			screen.getByText(/受付中 · まだ画面は送信していません/),
		).toBeTruthy();
	});

	it("承認期限を過ぎた要求を破棄して受付を再開する", async () => {
		const host = await listening();
		host.event(
			"message",
			JSON.stringify({ type: "request", device, nonce: crypto.randomUUID() }),
		);
		await screen.findByText("60秒以内に応答してください。");
		host.event("close", "timeout");
		expect(screen.queryByRole("button", { name: "一致して許可" })).toBeNull();
		expect(screen.getByText("接続中…")).toBeTruthy();
	});

	it("受付中の経路が見つからない場合は受信側の案内を表示する", async () => {
		const host = await listening();
		host.event("close", "unavailable");
		expect(screen.getByText(/受信を開始できません。仲介サーバー/)).toBeTruthy();
	});
});

it("承認待ちの切断で確認コードを消去する", async () => {
	const host = await listening();
	host.event(
		"message",
		JSON.stringify({ type: "request", device, nonce: crypto.randomUUID() }),
	);
	await screen.findByText("123 456 789");
	host.event("close", "ended");
	expect(screen.queryByText("123 456 789")).toBeNull();
});

it("回線が戻るまでは追加で通信せず、復帰後に一度だけ受信を再開する", async () => {
	const host = await listening({ token: "test" });
	vi.spyOn(navigator, "onLine", "get").mockReturnValue(false);
	vi.useFakeTimers();
	host.event("close", "failed");
	await vi.advanceTimersByTimeAsync(approvalTimeoutMs);
	expect(host.log.routes.connections).toHaveLength(1);
	window.dispatchEvent(new Event("online"));
	window.dispatchEvent(new Event("online"));
	await vi.advanceTimersByTimeAsync(0);
	expect(host.log.routes.connections).toHaveLength(2);
});

it("再試行を終えて復帰を待つ間に受信を停止できる", async () => {
	const host = await listening({ token: "test" });
	vi.spyOn(navigator, "onLine", "get").mockReturnValue(false);
	host.event("close", "failed");
	expect(host.log.modes.at(-1)).toBe("offline");
	window.stopSession?.();
	window.dispatchEvent(new Event("online"));
	expect(screen.getByText("受信を停止しました。")).toBeTruthy();
});

it("オフラインで失効の通知を受けたら復帰しても受信しない", async () => {
	const host = await listening({ token: "test" });
	vi.spyOn(navigator, "onLine", "get").mockReturnValue(false);
	host.event("close", "revoked");
	window.dispatchEvent(new Event("online"));
	expect(host.log.modes.at(-1)).toBe("idle");
});

it("オンラインで再試行を使い切ったら復帰通知で再試行しない", async () => {
	const host = await listening({ token: "test" });
	host.event("close", "failed");
	window.dispatchEvent(new Event("online"));
	expect(host.log.modes.at(-1)).toBe("idle");
});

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
