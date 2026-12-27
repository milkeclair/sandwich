// @vitest-environment happy-dom

import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { App } from "./App";
import { replies } from "./replies";
import { startApp } from "./session";

afterEach(() => {
	cleanup();
	vi.unstubAllGlobals();
	delete replies.deviceReply;
});

function launch(platform: string, token = "test") {
	vi.stubGlobal("webkit", {
		messageHandlers: { external: { postMessage: vi.fn() } },
	});
	render(<App />);
	startApp(token, platform);

	return screen.getByText("復旧の許可");
}

it("Linuxの同梱画面で復旧の許可を選べる", () => {
	expect(launch("linux")).toMatchObject({ hidden: false });
});

it("Windowsの同梱画面で復旧の許可を選べる", () => {
	expect(launch("windows")).toMatchObject({ hidden: false });
});

it("Linuxの同梱画面の識別子がなければ許可の設定を出さない", () => {
	expect(launch("linux", "")).toMatchObject({ hidden: true });
});

it("macOSでは復旧受付の設定を出さない", () => {
	expect(launch("darwin")).toMatchObject({ hidden: true });
});

it("LinuxではWayVNCでの認証を案内する", () => {
	launch("linux");
	expect(screen.getByText(/WayVNCで認証/)).toBeTruthy();
});

it("WindowsではWindowsでの認証を案内する", () => {
	launch("windows");
	expect(screen.getByText(/Windowsで認証/)).toBeTruthy();
});

it("Linuxではログイン画面と端末登録の所有者が異なる場合の制限を伝える", () => {
	launch("linux");
	expect(
		screen.getByText(/ログイン画面と端末登録の所有者が異なる/),
	).toBeTruthy();
});
