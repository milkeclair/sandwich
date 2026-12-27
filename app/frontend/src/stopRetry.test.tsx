// @vitest-environment happy-dom

import { render, screen } from "@testing-library/react";
import { expect, it, vi } from "vitest";
import { App } from "./App";
import { bindHome } from "./session/home";
import { query } from "./session/query";
import { device } from "./tests/device";
import { listening } from "./tests/listener";

const halfDelayMs = 500;
const retryDelayMs = 1000;

it("受信停止の通知が再接続待ちに届いたら受信の再試行を破棄する", async () => {
	const host = await listening({ token: "test", automatic: true });
	host.event(
		"message",
		JSON.stringify({ type: "request", device, nonce: crypto.randomUUID() }),
	);
	await screen.findByText("端末間の通信を確立しています…");
	host.native("active");
	vi.useFakeTimers();
	host.native("lost");
	await vi.advanceTimersByTimeAsync(halfDelayMs);
	window.listeningStopped?.();
	await vi.advanceTimersByTimeAsync(retryDelayMs);
	expect(host.log.routes.connections).toHaveLength(1);
});

it("再接続先を確認している間に受信停止が届いたら待機しない", async () => {
	const host = await listening({ token: "test", automatic: true });
	host.event(
		"message",
		JSON.stringify({ type: "request", device, nonce: crypto.randomUUID() }),
	);
	await screen.findByText("端末間の通信を確立しています…");
	host.native("active");
	vi.useFakeTimers();
	host.native("lost");
	window.listeningStopped?.();
	await vi.advanceTimersByTimeAsync(retryDelayMs);
	expect(host.log.routes.connections).toHaveLength(1);
});

it("操作側が別端末に再接続する間は受信の停止で発信を取り消さない", () => {
	render(<App />);
	const finish = vi.fn();
	const connection = { pendingRetry: { role: "viewer" } };
	bindHome(connection, {
		token: "test",
		bridge: { postMessage: vi.fn() },
		updates: query("#updates"),
		transmit: vi.fn(),
		tray: vi.fn(),
		connect: vi.fn(),
		finish,
	});
	window.listeningStopped?.();
	expect(finish).not.toHaveBeenCalled();
});
