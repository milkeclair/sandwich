// @vitest-environment jsdom

import {
	cleanup,
	fireEvent,
	render,
	screen,
	waitFor,
} from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { App } from "./App";
import { replies } from "./replies";
import { bindHost } from "./session/host.js";
import { startApp } from "./session.js";
import { device } from "./tests/device";
import { introduce } from "./tests/introduce";
import { self } from "./tests/self";

async function incoming({
	known,
	hold,
}: {
	known: boolean;
	hold?: (seq: number) => void;
}) {
	const operations: string[] = [];
	function respond(raw: string) {
		const {
			action,
			seq,
			device: target,
		} = JSON.parse(raw.slice("sandwich:devices:".length));

		if (action === "revoke") {
			operations.push("revoke " + target.id + " " + target.key);
		}

		if (action === "revoke" && hold) {
			return hold(seq);
		}

		replies.deviceReply?.({
			seq,
			failed: false,
			self,
			devices: [],
			automatic: false,
			known,
			signature: "",
		});
	}

	function postMessage(raw: string) {
		if (raw.startsWith("sandwich:devices:")) {
			respond(raw);
		} else if (raw.startsWith("sandwich:signal:")) {
			const { ID, Action, Data } = JSON.parse(
				raw.slice("sandwich:signal:".length),
			);

			if (Action === "connect") {
				queueMicrotask(() => introduce(ID, known));
			}

			if (Action === "close") {
				operations.push("close");
			}

			if (Action === "send") {
				operations.push(JSON.parse(Data).type);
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
	window.startListening?.();
	await screen.findByText("60秒以内に応答してください。");

	return operations;
}

afterEach(() => {
	cleanup();
	vi.useRealTimers();
	delete window.sandwichReply;
	delete window.stopSession;
	delete replies.signalReply;
	delete replies.deviceReply;
	vi.restoreAllMocks();
	vi.unstubAllGlobals();
});
describe("接続要求の保留中", () => {
	it("登録済み端末の要求を閉じてからその鍵の登録を解除する", async () => {
		const operations = await incoming({ known: true });
		fireEvent.click(
			screen.getByRole("button", { name: "要求を終了して登録解除" }),
		);
		await screen.findByText("登録を解除しました。");
		expect(operations).toEqual([
			"close",
			"revoke " + device.id + " " + device.key,
		]);
	});
	it("解除の結果が届くまで新たな受信を開始しない", async () => {
		const pending = { seq: 0 };
		await incoming({
			known: true,
			hold: (id) => {
				pending.seq = id;
			},
		});
		fireEvent.click(
			screen.getByRole("button", { name: "要求を終了して登録解除" }),
		);
		const receive = screen.getByRole("button", { name: "受信を開始" });
		window.startListening?.();
		const hidden = receive.closest<HTMLElement>("#home")?.hidden;
		await waitFor(() => expect(pending.seq).toBeGreaterThan(0));
		replies.deviceReply?.({
			seq: pending.seq,
			failed: true,
			self,
			devices: [],
			known: true,
			automatic: false,
			signature: "",
		});
		expect(hidden).toBe(false);
		await screen.findByText("登録を解除できません。");
		window.startListening?.();
		await screen.findByText("60秒以内に応答してください。");
	});
	it("未登録の相手には登録解除を表示しない", async () => {
		await incoming({ known: false });
		expect(screen.queryByRole("button", { name: /登録解除/ })).toBeNull();
	});
	it("通常の拒否は端末登録を維持する", async () => {
		const operations = await incoming({ known: true });
		fireEvent.click(screen.getByRole("button", { name: "拒否" }));
		expect(operations).toEqual(["reject"]);
	});
});

it("初回は相手と見比べる9桁を3桁ずつ表示する", async () => {
	await incoming({ known: false });
	expect(screen.getByText("123 456 789").closest("article")?.hidden).toBe(
		false,
	);
});
it("登録済み同士の手動承認で照合を繰り返さない", async () => {
	await incoming({ known: true });
	expect(screen.getByRole("button", { name: "接続を許可" })).toBeTruthy();
});

it("Androidの画面共有許可には承認を受けた接続と同じIDを使う", () => {
	vi.stubGlobal("sandwichAndroid", {});
	render(<App />);
	const nonce = crypto.randomUUID();
	const session = { role: "host", device, nonce, consent: true, matched: true };
	const bridge = { postMessage: vi.fn() };
	const request = vi.fn().mockResolvedValue({});
	const { approve } = bindHost(
		{ current: session },
		{ bridge, request, tray: vi.fn(), finish: vi.fn(), retry: vi.fn() },
	);
	approve(session);
	expect(request).not.toHaveBeenCalled();
	expect(bridge.postMessage).toHaveBeenCalledWith(
		"sandwich:" + JSON.stringify({ kind: "allow", id: nonce }),
	);
});
