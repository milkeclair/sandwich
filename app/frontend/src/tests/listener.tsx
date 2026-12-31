import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, vi } from "vitest";
import { App } from "../App";
import { replies } from "../replies";
import { startApp } from "../session";
import { bridge, type Current } from "./receiver";

afterEach(() => {
	cleanup();
	vi.useRealTimers();
	delete window.sandwichReply;
	delete window.stopSession;
	delete window.listeningStopped;
	delete replies.signalReply;
	delete replies.deviceReply;
	vi.restoreAllMocks();
	vi.unstubAllGlobals();
});

function events(
	current: Current,
	{ platform, automatic }: { platform: string; automatic: boolean },
) {
	function event(Kind: string, Data = "") {
		replies.signalReply?.({ ID: current.id, Kind, Data });

		if (Kind === "message" && JSON.parse(Data).type === "request") {
			event(
				"message",
				JSON.stringify({
					type: "viewerKey",
					known: automatic,
					automatic,
					compare: !automatic,
					code: "123 456 789",
				}),
			);

			if (automatic && platform === "android") {
				event("message", JSON.stringify({ type: "checked", ready: true }));
			} else if (automatic) {
				current.session = current.local;
				event("starting", current.local);
			}
		}
	}

	function ready() {
		event("open");
		current.local = crypto.randomUUID();
		event("message", JSON.stringify({ type: "ready", nonce: current.local }));
	}
	ready();
	function native(kind: string, value?: string) {
		if (platform === "android") {
			window.sandwichReply?.({ id: current.session, kind, value });
		} else {
			event("host", JSON.stringify({ id: current.session, kind, value }));
		}
	}

	return { event, ready, native };
}

export async function listening({
	platform = "windows",
	token = "",
	automatic = false,
} = {}) {
	const current = { session: "", local: "", id: "" };
	const { log, postMessage } = bridge(current, { token, automatic });

	if (platform === "android") {
		vi.stubGlobal("sandwichAndroid", { postMessage });
	} else {
		vi.stubGlobal("chrome", { webview: { postMessage } });
	}

	const { container } = render(<App />);
	const viewport = container.querySelector("canvas")?.parentElement;

	if (!viewport) {
		throw Error("操作画面がありません");
	}

	viewport.scrollTo = vi.fn();
	startApp(token, platform);
	window.startListening?.();
	await screen.findByText("接続中…");

	return { log, ...events(current, { platform, automatic }) };
}
declare global {
	interface Window {
		sandwichReply?: (reply: {
			id: string;
			kind: string;
			value?: string;
		}) => void;
		stopSession?: () => void;
		listeningStopped?: () => void;
	}
}
