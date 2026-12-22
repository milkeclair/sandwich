// @vitest-environment jsdom

import { afterEach, expect, it, vi } from "vitest";
import { replies } from "./replies";
import { channel } from "./session/channel";

const bindingLength = 64;
const retryDelayMs = 1000;

import { recovery } from "./session/retry";
import { socket } from "./session/socket";

afterEach(() => {
	vi.useRealTimers();
});

function incoming(resume: boolean) {
	vi.useFakeTimers();
	const device = { id: "ABCD-EFGH-JKMN" };
	const current = {
		role: "viewer",
		device,
		resume: resume ? { device } : undefined,
	};
	const state: { current: typeof current | null } = { current };
	const finish = vi.fn(() => {
		state.current = null;
	});
	const retry = vi.fn();

	const receive = channel(state, {
		platform: "windows",
		token: "",
		video: {},
		fps: {},
		activate: vi.fn(),
		adapt: vi.fn(),
		play: vi.fn(),
		retry,
		finish,
	});
	const wire = { onclose: () => {}, onmessage: (_event: MessageEvent) => {} };
	receive(current, wire);

	return { wire, retry, finish };
}

it("再接続の最初の映像が届く前に操作経路が切れても再試行の可否を問い合わせる", () => {
	const { wire, retry } = incoming(true);
	wire.onclose();
	expect(retry).toHaveBeenCalledOnce();
});

it("初回の映像が届く前に操作経路が切れた場合は自動で再送しない", () => {
	const { wire, retry } = incoming(false);
	wire.onclose();
	expect(retry).not.toHaveBeenCalled();
});

it("相手の切断通知で再接続を続けない", () => {
	const { wire, retry, finish } = incoming(true);
	wire.onmessage(new MessageEvent("message", { data: '{"stop":true}' }));
	wire.onclose();
	expect(finish).toHaveBeenCalledOnce();
	expect(retry).not.toHaveBeenCalled();
});

it("再接続で画面表示前に終了を通知されたら接続先の確認を案内する", () => {
	const { wire, finish } = incoming(true);
	wire.onmessage(new MessageEvent("message", { data: '{"stop":true}' }));
	expect(finish).toHaveBeenCalledWith(
		"画面が表示される前に接続が終了しました。接続先で画面共有の権限とロック状態を確認してください。",
	);
});

it("通常画面を待つ間は次の接続にも同じ登録先と方式の制限を渡す", async () => {
	vi.useFakeTimers();
	document.body.innerHTML =
		'<div id="home"></div><div id="end"></div><div id="status"></div><input id="nickname"><div id="enroll"></div><div id="verifyHost"></div>';
	const device = {
		id: "ABCD-EFGH-JKMN",
		key: "test",
		binding: "a".repeat(bindingLength),
	};
	const current = { role: "viewer", nonce: "original", active: true, device };
	const state: { current: typeof current | null } = { current };
	const finish = () => {
		state.current = null;
	};
	const postMessage = vi.fn();

	const connect = socket(state, {
		bridge: { postMessage },
		tray: vi.fn(),
		retry: vi.fn(),
		finish,
		listen: vi.fn(),
		waitOnline: vi.fn(),
	});
	const request = vi.fn().mockResolvedValue({
		known: true,
		retry: { seconds: 1, attempt: 1, limit: 3, desktopOnly: true },
	});
	const retry = recovery(state, { request, connect, finish });
	try {
		await retry(current);
		vi.advanceTimersByTime(retryDelayMs);
		const raw = postMessage.mock.calls[0][0];
		expect(JSON.parse(raw.slice("sandwich:signal:".length))).toMatchObject({
			Action: "connect",
			Expected: device,
			DesktopOnly: true,
		});
	} finally {
		delete replies.signalReply;
		document.body.replaceChildren();
	}
});

function resumeViewer(desktopOnly: boolean) {
	document.body.innerHTML =
		'<div id="home"></div><div id="end"></div><div id="status"></div><div id="enroll"></div><div id="verifyHost"></div>';
	const device = {
		id: "ABCD-EFGH-JKMN",
		key: "test",
		binding: "a".repeat(bindingLength),
	};
	const state = { current: null };
	const postMessage = vi.fn();
	const retry = vi.fn();
	const start = socket(state, {
		bridge: { postMessage },
		tray: vi.fn(),
		retry,
		finish: vi.fn(),
		listen: vi.fn(),
		waitOnline: vi.fn(),
	});
	start("viewer", device.id, { device, local: "original", desktopOnly });
	const { ID } = JSON.parse(
		postMessage.mock.calls[0][0].slice("sandwich:signal:".length),
	);

	return {
		retry,
		close(reason: string) {
			replies.signalReply?.({ ID, Kind: "close", Data: reason });
			delete replies.signalReply;
			document.body.replaceChildren();
		},
	};
}

it("通常画面への引き継ぎ中に画面が準備できていなければ残りの試行を問い合わせる", () => {
	const viewer = resumeViewer(true);
	viewer.close("screen_unavailable");
	expect(viewer.retry).toHaveBeenCalledWith(
		expect.anything(),
		"screen_unavailable",
	);
});

it("通常の再接続で画面を共有できない場合は再送しない", () => {
	const viewer = resumeViewer(false);
	viewer.close("screen_unavailable");
	expect(viewer.retry).not.toHaveBeenCalled();
});

it("通常画面への引き継ぎを相手が拒否したら再送しない", () => {
	const viewer = resumeViewer(true);
	viewer.close("rejected");
	expect(viewer.retry).not.toHaveBeenCalled();
});

it("引き継ぎの上限に達したら通信断と区別して画面の確認を案内する", async () => {
	document.body.innerHTML = '<div id="home"></div><div id="end"></div>';
	const current = {
		role: "viewer",
		resume: {
			device: { id: "ABCD-EFGH-JKMN" },
			local: "original",
			desktopOnly: true,
		},
	};
	const finish = vi.fn();
	const retry = recovery(
		{ current },
		{
			request: vi.fn().mockResolvedValue({ known: true }),
			connect: vi.fn(),
			finish,
		},
	);
	try {
		await retry(current, "screen_unavailable");
		expect(finish).toHaveBeenLastCalledWith(
			expect.stringContaining("画面ロック"),
		);
	} finally {
		document.body.replaceChildren();
	}
});
