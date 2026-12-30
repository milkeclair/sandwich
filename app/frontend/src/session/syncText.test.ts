// @vitest-environment happy-dom
import { afterEach, expect, it, vi } from "vitest";
import { requests } from "../copyRequests";
import { replies } from "../replies";
import type { Session } from "../sessionState";
import { syncText } from "./syncText";

function active() {
	const send = vi.fn();
	const postMessage = vi.fn();
	requests.desktop = { postMessage };
	const session: Session = {
		active: true,
		enabled: true,
		generation: 2,
		nonce: "alice",
		channel: { readyState: "open", send, bufferedAmount: 0 },
	};
	syncText(session, { clipboard: "start" });

	return { session, send, postMessage };
}

afterEach(() => {
	delete requests.desktop;
	delete replies.textReply;
});

it("共有開始前の要求で読み取らない", () => {
	const postMessage = vi.fn();
	requests.desktop = { postMessage };
	syncText({ nonce: "alice" }, { clipboard: "start" });
	expect(postMessage).not.toHaveBeenCalled();
});

it("別の接続の応答を送らない", () => {
	const { session, send } = active();
	replies.textReply?.("other", "QQ==");
	session.stopText?.();
	expect(send).not.toHaveBeenCalled();
});

it("受信した文字列をローカルに渡す", () => {
	const { session, postMessage } = active();
	syncText(session, { clipboard: "text", value: "QQ==" });
	expect(postMessage).toHaveBeenCalledWith(
		'sandwich:clipboard:{"action":"write","id":"alice","value":"QQ=="}',
	);
	session.stopText?.();
});

it("切断後は遅れて届いた応答を送らない", () => {
	const { session, send } = active();
	const delayed = replies.textReply;
	session.stopText?.();
	delayed?.("alice", "QQ==");
	expect(send).not.toHaveBeenCalled();
});

it("Androidでは新規コピーの通知を使い接続前の内容を読み出さない", () => {
	vi.useFakeTimers();
	const postMessage = vi.fn();
	vi.stubGlobal("sandwichAndroid", { postMessage });
	const session: Session = {
		active: true,
		enabled: true,
		nonce: "test",
		channel: { readyState: "open", bufferedAmount: 0, send: vi.fn() },
	};
	try {
		syncText(session, { clipboard: "start" });
		const period = 1000;
		vi.advanceTimersByTime(period);
		expect(postMessage.mock.calls).toEqual([
			['sandwich:clipboard:{"action":"start","id":"test"}'],
		]);
	} finally {
		session.stopText?.();
		vi.unstubAllGlobals();
		vi.useRealTimers();
	}
});

it("Androidへ送信する間は相手からの書き戻しを拒否する", () => {
	const postMessage = vi.fn();
	requests.desktop = { postMessage };
	const session: Session = {
		active: true,
		enabled: true,
		nonce: "test",
		channel: { readyState: "open", bufferedAmount: 0, send: vi.fn() },
	};
	syncText(session, { clipboard: "start", sendOnly: true });
	postMessage.mockClear();
	syncText(session, { clipboard: "text", value: "QQ==" });
	session.stopText?.();
	expect(postMessage.mock.calls).toEqual([
		['sandwich:clipboard:{"action":"stop","id":"test"}'],
	]);
});

it("一方向の共有では送信中と表示して新しいコピーを届ける", () => {
	const postMessage = vi.fn();
	const send = vi.fn();
	requests.desktop = { postMessage };
	const label = document.createElement("small");
	label.id = "textSync";
	document.body.append(label);
	const session: Session = {
		active: true,
		enabled: true,
		generation: 1,
		nonce: "test",
		channel: { readyState: "open", bufferedAmount: 0, send },
	};
	try {
		syncText(session, { clipboard: "start", sendOnly: true });
		replies.textReply?.("test", "QQ==");
		expect(label.textContent).toBe("テキスト送信中");
		expect(send).toHaveBeenCalledWith(
			'{"kind":"clipboard","generation":1,"value":"QQ=="}',
		);
	} finally {
		session.stopText?.();
		label.remove();
	}
});
