// @vitest-environment happy-dom
import {
	cleanup,
	fireEvent,
	render,
	screen,
	waitFor,
} from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { App } from "./App";
import { replies } from "./replies";
import { startApp } from "./session";
import { bindNickname } from "./session/bindNickname";
import { challenge } from "./session/challenge";
import { self } from "./tests/self";
import { trustedClick } from "./tests/trustedClick";

afterEach(() => {
	cleanup();
	vi.unstubAllGlobals();
	delete replies.deviceReply;
	delete replies.endpointReply;
});

function field() {
	return screen.getByLabelText<HTMLInputElement>("端末名（任意）");
}

function start() {
	render(<App />);
	startApp("test", "darwin");

	return field();
}

function bridge() {
	const saved = { nickname: "" };
	const prefix = "sandwich:test:devices:";
	function postMessage(raw: string) {
		if (!raw.startsWith(prefix)) {
			return;
		}

		const req = JSON.parse(raw.slice(prefix.length));

		if (req.action === "nickname" && typeof req.nickname === "string") {
			saved.nickname = req.nickname;
		}

		replies.deviceReply?.({
			seq: req.seq,
			failed: false,
			self,
			devices: [],
			nickname: saved.nickname,
			signature: "",
		});
	}
	vi.stubGlobal("webkit", { messageHandlers: { external: { postMessage } } });

	return saved;
}

it("端末名を入力すると接続前に保存し起動し直すと復元する", async () => {
	const saved = bridge();
	const input = start();
	fireEvent.input(input, { target: { value: " 書斎 " } });
	await waitFor(() => expect(saved.nickname).toBe("書斎"));
	cleanup();
	const next = start();
	await waitFor(() => expect(next.value).toBe("書斎"));
});

it("空欄にした場合も保存する", async () => {
	const saved = bridge();
	saved.nickname = "書斎";
	const input = start();
	await waitFor(() => expect(input.value).toBe("書斎"));
	fireEvent.input(input, { target: { value: "" } });
	await waitFor(() => expect(saved.nickname).toBe(""));
});

it("仲介先を変更すると前の名前を消して新しい仲介先の設定を読む", async () => {
	const saved = bridge();
	saved.nickname = "書斎";
	const input = start();
	await waitFor(() => expect(input.value).toBe("書斎"));
	trustedClick(screen.getByText("仲介先を保存"));
	saved.nickname = "別の名前";
	const hasChanged = true;
	replies.endpointReply?.("https://next.example/", hasChanged);
	expect(input.value).toBe("");
	await waitFor(() => expect(input.value).toBe("別の名前"));
});

it("遅れて返った起動時の名前で編集中の入力を戻さない", async () => {
	render(<App />);
	const request = vi.fn().mockResolvedValue({ nickname: "以前" });
	const load = bindNickname(request);
	const pending = load();
	fireEvent.input(field(), { target: { value: "変更後" } });
	await pending;
	expect(field().value).toBe("変更後");
});

it("日本語の変換を確定してから保存する", () => {
	render(<App />);
	const request = vi.fn().mockResolvedValue({});
	bindNickname(request);
	fireEvent.input(field(), { target: { value: "しょ" }, isComposing: true });
	expect(request).not.toHaveBeenCalled();
	field().value = "書";
	fireEvent.compositionEnd(field());
	expect(request).toHaveBeenCalledWith("nickname", { nickname: "書" });
});

it("保存失敗が入力欄の近くに表示される", async () => {
	render(<App />);
	bindNickname(vi.fn().mockRejectedValue(Error()));
	fireEvent.input(field(), { target: { value: "書斎" } });
	expect(
		await screen.findByText("端末名を保存できませんでした。"),
	).toBeTruthy();
});

it("読み込み前に仲介先が変わっても前の名前を表示しない", async () => {
	render(<App />);
	const previous: { resolve?: (name: { nickname: string }) => void } = {};
	const delayed = new Promise<{ nickname: string }>((resolve) => {
		previous.resolve = resolve;
	});
	const request = vi
		.fn()
		.mockReturnValueOnce(delayed)
		.mockResolvedValue({ nickname: "新しい名前" });
	const load = bindNickname(request);
	const pending = load();
	await load();
	previous.resolve?.({ nickname: "以前" });
	await pending;
	expect(field().value).toBe("新しい名前");
});

it("発信は保存した端末名を使い入力欄の読み込みを待たない", async () => {
	const session = { role: "viewer", nonce: "local" };
	const request = vi
		.fn()
		.mockResolvedValueOnce({ nickname: "書斎", self, signature: "signed" })
		.mockResolvedValueOnce({ commitment: "test" });
	const send = vi.fn();
	await challenge(session, {
		connection: { current: session },
		options: { request },
		msg: { lease: true, nonce: "peer" },
		payload: JSON.stringify({ lease: true, nonce: "peer" }),
		id: "target",
		ws: { send },
	});
	expect(JSON.parse(send.mock.calls[0]?.[0]).name).toBe("書斎");
});
