import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, vi } from "vitest";
import { App } from "../App";
import { replies } from "../replies";
import { startApp } from "../session.js";

export const device = {
	id: "ABCD-EFGH-JKMN",
	key: "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA",
};
const self = {
	id: "PQRT-ABCD-EFGH",
	key: "BAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA",
};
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
export async function listening({
	platform = "windows",
	token = "",
	automatic = false,
} = {}) {
	let session = "";
	let local = "";
	const modes: string[] = [];
	const sent: string[] = [];
	const permissions: string[] = [];

	const pending: number[] = [];
	const connections: string[] = [];
	const paths: string[] = [];
	const expected: unknown[] = [];
	let Id = "";
	function reply(seq: number, retry: boolean) {
		replies.deviceReply?.({
			retry: retry ? { attempt: 1, seconds: 1, limit: 3 } : undefined,
			seq,
			failed: false,
			self,
			devices: [],
			known: automatic,
			automatic,
			signature: "",
		});
	}

	function postMessage(raw: string) {
		if (token) {
			raw = raw.replace(`sandwich:${token}:`, "sandwich:");
		}

		if (raw.startsWith("sandwich:{")) {
			const { kind, id } = JSON.parse(raw.slice("sandwich:".length));

			if (kind === "allow") {
				permissions.push(id);
				session = id;
			}
		}

		if (raw.startsWith("sandwich:tray:")) {
			modes.push(raw.slice("sandwich:tray:".length));
		}

		if (raw.startsWith("sandwich:devices:")) {
			const { action, seq } = JSON.parse(raw.slice("sandwich:devices:".length));

			if (action === "sign") {
				pending.push(seq);
			} else {
				reply(seq, action === "retry");
			}
		}

		if (raw.startsWith("sandwich:signal:")) {
			const command = JSON.parse(raw.slice("sandwich:signal:".length));

			if (command.Action === "connect") {
				Id = command.ID;
				connections.push(Id);
				paths.push(command.Path);
				expected.push(command.Expected);
			}

			if (command.Action === "send") {
				const message = JSON.parse(command.Data);
				sent.push(message.signature);
			}

			if (command.Action === "online") {
				sent.push("online");
			}

			if (command.Action === "close") {
				sent.push("close");
			}
		}
	}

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
	function event(Kind: string, Data = "") {
		replies.signalReply?.({ ID: Id, Kind, Data });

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
				session = local;
				event("starting", local);
			}
		}
	}

	function ready() {
		event("open");
		local = crypto.randomUUID();
		event("message", JSON.stringify({ type: "ready", nonce: local }));
	}
	ready();
	function native(kind: string) {
		if (platform === "android") {
			window.sandwichReply?.({ id: session, kind });
		} else {
			event("host", JSON.stringify({ id: session, kind }));
		}
	}

	return {
		permissions,
		expected,
		connections,
		paths,
		sent,
		pending,
		event,
		ready,
		modes,
		native,
	};
}

declare global {
	interface Window {
		sandwichReply?: (reply: { id: string; kind: string }) => void;
		stopSession?: () => void;
		listeningStopped?: () => void;
	}
}

export async function dial() {
	const code = document.querySelector("#code");
	const join = document.querySelector("#join");

	if (!(code instanceof HTMLInputElement) || !join) {
		throw Error("発信欄がありません");
	}

	fireEvent.change(code, { target: { value: device.id } });
	fireEvent.click(join);
	await screen.findByText("接続中…");
}
