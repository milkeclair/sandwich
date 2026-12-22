import { fireEvent, render, screen } from "@testing-library/react";
import { vi } from "vitest";
import { App } from "../App";
import { replies } from "../replies";
import { startApp } from "../session.js";

type Peer = { id: string; key: string; binding: string };
function transport(device: Peer) {
	const attempts: { at: number; id: string; path: string; local: string }[] =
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

			replies.deviceReply?.({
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
				attempts.push({
					id: command.ID,
					path: command.Path,
					local: command.Local,
					at: Date.now(),
				});
			}
		}
	}

	return { postMessage, attempts, origins };
}

export function registered(device: Peer) {
	vi.useFakeTimers();
	const { postMessage, attempts, origins } = transport(device);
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

	function event(kind: string, payload: string) {
		const current = attempts.at(-1);

		if (!current) {
			throw Error("発信されていません");
		}

		replies.signalReply?.({ ID: current.id, Kind: kind, Data: payload });
	}

	return { attempts, choose, event, origins };
}
