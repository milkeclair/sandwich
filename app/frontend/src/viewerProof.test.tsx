// @vitest-environment happy-dom

import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { App } from "./App";
import { replies } from "./replies";
import { messages } from "./session/messages";
import { query } from "./session/query";
import { socket } from "./session/socket";
import { registered } from "./tests/registered";

const bindingLength = 64;
const device = {
	id: "ABCD-EFGH-JKMN",
	key: "key",
	binding: "a".repeat(bindingLength),
};

afterEach(() => {
	cleanup();
	delete replies.signalReply;
	delete replies.deviceReply;
	vi.useRealTimers();
	vi.unstubAllGlobals();
});

function capture() {
	const sent: string[] = [];
	const target: { id: string; local: string; expected?: typeof device } = {
		id: "",
		local: "",
	};
	const bridge = {
		postMessage(raw: string) {
			const command = JSON.parse(raw.slice("sandwich:signal:".length));

			if (command.Action === "connect") {
				target.id = command.ID;
				target.expected = command.Expected;
				target.local = command.Local;
			} else if (command.Action === "send") {
				sent.push(JSON.parse(command.Data).type);
			}
		},
	};

	return { bridge, sent, target };
}

function viewer(isResuming = false) {
	render(<App />);
	const connection = {};
	const request = vi.fn().mockResolvedValue({ signature: "signed" });
	const finish = vi.fn();
	const tray = vi.fn();
	const listen = messages(connection, {
		updates: query("#updates"),
		platform: "windows",
		request,
		tray,
		finish,
		approve: vi.fn(),
		prepare: vi.fn(),
		prepareLinux: vi.fn(),
		send: vi.fn(),
	});

	const { bridge, sent, target } = capture();
	const start = socket(connection, {
		bridge,
		tray,
		retry: vi.fn(),
		finish,
		listen,
		waitOnline: vi.fn(),
	});
	start("viewer", {
		id: device.id,
		resume: isResuming ? { device } : undefined,
	});
	function decision(shouldCompare: boolean) {
		const proof = {
			type: "hostKey",
			device,
			nonce: "remote",
			compare: shouldCompare,
			code: "123 456 789",
		};
		replies.signalReply?.({
			ID: target.id,
			Kind: "message",
			Data: JSON.stringify(proof),
		});
	}

	return {
		request,
		decision,
		expected: target.expected,
		sent,
		local: target.local,
	};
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
	expect(request).toHaveBeenCalledWith("matched", {
		device,
		exchange: { local },
	});
	expect(sent).toEqual(["checked"]);
});

const second = 1000;
const minute = 60000;
const secondDelay = 2000;
const thirdDelay = 4000;
const finalAttempt = 5;

const attemptsTotal = 6;
async function reconnect() {
	const { attempts, choose, event, origins } = registered(device);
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
	await vi.advanceTimersByTimeAsync(second);
	event("close", "busy");
	await vi.advanceTimersByTimeAsync(0);
	expect(origins[0]).toBeTruthy();
	expect(origins).toEqual([origins[0], origins[0], origins[0]]);
});

it("再試行中に相手が拒否したらその後の要求を送らない", async () => {
	const { attempts, event } = await reconnect();
	event("close", "unavailable");
	await vi.advanceTimersByTimeAsync(second);
	const beforeRejection = 3;
	event("close", "rejected");
	await vi.advanceTimersByTimeAsync(minute);
	expect(attempts).toHaveLength(beforeRejection);
});

it("受信PCの再起動が3回の再試行より長くても一覧から同じ端末を選び直せる", async () => {
	const { attempts, choose, event } = await reconnect();
	event("close", "unavailable");
	await vi.advanceTimersByTimeAsync(second);
	event("close", "unavailable");
	await vi.advanceTimersByTimeAsync(secondDelay);
	event("close", "unavailable");
	await vi.advanceTimersByTimeAsync(thirdDelay);
	event("close", "unavailable");
	await vi.advanceTimersByTimeAsync(minute);
	const start = attempts[1].at;
	expect(attempts.slice(2).map(({ at }) => at - start)).toEqual([
		second,
		second + secondDelay,
		second + secondDelay + thirdDelay,
	]);
	await choose();
	expect(attempts[finalAttempt]?.path).toBe(`/v2/viewer/${device.id}`);
	expect(new Set(attempts.map(({ local }) => local)).size).toBe(attemptsTotal);
});
