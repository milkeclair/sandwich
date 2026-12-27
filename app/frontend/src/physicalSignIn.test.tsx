// @vitest-environment jsdom

import { afterEach, expect, it, vi } from "vitest";
import { open } from "./tests/panel";

afterEach(() => vi.unstubAllGlobals());

it("物理サインインの描画後だけ専用の入力を送る", () => {
	const id = "00000000-0000-4000-8000-000000000001";
	const session = open(id);
	const configure = vi.fn();
	const closeDecoder = vi.fn();
	vi.stubGlobal("EncodedVideoChunk", function (init: EncodedVideoChunkInit) {
		return init;
	});
	vi.stubGlobal("VideoDecoder", function ({ output }: VideoDecoderInit) {
		return {
			configure,
			close: closeDecoder,
			decode(chunk: EncodedVideoChunk) {
				output({
					timestamp: chunk.timestamp,
					displayWidth: 64,
					displayHeight: 48,
					close: vi.fn(),
				} as unknown as VideoFrame);
			},
		};
	});
	const key = (value: string, modifiers: KeyboardEventInit = {}) => {
		session.inputs.video.dispatchEvent(
			new KeyboardEvent("keydown", { key: value, bubbles: true, ...modifiers }),
		);
	};

	session.receive({ id, kind: "start", protocol: "physical-signin" });
	key("Enter");
	expect(session.events).not.toContainEqual(
		expect.objectContaining({ kind: "signin" }),
	);
	vi.advanceTimersToNextFrame();
	session.receive({
		id,
		kind: "picture",
		picture: { generation: 1, image: "gkmDQg==", codec: "VP9" },
	});
	expect(configure).toHaveBeenCalledWith({
		codec: "vp09.00.41.08",
		optimizeForLatency: true,
	});
	expect(session.host.drawImage).toHaveBeenCalledOnce();
	expect(session.inputs.video.width).toBe(64);
	expect(session.inputs.video.height).toBe(48);
	expect(session.events).toContainEqual(
		expect.objectContaining({ kind: "shown", generation: 1 }),
	);

	key("@");
	key("a", { ctrlKey: true });
	session.inputs.video.dispatchEvent(
		new MouseEvent("click", { clientX: 50, clientY: 50 }),
	);
	expect(
		session.events.filter(
			(event) => (event as { kind?: string }).kind === "signin",
		),
	).toEqual([
		expect.objectContaining({
			generation: 1,
			signIn: { kind: "text", text: "@" },
		}),
		expect.objectContaining({
			generation: 1,
			signIn: { kind: "click", point: { x: 32768, y: 32768 } },
		}),
	]);
	expect(session.events).not.toContainEqual(
		expect.objectContaining({ kind: "key" }),
	);
	session.receive({ id, kind: "end", reason: "switching" });
	expect(closeDecoder).toHaveBeenCalledOnce();
	expect(session.inputs.video.hidden).toBe(false);
	key("Enter");
	expect(session.events).not.toContainEqual(
		expect.objectContaining({ signIn: { kind: "key", code: "Enter" } }),
	);
	session.receive({ id, kind: "end", reason: "handoff" });
	expect(session.host.retry).toHaveBeenCalledOnce();
});
