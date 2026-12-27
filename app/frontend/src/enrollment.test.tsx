// @vitest-environment happy-dom

import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { App } from "./App";
import { replies } from "./replies";
import { bindDevices } from "./session/devices";
import { query } from "./session/query";
import { trustedClick } from "./tests/trustedClick";

afterEach(() => {
	cleanup();
	delete replies.signalReply;
	delete replies.deviceReply;
	vi.unstubAllGlobals();
});

it("スクリプトが生成したクリックでは端末登録を依頼しない", async () => {
	const request = vi.fn();
	render(<App />);
	const home = query("#home");
	bindDevices(
		{ enrollment: "host" },
		{ home, request, bridge: null, connect: vi.fn(), finish: vi.fn() },
	);
	const button = screen.getByText("この端末を登録");
	button.hidden = false;
	fireEvent.click(button);
	expect(request).not.toHaveBeenCalled();
});
const enrolled = async () => ({
	seq: 1,
	failed: false,
	devices: [],
	self: { id: "ABCD-EFGH-JKMN", key: "test" },
});

function setup(role: "host" | "viewer", request = enrolled) {
	render(<App />);
	const connect = vi.fn();
	const home = query("#home");
	bindDevices(
		{ enrollment: role },
		{ home, request, bridge: null, connect, finish: vi.fn() },
	);
	const button = screen.getByText("この端末を登録");
	button.hidden = false;

	return {
		connect,
		submit: () => press("この端末を登録"),
	};
}
it("受信の初回登録に成功したら受付を再開する", async () => {
	const { connect, submit } = setup("host");
	await submit();
	expect(connect).toHaveBeenCalledWith("host");
});
it("操作側の登録時は意図しない受信を始めない", async () => {
	const { connect, submit } = setup("viewer");
	await submit();
	expect(connect).not.toHaveBeenCalled();
});
it("登録に失敗した場合は受付開始を保留する", async () => {
	const { connect, submit } = setup("host", async () => {
		throw Error();
	});
	await submit();
	expect(connect).not.toHaveBeenCalled();
});

it("再登録した操作側では新しい端末IDを表示する", async () => {
	const { submit } = setup("viewer");
	await submit();
	expect(document.querySelector("#self")?.textContent).toBe(
		"この端末 ABCD-EFGH-JKMN",
	);
});

it("登録結果が不明なときは再接続前に同じ登録を再送できない", async () => {
	const request = vi.fn(async () => {
		throw Error();
	});
	const { submit } = setup("viewer", request);
	await submit();
	await submit();
	expect(request).toHaveBeenCalledTimes(1);
});

it("受信の登録では受信用の署名を依頼する", async () => {
	const request = vi.fn(enrolled);
	const { submit } = setup("host", request);
	await submit();
	expect(request).toHaveBeenCalledWith("enroll-host", { device: undefined });
});

it("操作側の登録では受信用の署名を依頼しない", async () => {
	const request = vi.fn(enrolled);
	const { submit } = setup("viewer", request);
	await submit();
	expect(request).toHaveBeenCalledWith("enroll", { device: undefined });
});

it("自分の端末では受信用に登録した端末を識別できる", async () => {
	render(<App />);
	const home = query("#home");
	const self = { id: "ABCD-EFGH-JKMN", key: "key" };
	const request = async () => ({
		self,
		seq: 1,
		failed: false,
		devices: [],
		owned: [{ ...self, name: "PC", seen: 0, receiver: true }],
	});
	bindDevices(
		{},
		{ home, request, bridge: null, connect: vi.fn(), finish: vi.fn() },
	);
	fireEvent.click(screen.getByText("自分の端末"));
	expect(await screen.findByText(/受信登録済み/)).toBeTruthy();
});

const generationLength = 32;
const local = {
	id: "ABCD-EFGH-JKMN",
	key: "key",
	generation: "1".repeat(generationLength),
	receiver: false,
};

async function directory(device = local) {
	render(<App />);
	const home = query("#home");
	const request = vi.fn(async () => ({
		self: local,
		seq: 1,
		failed: false,
		devices: [],
		owned: [{ ...device, seen: 0 }],
	}));
	bindDevices(
		{},
		{ home, request, bridge: null, connect: vi.fn(), finish: vi.fn() },
	);
	fireEvent.click(screen.getByText("自分の端末"));
	await screen.findByText(/最終認証/);

	return request;
}

function press(label: string) {
	return trustedClick(screen.getByText(label));
}

it("別端末には受信登録の操作を表示しない", async () => {
	await directory({ ...local, key: "other" });
	expect(screen.queryByText("受信用に登録")).toBeNull();
});

it("受信登録の変更後に台帳を読み直す", async () => {
	const request = await directory();
	await press("受信用に登録");
	expect(request.mock.calls).toEqual([
		["owned"],
		["enable-host", { device: { ...local, seen: 0 } }],
		["owned"],
	]);
});

it("受信登録を解除しても端末を失効させない", async () => {
	const device = { ...local, receiver: true };
	const request = await directory(device);
	await press("受信登録を解除");
	expect(request).toHaveBeenCalledWith("disable-host", {
		device: { ...device, seen: 0 },
	});
});

it("登録結果が不明なら一覧の再取得を案内する", async () => {
	const request = await directory();
	request.mockRejectedValueOnce(Error());
	await press("受信用に登録");
	expect(screen.getByText(/受信登録の変更結果を確認できません/)).toBeTruthy();
});

it("スクリプトによる受信登録を拒否する", async () => {
	const request = await directory();
	fireEvent.click(screen.getByText("受信用に登録"));
	expect(request).toHaveBeenCalledTimes(1);
});
