// @vitest-environment happy-dom

import { afterEach, expect, it, vi } from "vitest";
import { replies } from "./replies";
import { peer } from "./session/peer";

const deadlineMs = 25000;

function setup() {
	vi.useFakeTimers();
	vi.stubGlobal("RTCPeerConnection", vi.fn());
	document.body.innerHTML = '<div id="status"></div>';
	const session: {
		resume?: { local: string; device: { id: string; key: string } };
		channel?: {
			readyState: string;
			bufferedAmount: number;
			send: (raw: string) => void;
		};
	} = { resume: { local: "original", device: { id: "peer", key: "test" } } };
	const connection: { current: typeof session | null } = { current: session };
	const retry = vi.fn();
	const finish = vi.fn();
	const viewer = peer(connection, {
		retry,
		finish,
		bridge: { postMessage: vi.fn() },
		describe: vi.fn(),
		receive: vi.fn(),
		watch: vi.fn(),
		video: document.createElement("canvas"),
		activate: vi.fn(),
	});

	return { viewer, session, retry, finish, connection };
}

afterEach(() => {
	vi.useRealTimers();
	vi.unstubAllGlobals();
	document.body.replaceChildren();
	delete replies.viewerReply;
});

it("通常画面への移行中に通信開始を待ち切れなければ残りの試行を問い合わせる", () => {
	const { viewer, session, retry } = setup();
	viewer.prepare(session);
	vi.advanceTimersByTime(deadlineMs);
	expect(retry).toHaveBeenCalledWith(session, "failed");
});

it("Linuxでも操作経路が開かないまま時間切れになれば残りの試行を問い合わせる", () => {
	const { viewer, session, retry } = setup();
	viewer.prepareLinux(session, "offer");
	vi.advanceTimersByTime(deadlineMs);
	expect(retry).toHaveBeenCalledWith(session, "failed");
});

it("初回の通信開始が時間切れになっても自動で再送しない", () => {
	const { viewer, session, finish } = setup();
	delete session.resume;
	viewer.prepare(session);
	vi.advanceTimersByTime(deadlineMs);
	expect(finish).toHaveBeenCalledOnce();
});

it("操作経路が開いた後の映像待ちでは表示できないことを伝える", () => {
	const { viewer, session, finish } = setup();
	viewer.prepare(session);
	session.channel = { send: vi.fn(), bufferedAmount: 0, readyState: "open" };
	vi.advanceTimersByTime(deadlineMs);
	expect(finish).toHaveBeenCalledOnce();
});

it("取り消した再接続のタイマーが動いても再送しない", () => {
	const { viewer, session, connection, retry } = setup();
	viewer.prepare(session);
	connection.current = null;
	vi.advanceTimersByTime(deadlineMs);
	expect(retry).not.toHaveBeenCalled();
});

it("操作経路の準備中に時間切れになったら通信失敗として扱う", () => {
	const { viewer, session, retry } = setup();
	session.channel = {
		send: vi.fn(),
		bufferedAmount: 0,
		readyState: "connecting",
	};
	viewer.prepare(session);
	vi.advanceTimersByTime(deadlineMs);
	expect(retry).toHaveBeenCalledWith(session, "failed");
});
