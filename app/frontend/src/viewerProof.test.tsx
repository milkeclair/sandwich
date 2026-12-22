// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { App } from "./App";
import { messages } from "./session/messages";
import { socket } from "./session/socket";
import { startApp } from "./session.js";

const device = { id: "ABCD-EFGH-JKMN", key: "key", binding: "a".repeat(64) };

afterEach(() => {
	cleanup();
	delete window.signalReply;
	delete window.deviceReply;
	vi.useRealTimers();
	vi.unstubAllGlobals();
});

function viewer(resume = false) {
	render(<App />);
	const state = {};
	const request = vi.fn().mockResolvedValue({ signature: "signed" });
	const finish = vi.fn();
	const tray = vi.fn();
	const listen = messages(state, {
		updates: document.querySelector("#updates"),
		platform: "windows",
		request,
		tray,
		finish,
		approve: vi.fn(),
		prepare: vi.fn(),
		prepareLinux: vi.fn(),
		send: vi.fn(),
	});

	const sent: string[] = [];
	let id = "";
	let expected: typeof device | undefined;
	let local = "";
	const bridge = {
		postMessage(raw: string) {
			const data = JSON.parse(raw.slice("sandwich:signal:".length));

			if (data.Action === "connect") {
				id = data.ID;
				expected = data.Expected;
				local = data.Local;
			} else if (data.Action === "send") {
				sent.push(JSON.parse(data.Data).type);
			}
		},
	};

	const start = socket(state, {
		bridge,
		tray,
		retry: vi.fn(),
		finish,
		listen,
		waitOnline: vi.fn(),
	});
	start("viewer", device.id, resume ? { device } : undefined);
	function decision(compare: boolean) {
		const data = {
			type: "hostKey",
			device,
			nonce: "remote",
			compare,
			code: "123 456 789",
		};
		window.signalReply?.({
			ID: id,
			Kind: "message",
			Data: JSON.stringify(data),
		});
	}

	return { request, decision, expected, sent, local };
}

it("初回はGoの照合結果を表示し、本人が確認するまで応答しない", () => {
	const { decision, sent } = viewer();
	decision(true);
	expect(screen.getByText("123 456 789")).toBeTruthy();
	expect(sent).toEqual([]);
});

it("再接続では登録世代を含めてGoに照合を依頼する", () => {
	expect(viewer(true).expected).toEqual(device);
});

it("登録済み同士なら同じ発信の確認だけを送り、鍵は再送しない", async () => {
	const { decision, request, sent, local } = viewer(true);
	decision(false);
	await Promise.resolve();
	expect(request).toHaveBeenCalledWith(
		"matched",
		device,
		undefined,
		undefined,
		{ local },
	);
	expect(sent).toEqual(["checked"]);
});

function registered() {
	vi.useFakeTimers();
	const attempts: { at: number; ID: string; Path: string; Local: string }[] =
		[];
	const origins: string[] = [];
	const self = { id: "PQRT-ABCD-EFGH", key: "local" };
	const retries = [
		{ attempt: 1, seconds: 1, limit: 3 },
		{ attempt: 2, seconds: 2, limit: 3 },
		{ attempt: 3, seconds: 4, limit: 3 },
	];
	function postMessage(raw: string) {
		if (raw.startsWith("sandwich:devices:")) {
			const { action, seq, exchange } = JSON.parse(
				raw.slice("sandwich:devices:".length),
			);

			if (action === "retry" || (action === "begin" && exchange?.local)) {
				origins.push(exchange?.local);
			}

			window.deviceReply?.({
				seq,
				self,
				retry: action === "retry" ? retries.shift() : undefined,
				devices: [{ ...device, automatic: false }],
				known: true,
				automatic: false,
				failed: false,
				signature: "signed",
			});
		} else if (raw.startsWith("sandwich:signal:")) {
			const command = JSON.parse(raw.slice("sandwich:signal:".length));

			if (command.Action === "connect") {
				attempts.push({ ...command, at: Date.now() });
			}
		}
	}
	vi.stubGlobal("chrome", { webview: { postMessage } });
	const { container } = render(<App />);
	const viewport = container.querySelector("canvas")?.parentElement;

	if (!viewport) {
		throw Error("操作画面がありません");
	}

	viewport.scrollTo = vi.fn();
	startApp("", "windows");
	async function choose() {
		fireEvent.click(screen.getByRole("button", { name: "登録済み端末" }));
		await vi.advanceTimersByTimeAsync(0);
		fireEvent.click(screen.getByRole("button", { name: device.id }));
		await vi.advanceTimersByTimeAsync(0);
	}

	function event(Kind: string, Data: string) {
		const current = attempts.at(-1);

		if (!current) {
			throw Error("発信されていません");
		}

		window.signalReply?.({ ID: current.ID, Kind, Data });
	}

	return { attempts, choose, event, origins };
}

async function reconnect() {
	const { attempts, choose, event, origins } = registered();
	await choose();
	event(
		"message",
		JSON.stringify({
			type: "hostKey",
			device,
			nonce: "remote",
			compare: false,
		}),
	);
	await vi.advanceTimersByTimeAsync(0);
	fireEvent.click(screen.getByRole("button", { name: "切断" }));
	await choose();

	return { attempts, choose, event, origins };
}

it("手動で選び直した発信から始まる再試行を同じ接続としてGoに照会する", async () => {
	const { origins, event } = await reconnect();
	event("close", "unavailable");
	await vi.advanceTimersByTimeAsync(1000);
	event("close", "busy");
	await vi.advanceTimersByTimeAsync(0);
	expect(origins[0]).toBeTruthy();
	expect(origins).toEqual([origins[0], origins[0], origins[0]]);
});

it("再試行中に相手が拒否したらその後の要求を送らない", async () => {
	const { attempts, event } = await reconnect();
	event("close", "unavailable");
	await vi.advanceTimersByTimeAsync(1000);
	event("close", "rejected");
	await vi.advanceTimersByTimeAsync(60000);
	expect(attempts).toHaveLength(3);
});

it("受信PCの再起動が3回の再試行より長くても一覧から同じ端末を選び直せる", async () => {
	const { attempts, choose, event } = await reconnect();
	event("close", "unavailable");
	await vi.advanceTimersByTimeAsync(1000);
	event("close", "unavailable");
	await vi.advanceTimersByTimeAsync(2000);
	event("close", "unavailable");
	await vi.advanceTimersByTimeAsync(4000);
	event("close", "unavailable");
	await vi.advanceTimersByTimeAsync(60000);
	const start = attempts[1].at;
	expect(attempts.slice(2).map(({ at }) => at - start)).toEqual([
		1000, 3000, 7000,
	]);
	await choose();
	expect(attempts[5]?.Path).toBe(`/v2/viewer/${device.id}`);
	expect(new Set(attempts.map(({ Local }) => Local)).size).toBe(6);
});
