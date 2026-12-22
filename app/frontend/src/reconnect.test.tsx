// @vitest-environment jsdom

import { fireEvent, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { device } from "./tests/device";
import { listening } from "./tests/listener";
import { setup } from "./tests/startup";
import { trustedClick } from "./tests/trustedClick";

const bindingLength = 64;
const retryDelayMs = 1000;
const resumeTimeoutMs = 15000;

describe("デスクトップのトレイ", () => {
	it("受信の開始をトレイに伝える", async () => {
		const {
			log: { modes },
		} = await listening({ token: "test" });
		expect(modes.at(-1)).toBe("listening");
	});

	it("非表示になっても受付を続ける", async () => {
		const {
			log: { sent },
		} = await listening({ platform: "darwin", token: "test" });
		vi.spyOn(document, "hidden", "get").mockReturnValue(true);
		document.dispatchEvent(new Event("visibilitychange"));
		expect(sent).toEqual([]);
	});

	it("トレイから受付を止めると通信を閉じる", async () => {
		const {
			log: { sent },
		} = await listening({ token: "test" });
		window.stopSession?.();
		expect(sent).toEqual(["close"]);
	});
});

describe("受付の再接続", () => {
	it("受付の再開時に画面から端末鍵の署名を要求しない", async () => {
		const host = await listening();
		host.event("retry", "1");
		host.ready();
		expect(host.log.pending).toHaveLength(0);
	});
	it("Androidで本人確認中に画面が隠れていても受付完了を反映する", async () => {
		const host = await listening({ platform: "android" });
		vi.spyOn(document, "hidden", "get").mockReturnValue(true);
		host.event("retry", "1");
		host.event("login");
		host.ready();
		expect(
			screen.getByText("受付中 · まだ画面は送信していません"),
		).toBeTruthy();
	});
});
async function resumedHost() {
	const host = await listening({ token: "test", automatic: true });
	const request = () =>
		host.event(
			"message",
			JSON.stringify({
				type: "request",
				device,
				binding: "a".repeat(bindingLength),
				nonce: crypto.randomUUID(),
			}),
		);
	request();
	await screen.findByText("端末間の通信を確立しています…");
	host.native("active");
	vi.useFakeTimers();
	host.native("lost");
	await vi.advanceTimersByTimeAsync(retryDelayMs);
	host.ready();
	host.event("retry", "1");
	await vi.advanceTimersByTimeAsync(retryDelayMs);
	host.ready();

	return { host, request };
}

it("再接続待ちの仲介通信が復旧したら古い待機期限で共有を切らない", async () => {
	const { host, request } = await resumedHost();
	request();
	await vi.advanceTimersByTimeAsync(0);
	host.native("active");
	await vi.advanceTimersByTimeAsync(resumeTimeoutMs);
	expect(host.log.modes.at(-1)).toBe("sharing");
});

it("直前の相手が15秒戻らない場合は通常の受付に戻る", async () => {
	const { host } = await resumedHost();
	await vi.advanceTimersByTimeAsync(resumeTimeoutMs);
	host.ready();
	expect(screen.getByText(/受付中 · まだ画面/)).toBeTruthy();
});

it("再接続の取り消し後は相手を限定せず通常の受信に戻る", async () => {
	const host = await listening({ token: "test", automatic: true });
	host.event(
		"message",
		JSON.stringify({ type: "request", device, nonce: crypto.randomUUID() }),
	);
	await screen.findByText("端末間の通信を確立しています…");
	host.native("active");
	host.native("lost");
	window.stopSession?.();
	await screen.findByText("接続中…");
	host.ready();
	expect(screen.getByText(/受付中 · まだ画面/)).toBeTruthy();
});

it("受付の再試行待ちに回線が戻ると同じ通信に一度だけ通知する", async () => {
	const host = await listening();
	host.event("retry", "60");
	window.dispatchEvent(new Event("online"));
	window.dispatchEvent(new Event("online"));
	expect(host.log.sent).toEqual(["online"]);
});

it("受付を停止した後の回線復帰は通知しない", async () => {
	const host = await listening({ token: "test" });
	host.event("retry", "60");
	window.stopSession?.();
	window.dispatchEvent(new Event("online"));
	expect(host.log.sent).toEqual(["close"]);
});

it("直前の相手への再接続中に仲介通信が途切れた場合は再接続の取消と表示する", async () => {
	const host = await listening({ token: "test", automatic: true });
	host.event(
		"message",
		JSON.stringify({ type: "request", device, nonce: crypto.randomUUID() }),
	);
	await screen.findByText("端末間の通信を確立しています…");
	host.native("active");
	vi.useFakeTimers();
	host.native("lost");
	await vi.advanceTimersByTimeAsync(retryDelayMs);
	host.event("retry", "8");
	expect(document.querySelector("#end")?.textContent).toBe("再接続を取り消す");
});

describe("受信設定", () => {
	it("Android起動時はGoに受付の可否を問い合わせる", () => {
		const { events } = setup("android");
		expect(events.at(-1)).toBe("startup");
	});

	it("受信停止を通信終了より先に通知する", async () => {
		const { events } = setup();
		window.startListening?.();
		await screen.findByText("受付中 · まだ画面は送信していません");
		fireEvent.click(screen.getByRole("button", { name: "受信を停止" }));
		expect(
			events.filter((event) => ["stopListening", "close"].includes(event)),
		).toEqual(["stopListening", "close"]);
	});

	it("手動開始では停止設定の解除をGoに依頼する", () => {
		const { events } = setup();
		const button = screen.getByRole("button", { name: "受信を開始" });
		trustedClick(button);
		expect(events.at(-1)).toBe("enableListening");
	});
});

it("受付の開始時点から受信停止と表示する", () => {
	setup();
	window.startListening?.();
	expect(document.querySelector("#end")?.textContent).toBe("受信を停止");
});

it("受付の再試行中はトレイにも受信停止の状態を伝える", async () => {
	const host = await listening({ token: "test" });
	host.event("retry", "8");
	expect(host.log.modes.at(-1)).toBe("starting");
});

it("直前の相手を待つ間はトレイに再接続中と伝える", async () => {
	const { host } = await resumedHost();
	expect(host.log.modes.at(-1)).toBe("resuming");
});

it("再接続を待つ場合は直前の相手と登録世代をGoに渡す", async () => {
	const { host } = await resumedHost();
	expect(host.log.routes.expected.at(-1)).toEqual({
		...device,
		binding: "a".repeat(bindingLength),
	});
});
it("再接続の待機期限を過ぎると相手の指定を解除する", async () => {
	const { host } = await resumedHost();
	await vi.advanceTimersByTimeAsync(resumeTimeoutMs);
	expect(host.log.routes.expected.at(-1)).toBeUndefined();
});

it("デスクトップではGoからの共有開始通知に対して開始要求を送り返さない", async () => {
	const host = await listening({
		platform: "darwin",
		token: "test",
		automatic: true,
	});
	host.event(
		"message",
		JSON.stringify({ type: "request", device, nonce: crypto.randomUUID() }),
	);
	await screen.findByText("端末間の通信を確立しています…");
	expect(host.log.permissions).toHaveLength(0);
});

it("別の接続の開始通知で現在の手動許可を閉じない", async () => {
	const host = await listening({ token: "test" });
	host.event(
		"message",
		JSON.stringify({ type: "request", device, nonce: crypto.randomUUID() }),
	);
	host.event("starting", crypto.randomUUID());
	expect(screen.getByText("60秒以内に応答してください。")).toBeTruthy();
});

it("トレイで停止した受信を閉じ、停止要求は送り返さない", async () => {
	const { events } = setup();
	window.startListening?.();
	await screen.findByText("受付中 · まだ画面は送信していません");
	window.listeningStopped?.();
	expect(
		events.filter((event) => ["stopListening", "close"].includes(event)),
	).toEqual(["close"]);
});
