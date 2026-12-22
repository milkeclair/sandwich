// @vitest-environment jsdom
import { act, cleanup, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import { App } from "./App";
import { record } from "./Diagnostics";
import { closeMessage } from "./session/closeMessage";
import { parseId } from "./session/parseId";
import { startApp } from "./session.js";

afterEach(cleanup);

describe("端末への接続", () => {
	it("小文字の手入力を端末IDに整える", () => {
		expect(parseId("abcdefghjkmn")).toBe("ABCD-EFGH-JKMN");
	});

	it("コピーした端末IDを受け付ける", () => {
		expect(parseId(" CBTR-DBQT-MBFE ")).toBe("CBTR-DBQT-MBFE");
	});

	it("Macの端末IDを同梱画面の識別子付きでコピーする", async () => {
		const user = userEvent.setup();
		const prefix = "sandwich:test:copy:";
		const postMessage = vi.fn((message: string) => {
			if (message.startsWith(prefix)) {
				const request = JSON.parse(message.slice(prefix.length));
				window.copyReply?.(request.seq, true);
			}
		});
		vi.stubGlobal("webkit", { messageHandlers: { external: { postMessage } } });
		try {
			render(<App />);
			startApp("test", "darwin");
			const waiting = document.getElementById("waiting");
			const number = document.getElementById("number");

			if (!waiting || !number) {
				throw Error();
			}

			waiting.hidden = false;
			number.textContent = "ABCD-EFGH-JKMN";
			await user.click(within(waiting).getByRole("button", { name: "コピー" }));
			await screen.findByText("コピー済み");
			expect(postMessage).toHaveBeenCalledWith(
				expect.stringContaining('"text":"ABCD-EFGH-JKMN"'),
			);
		} finally {
			vi.unstubAllGlobals();
		}
	});

	it("Androidの保存画面に表示中の診断ログを渡す", async () => {
		const user = userEvent.setup();
		const postMessage = vi.fn();
		vi.stubGlobal("sandwichAndroid", { postMessage });
		try {
			render(<App />);
			startApp();
			await user.click(screen.getByText("診断ログ"));
			const logs = screen.getByText("診断ログ").closest("details");

			if (!logs) {
				throw Error();
			}

			const panel = within(logs);
			const enabled = panel.getByRole("checkbox");
			await user.click(enabled);
			act(() => record("接続に失敗"));
			await user.click(enabled);
			const text = logs.querySelector("pre")?.textContent;
			await user.click(panel.getByRole("button", { name: "保存" }));
			expect(postMessage).toHaveBeenCalledWith("sandwich:save:" + text);
			act(() => window.saveReply?.("saved"));
			await user.click(panel.getByRole("button", { name: "クリア" }));
		} finally {
			vi.unstubAllGlobals();
		}
	});

	it("確認コードを接続先に使えない", () => {
		expect(parseId("042 817 305")).toBeNull();
	});

	it("末尾の余分な文字を切り捨てない", () => {
		expect(parseId("ABCD-EFGH-JKMNA")).toBeNull();
	});

	it("端末IDの桁数が足りないときは入力方法を示す", async () => {
		const user = userEvent.setup();
		render(<App />);
		startApp("", "linux");

		await user.type(
			screen.getByRole("textbox", { name: "相手の端末ID" }),
			"ABCD-EFGH",
		);
		await user.click(screen.getByRole("button", { name: "接続を要求" }));

		expect(screen.getByRole("status").textContent).toBe(
			"端末 ID を ABCD-EFGH-JKMN の形式で入力してください。",
		);
	});

	it("着信前は操作を許可するボタンを表示しない", () => {
		render(<App />);

		expect(screen.queryByRole("button", { name: "許可して登録" })).toBeNull();
	});

	it("起動直後は診断ログの記録がオフになっている", async () => {
		const user = userEvent.setup();
		render(<App />);

		await user.click(screen.getByText("診断ログ"));

		expect(
			screen.getByRole("checkbox", { name: "この起動中に記録" }),
		).toHaveProperty("checked", false);
	});
});

describe("画面共有開始前の切断", () => {
	it("相手の終了通知が先に届いてもホストの権限エラーを表示する", () => {
		const session = {
			role: "host",
			blockReason: "画面収録を許可してください。",
		};
		expect(closeMessage(session, "相手が切断しました。")).toBe(
			session.blockReason,
		);
	});

	it("操作経路の確立後は接続先での確認箇所を表示する", () => {
		const session = { role: "viewer", channel: {}, active: false };
		expect(closeMessage(session, "相手が切断しました。")).toContain(
			"画面共有の権限",
		);
	});

	it("操作中の明示的な切断は元の理由を表示する", () => {
		const session = { role: "viewer", channel: {}, active: true };
		expect(closeMessage(session, "相手が切断しました。")).toBe(
			"相手が切断しました。",
		);
	});

	it("操作経路が開く前は直接通信の失敗を表示する", () => {
		const session = { role: "viewer" };
		expect(closeMessage(session, "端末間の直接通信を確立できません。")).toBe(
			"端末間の直接通信を確立できません。",
		);
	});
});

describe("仲介先の設定", () => {
	afterEach(() => {
		vi.unstubAllGlobals();
	});

	function settings() {
		const postMessage = vi.fn();
		vi.stubGlobal("webkit", { messageHandlers: { external: { postMessage } } });
		render(<App />);
		startApp("test", "darwin");
		const reply = (
			window as Window & {
				endpointReply?: (url: string, saved: boolean | null) => void;
			}
		).endpointReply;

		if (!reply) {
			throw Error();
		}

		const field = screen.getByLabelText<HTMLInputElement>("仲介先URL");
		const save = screen.getByText("仲介先を保存");

		return { postMessage, reply, field, save };
	}

	it("現在の仲介先を編集欄に表示する", () => {
		const { reply, field } = settings();
		reply("https://first.example/", null);
		expect(field.value).toBe("https://first.example/");
	});

	it("設定の保存には同梱画面の識別子を付ける", () => {
		const { field, save, postMessage } = settings();
		field.value = "https://next.example/";
		save.onclick?.call(save, { isTrusted: true } as PointerEvent);
		expect(postMessage).toHaveBeenCalledWith(
			"sandwich:test:endpoint:https://next.example/",
		);
	});

	it("仲介先の変更後は以前の登録一覧を残さない", () => {
		const { save, reply } = settings();
		const peers = document.querySelector("#peers");

		if (!peers) {
			throw Error();
		}

		peers.textContent = "以前の端末";
		save.onclick?.call(save, { isTrusted: true } as PointerEvent);
		reply("https://next.example/", true);
		expect(peers.textContent).toBe("");
	});
});

it("操作メニューを閉じると映像にフォーカスを戻す", async () => {
	render(<App />);
	startApp();
	const tools = document.querySelector("details#tools");
	const video = document.querySelector("canvas");

	if (!(tools instanceof HTMLDetailsElement) || !video) {
		throw Error();
	}

	tools.hidden = video.hidden = false;
	const toggle = within(tools).getByText("操作");
	const user = userEvent.setup();
	await user.click(toggle);
	await user.click(toggle);
	expect(document.activeElement).toBe(video);
});
