// @vitest-environment happy-dom

import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { App } from "./App";
import { bindDevices } from "./session/devices";
import { query } from "./session/query";
import { device } from "./tests/device";
import { self } from "./tests/self";
import { trustedClick } from "./tests/trustedClick";

const bindingLength = 64;
afterEach(cleanup);

it("登録済み端末ごとに現在の許可設定を表示する", async () => {
	render(<App />);
	const request = async () => ({
		seq: 1,
		failed: false,
		self,
		devices: [
			{ ...device, binding: "a".repeat(bindingLength), automatic: true },
		],
	});
	bindDevices(
		{},
		{
			request,
			home: document.body,
			bridge: null,
			connect: vi.fn(),
			finish: vi.fn(),
		},
	);
	fireEvent.click(screen.getByRole("button", { name: "登録済み端末" }));
	const mode = await screen.findByRole("listbox", {
		name: `${device.id} からの遠隔操作`,
	});
	expect(mode).toHaveProperty("value", "auto");
});

it("自分の端末では他の端末だけに失効操作を表示する", async () => {
	render(<App />);
	const home = query("#home");
	const request = vi.fn().mockResolvedValue({
		self,
		owned: [
			{ ...device, name: "PC", seen: 0 },
			{ ...self, name: "Mac", seen: 0 },
		],
	});
	bindDevices(
		{},
		{ home, request, bridge: null, connect: vi.fn(), finish: vi.fn() },
	);
	fireEvent.click(screen.getByText("自分の端末"));
	fireEvent.click(await screen.findByText("失効"));
	expect(screen.getByText(`${device.id} を失効`)).toBeTruthy();
	fireEvent.click(screen.getByText("取り消す"));
	expect(request).toHaveBeenCalledTimes(1);
});

it("旧版の登録は再照合するまで自動許可を選べない", async () => {
	render(<App />);
	const request = async () => ({
		seq: 1,
		failed: false,
		self,
		devices: [{ ...device, automatic: false }],
	});
	bindDevices(
		{},
		{
			request,
			home: document.body,
			bridge: null,
			connect: vi.fn(),
			finish: vi.fn(),
		},
	);
	fireEvent.click(screen.getByRole("button", { name: "登録済み端末" }));
	const mode = await screen.findByRole("listbox", {
		name: `${device.id} からの遠隔操作`,
	});
	expect(mode).toMatchObject({ disabled: true });
});

it("自分の端末一覧を閉じた後は古い失効ボタンを押しても失効しない", async () => {
	render(<App />);
	const home = query("#home");
	const request = vi
		.fn()
		.mockResolvedValue({ self, owned: [{ ...device, seen: 0 }], devices: [] });
	bindDevices(
		{},
		{ home, request, bridge: null, connect: vi.fn(), finish: vi.fn() },
	);
	fireEvent.click(screen.getByText("自分の端末"));
	fireEvent.click(await screen.findByText("失効"));
	const confirm = screen.getByText(`${device.id} を失効`);
	fireEvent.click(screen.getByRole("button", { name: "登録済み端末" }));
	await screen.findByText("登録済みの端末はありません。");
	await trustedClick(confirm);
	expect(request.mock.calls).toEqual([["owned"], ["list"]]);
});

it("確認した端末だけの登録を失効する", async () => {
	render(<App />);
	const home = query("#home");
	const remote = { ...device, seen: 0 };
	const request = vi.fn().mockResolvedValue({ self, owned: [remote] });
	bindDevices(
		{},
		{ home, request, bridge: null, connect: vi.fn(), finish: vi.fn() },
	);
	fireEvent.click(screen.getByText("自分の端末"));
	fireEvent.click(await screen.findByText("失効"));
	await trustedClick(screen.getByText(`${device.id} を失効`));
	expect(request.mock.calls).toEqual([
		["owned"],
		["disable", { device: remote }],
	]);
});

it("登録済み端末の読み込み中に自分の端末へ切り替えたら古い一覧を表示しない", async () => {
	render(<App />);
	const home = query("#home");
	const request = vi
		.fn()
		.mockImplementationOnce(async () => {
			await Promise.resolve();

			return { self, devices: [device] };
		})
		.mockResolvedValue({ self, owned: [] });
	bindDevices(
		{},
		{ home, request, bridge: null, connect: vi.fn(), finish: vi.fn() },
	);
	const pending = trustedClick(
		screen.getByRole("button", { name: "登録済み端末" }),
	);
	await trustedClick(screen.getByText("自分の端末"));
	await pending;
	expect(screen.queryByRole("button", { name: device.id })).toBeNull();
});
