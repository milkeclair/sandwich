// @vitest-environment happy-dom

import {
	cleanup,
	fireEvent,
	render,
	screen,
	within,
} from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { App } from "./App";
import { bindDesktop } from "./session/desktop";
import { bindInput } from "./session/input";
import type { Viewer } from "./tests/viewer";

function open(protocol = "rdp") {
	vi.useFakeTimers();
	const { container } = render(<App />);
	const video = container.querySelector("canvas");
	const dialog = container.querySelector<HTMLDialogElement>("#desktopLogin");

	if (!video || !dialog) {
		throw Error("復旧画面がありません");
	}

	dialog.showModal = () => {
		dialog.open = true;
	};
	dialog.close = () => {
		dialog.open = false;
	};
	const current: Viewer = {
		nonce: "local",
		role: "viewer",
		matched: true,
		device: { id: "TEST", key: "test" },
	};
	const connection = { current };
	const finish = vi.fn(() => current.peer?.close());
	const postMessage = vi.fn();
	bindInput(connection, { video, finish });
	const receive = bindDesktop(connection, {
		video,
		bridge: { postMessage },
		finish,
		retry: vi.fn(),
		tray: vi.fn(),
	});
	receive({ id: "local", kind: "start", protocol });
	const prompt = {
		id: "local",
		kind: "login",
		host: "pc.example",
		token: "one",
	};

	return { dialog, postMessage, receive, prompt, finish };
}

afterEach(() => {
	cleanup();
	vi.useRealTimers();
});

it("今回の端末と証明書の照合名を表示する", () => {
	const { receive, prompt, dialog } = open();
	receive(prompt);
	expect(dialog.open).toBe(true);
	expect(screen.getByText("pc.example · TEST")).toBeTruthy();
});

it("以前の接続から届いた要求で開かない", () => {
	const { receive, prompt, dialog } = open();
	receive({ ...prompt, id: "old" });
	expect(dialog.open).toBe(false);
});

it("認証を一度だけローカルの処理に渡し遠隔入力へ送らない", () => {
	const { receive, prompt, postMessage, dialog } = open();
	receive(prompt);
	fireEvent.change(screen.getByLabelText("ユーザー名"), {
		target: { value: "sample" },
	});
	const password = screen.getByLabelText("パスワード");
	fireEvent.change(password, { target: { value: "fixture" } });
	fireEvent.keyDown(password, { code: "KeyA" });
	fireEvent.click(screen.getByText("サインイン"));
	receive(prompt);
	expect(postMessage.mock.calls).toEqual([
		[
			"sandwich:desktop:login:" +
				JSON.stringify({
					id: "local",
					token: "one",
					user: "sample",
					domain: "",
					password: "fixture",
				}),
		],
	]);
	expect(dialog.open).toBe(false);
	expect(password).toHaveProperty("value", "");
});

it("取り消しには入力を含めない", () => {
	const { receive, prompt, postMessage, dialog } = open();
	receive(prompt);
	fireEvent.change(screen.getByLabelText("パスワード"), {
		target: { value: "fixture" },
	});
	fireEvent.click(within(dialog).getByText("キャンセル"));
	expect(postMessage.mock.calls).toEqual([
		[
			"sandwich:desktop:login:" +
				JSON.stringify({ id: "local", token: "one", cancel: true }),
		],
	]);
});

it("切断した時に入力途中の内容を消す", () => {
	const { receive, prompt, dialog } = open();
	receive(prompt);
	const password = screen.getByLabelText("パスワード");
	fireEvent.change(password, { target: { value: "fixture" } });
	receive({ id: "local", kind: "end" });
	expect(dialog.open).toBe(false);
	expect(password).toHaveProperty("value", "");
});

it("WayVNCの認証ではドメイン欄を隠す", () => {
	const { receive, prompt } = open("vnc");
	receive(prompt);
	expect(
		screen.getByRole("dialog", { name: "WayVNC にサインイン" }),
	).toBeTruthy();
	expect(
		screen.queryByRole("textbox", { name: "ドメイン（任意）" }),
	).toBeNull();
});

it("Windowsではドメインを指定できる", () => {
	const { receive, prompt } = open();
	receive(prompt);
	expect(
		screen.getByRole("textbox", { name: "ドメイン（任意）" }),
	).toMatchObject({ disabled: false });
});

it("WayVNCの証明書エラーを接続方式とともに表示する", () => {
	const { receive, finish } = open("vnc");
	receive({ id: "local", kind: "end", reason: "certificate" });
	expect(finish).toHaveBeenCalledWith("WayVNCの証明書を確認できません。");
});

it("接続先の名前と証明書が一致しないときはWindows側の設定を案内する", () => {
	const { receive, finish } = open();
	receive({ id: "local", kind: "end", reason: "certificate_name" });
	expect(finish).toHaveBeenCalledWith(
		"接続先の名前と証明書が一致しません。Windows側のRDP証明書を確認してください。",
	);
});

it("発行元を信頼できないときは操作側での確認を案内する", () => {
	const { receive, finish } = open();
	receive({ id: "local", kind: "end", reason: "certificate_issuer" });
	expect(finish).toHaveBeenCalledWith(
		"この端末ではWindowsのRDP証明書の発行元を確認できません。",
	);
});

it("有効期間外の場合は証明書と時計の確認を案内する", () => {
	const { receive, finish } = open();
	receive({ id: "local", kind: "end", reason: "certificate_validity" });
	expect(finish).toHaveBeenCalledWith(
		"WindowsのRDP証明書が有効期間外です。証明書の期限とこの端末の日時を確認してください。",
	);
});
