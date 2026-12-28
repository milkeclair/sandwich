// @vitest-environment happy-dom

import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { App } from "./App";
import { bindDevices } from "./session/devices";
import { device } from "./tests/device";
import { self } from "./tests/self";
import { trustedClick } from "./tests/trustedClick";

afterEach(cleanup);

const bindingLength = 64;

it("登録済みの相手を現地で選んだ場合だけ管理操作を準備できる", async () => {
	render(<App />);
	const registered = {
		...device,
		binding: "a".repeat(bindingLength),
		automatic: false,
	};
	const request = vi.fn().mockResolvedValue({
		self,
		devices: [registered],
		notice: "管理操作を準備しました。",
	});
	bindDevices(
		{ administrative: true },
		{
			request,
			home: document.body,
			bridge: null,
			connect: vi.fn(),
			finish: vi.fn(),
		},
	);

	fireEvent.click(screen.getByRole("button", { name: "登録済み端末" }));
	const button = await screen.findByRole("button", {
		name: `${device.id} の管理操作を準備（UAC を含む）`,
	});
	fireEvent.click(button);
	expect(request).not.toHaveBeenCalledWith(
		"administrative-prepare",
		expect.anything(),
	);

	await trustedClick(button);
	expect(request).toHaveBeenCalledWith("administrative-prepare", {
		device: registered,
	});
	expect(screen.queryByText("管理操作を準備しました。")).not.toBeNull();
});

it("未照合の登録には管理操作の準備を表示しない", async () => {
	render(<App />);
	const request = vi.fn().mockResolvedValue({
		self,
		devices: [{ ...device, automatic: false }],
	});
	bindDevices(
		{ administrative: true },
		{
			request,
			home: document.body,
			bridge: null,
			connect: vi.fn(),
			finish: vi.fn(),
		},
	);
	fireEvent.click(screen.getByRole("button", { name: "登録済み端末" }));
	await screen.findByRole("button", { name: device.id });
	expect(screen.queryByRole("button", { name: /管理操作を準備/ })).toBeNull();
});

it("登録端末の管理操作の許可を明示的に保存し、同じ端末から取り消せる", async () => {
	render(<App />);
	const registered = {
		...device,
		binding: "a".repeat(bindingLength),
		automatic: false,
	};
	const allowed = { ...registered, administrative: true };
	const permissionView = { current: registered };
	const request = vi.fn(async (action: string) => {
		if (action === "administrative-allow") {
			permissionView.current = allowed;
		} else if (action === "administrative-revoke") {
			permissionView.current = registered;
		}

		return { self, devices: [permissionView.current], seq: 1, failed: false };
	});
	bindDevices(
		{ administrative: true },
		{
			request,
			home: document.body,
			bridge: null,
			connect: vi.fn(),
			finish: vi.fn(),
		},
	);

	fireEvent.click(screen.getByRole("button", { name: "登録済み端末" }));
	const button = await screen.findByRole("button", {
		name: `${device.id} の管理操作を許可（UAC を含む）`,
	});
	fireEvent.click(button);
	expect(request).not.toHaveBeenCalledWith(
		"administrative-allow",
		expect.anything(),
	);

	await trustedClick(button);
	expect(request).toHaveBeenCalledWith("administrative-allow", {
		device: registered,
	});

	const revoke = await screen.findByRole("button", {
		name: `${device.id} の管理操作の許可を取り消す`,
	});
	await trustedClick(revoke);
	expect(request).toHaveBeenCalledWith("administrative-revoke", {
		device: allowed,
	});
});
