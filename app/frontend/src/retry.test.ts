// @vitest-environment happy-dom

import { afterEach, expect, it, vi } from "vitest";
import { replies } from "./replies";

import { recovery } from "./session/retry";
import { socket } from "./session/socket";

const bindingLength = 64;
const retryDelayMs = 1000;

afterEach(() => {
	vi.useRealTimers();
});

it("通常画面への引き継ぎでは同じ登録先を指定し接続方式はGoに任せる", async () => {
	vi.useFakeTimers();
	document.body.innerHTML =
		'<div id="home"></div><div id="end"></div><div id="status"></div><input id="nickname"><div id="enroll"></div><div id="verifyHost"></div>';
	const device = {
		id: "ABCD-EFGH-JKMN",
		key: "test",
		binding: "a".repeat(bindingLength),
	};
	const current = { role: "viewer", nonce: "original", active: true, device };
	const connection: { current: typeof current | null } = { current };
	const finish = () => {
		connection.current = null;
	};
	const postMessage = vi.fn();

	const connect = socket(connection, {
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
	const retry = recovery(connection, {
		request,
		connect: (role, target) => {
			if (target?.id) {
				connect(role, { ...target, id: target.id });
			}
		},
		finish,
	});
	try {
		await retry(current);
		vi.advanceTimersByTime(retryDelayMs);
		const raw = postMessage.mock.calls[0][0];
		const command = JSON.parse(raw.slice("sandwich:signal:".length));
		expect(command).toMatchObject({
			Action: "connect",
			Expected: device,
		});
		expect(command).not.toHaveProperty("DesktopOnly");
	} finally {
		delete replies.signalReply;
		document.body.replaceChildren();
	}
});

function resumeViewer() {
	document.body.innerHTML =
		'<div id="home"></div><div id="end"></div><div id="status"></div><div id="enroll"></div><div id="verifyHost"></div>';
	const device = {
		id: "ABCD-EFGH-JKMN",
		key: "test",
		binding: "a".repeat(bindingLength),
	};
	const connection = { current: null };
	const postMessage = vi.fn();
	const retry = vi.fn();
	const start = socket(connection, {
		bridge: { postMessage },
		tray: vi.fn(),
		retry,
		finish: vi.fn(),
		listen: vi.fn(),
		waitOnline: vi.fn(),
	});
	start("viewer", {
		id: device.id,
		resume: {
			device,
			local: "original",
		},
	});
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
	const viewer = resumeViewer();
	viewer.close("screen_unavailable");
	expect(viewer.retry).toHaveBeenCalledWith(
		expect.anything(),
		"screen_unavailable",
	);
});

it("通常の再接続でGoから再試行の指示がなければ再送しない", async () => {
	document.body.innerHTML = '<div id="home"></div><div id="end"></div>';
	const current = {
		role: "viewer",
		resume: {
			device: { id: "ABCD-EFGH-JKMN", key: "test" },
			local: "original",
		},
	};
	const connect = vi.fn();
	const retry = recovery(
		{ current },
		{
			request: vi.fn().mockResolvedValue({ known: true }),
			connect,
			finish: vi.fn(),
		},
	);
	vi.useFakeTimers();
	try {
		await retry(current, "screen_unavailable");
		await vi.runAllTimersAsync();
		expect(connect).not.toHaveBeenCalled();
	} finally {
		document.body.replaceChildren();
	}
});

it("通常画面への引き継ぎを相手が拒否したら再送しない", () => {
	const viewer = resumeViewer();
	viewer.close("rejected");
	expect(viewer.retry).not.toHaveBeenCalled();
});

it("引き継ぎの上限に達したら通信断と区別して画面の確認を案内する", async () => {
	document.body.innerHTML = '<div id="home"></div><div id="end"></div>';
	const current = {
		role: "viewer",
		resume: {
			device: { id: "ABCD-EFGH-JKMN", key: "test" },
			local: "original",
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
