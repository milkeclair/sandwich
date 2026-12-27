// @vitest-environment happy-dom
import { screen } from "@testing-library/react";
import { expect, it, vi } from "vitest";
import { listening } from "./tests/listener";

const approvalTimeoutMs = 60000;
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
