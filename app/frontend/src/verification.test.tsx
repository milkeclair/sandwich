// @vitest-environment jsdom
import { act, fireEvent, screen } from "@testing-library/react";
import { expect, it, vi } from "vitest";
import { connect } from "./signaling";
import { device } from "./tests/device";
import { dial } from "./tests/dial";
import { listening } from "./tests/listener";
import { setup } from "./tests/startup";

it("発信の本人確認が時間切れになったら元の受付だけを再開する", async () => {
	const host = await listening({ token: "test" });
	await dial();
	host.event("login");
	host.event("close", "login");
	await vi.waitFor(() =>
		expect(host.log.routes.paths).toEqual([
			host.log.routes.paths[0],
			`/v2/viewer/${device.id}`,
			host.log.routes.paths[0],
		]),
	);
});

it("受信停止中に発信の本人確認が時間切れになっても受付を開始しない", async () => {
	const host = await listening({ token: "test" });
	window.stopSession?.();
	await dial();
	host.event("login");
	host.event("close", "login");
	await Promise.resolve();
	expect(host.log.modes.at(-1)).toBe("idle");
});

it("受信自体の本人確認が時間切れになったら再度ログインを要求しない", async () => {
	const host = await listening({ token: "test" });
	host.event("login");
	host.event("close", "login");
	await Promise.resolve();
	expect(host.log.modes.at(-1)).toBe("idle");
});

it("受信再開が拒否された後は本人確認の操作を待つ", async () => {
	const host = await listening();
	act(() => host.event("close", "denied"));
	expect(
		screen.getByRole("button", { name: "本人確認して受信を開始" }),
	).toBeTruthy();
});

it("失効の通知を受けただけでは再登録を要求しない", async () => {
	const host = await listening();
	act(() => host.event("close", "revoked"));
	expect(
		screen.queryByRole("button", { name: "受信用にこの端末を登録" }),
	).toBeNull();
});

it("スクリプトのクリックで本人確認付きの受付に切り替えない", async () => {
	const host = await listening();
	act(() => host.event("close", "denied"));
	const button = screen.getByRole("button", { name: "本人確認して受信を開始" });
	fireEvent.click(button);
	expect(button.hidden).toBe(false);
});

it("本人確認を選んだ接続だけGoに確認を依頼する", () => {
	const postMessage = vi.fn();
	const socket = connect(
		{ postMessage },
		{ path: "/v2/host/ABCD-EFGH-JKMN", login: vi.fn(), shouldVerify: true },
	);
	socket.close();
	expect(postMessage.mock.calls[0][0]).toContain('"Data":"verify"');
});

it("通常の受付開始は本人確認方式を上書きしない", () => {
	const postMessage = vi.fn();
	const socket = connect(
		{ postMessage },
		{ path: "/v2/host/ABCD-EFGH-JKMN", login: vi.fn() },
	);
	socket.close();
	expect(postMessage.mock.calls[0][0]).toContain('"Data":""');
});

it("所有者が明示した場合だけ本人確認を伴う受信開始をGoに依頼する", async () => {
	const { events } = setup();
	const button = screen.getByText("本人確認して受信を開始");
	button.hidden = false;

	if (!button.onclick) {
		throw Error();
	}

	await Reflect.apply(button.onclick, button, [{ isTrusted: true }]);
	expect(events.at(-1)).toBe("verifyListening");
});

it("ログアウトしても次回起動時の受信停止を保存できなかった場合は案内する", () => {
	setup();
	const reply = Reflect.get(window, "logoutReply");

	if (typeof reply !== "function") {
		throw Error();
	}

	const hasLoggedOut = true;
	const isSaved = false;
	reply(hasLoggedOut, isSaved);
	expect(
		screen.getByText(/ログアウトしました。停止設定を保存できず/),
	).toBeTruthy();
});

it("別のSandwichが受信しているときはローカルの重複と案内する", async () => {
	const host = await listening();
	act(() => host.event("close", "in_use"));
	expect(
		screen.getByText("別のSandwichがこの端末の受信を管理しています。"),
	).toBeTruthy();
});

it("登録済みの発信では接続先の鍵と発信番号を開始時だけ送る", () => {
	const sent: string[] = [];
	const path = `/v2/viewer/${device.id}`;
	const socket = connect(
		{ postMessage: (raw) => sent.push(raw) },
		{
			path,
			login: vi.fn(),
			target: { expected: device, local: "nonce", isDesktopOnly: true },
		},
	);
	socket.close();
	const prefix = "sandwich:signal:";
	const { ID } = JSON.parse(sent[0].slice(prefix.length));
	expect(sent).toEqual([
		prefix +
			JSON.stringify({
				ID,
				Action: "connect",
				Path: path,
				Data: "",
				Local: "nonce",
				DesktopOnly: true,
				Expected: device,
				Name: "",
			}),
		prefix + JSON.stringify({ ID, Action: "close", Path: path, Data: "" }),
	]);
});
