import { render } from "@testing-library/react";
import { vi } from "vitest";
import { App } from "../App";
import { replies } from "../replies";
import { startApp } from "../session.js";
import { device } from "./device";
import { self } from "./self";

function receiver(platform: string) {
	const events: string[] = [];
	const socket = { id: "" };
	function postMessage(raw: string) {
		const message = raw.replace(
			platform === "android" ? "sandwich:" : "sandwich:test:",
			"",
		);

		if (message.startsWith("devices:")) {
			const { seq } = JSON.parse(message.slice("devices:".length));
			replies.deviceReply?.({
				seq,
				failed: false,
				self,
				devices: [],
				known: false,
				automatic: false,
				signature: "",
			});
		} else if (message.startsWith("signal:")) {
			const { ID, Action } = JSON.parse(message.slice("signal:".length));
			events.push(Action);

			if (Action === "connect") {
				socket.id = ID;
				queueMicrotask(() =>
					replies.signalReply?.({
						ID,
						Kind: "message",
						Data: JSON.stringify({ type: "ready", nonce: crypto.randomUUID() }),
					}),
				);
			}
		} else {
			events.push(message);
		}
	}

	return { events, socket, postMessage };
}

export function setup(platform = "windows") {
	const { events, socket, postMessage } = receiver(platform);

	if (platform === "android") {
		vi.stubGlobal("sandwichAndroid", { postMessage });
	} else {
		vi.stubGlobal("chrome", { webview: { postMessage } });
	}

	vi.stubGlobal(
		"setInterval",
		vi.fn(() => 1),
	);
	const { container } = render(<App />);
	const viewport = container.querySelector("canvas")?.parentElement;

	if (!viewport) {
		throw Error("操作画面がありません");
	}

	viewport.scrollTo = vi.fn();
	startApp(platform === "android" ? "" : "test", platform);

	return {
		events,
		request() {
			replies.signalReply?.({
				ID: socket.id,
				Kind: "message",
				Data: JSON.stringify({
					type: "request",
					device,
					nonce: crypto.randomUUID(),
				}),
			});
		},
	};
}
