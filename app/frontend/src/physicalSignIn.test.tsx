// @vitest-environment happy-dom

import { afterEach, expect, it, vi } from "vitest";
import { open } from "./tests/panel";

afterEach(() => vi.unstubAllGlobals());

const id = "00000000-0000-4000-8000-000000000001";
const width = 64;
const height = 48;
const midpoint = 50;
const normalized = 32768;

function constructorStub<T>(create: (options: T) => object) {
	return new Proxy(Object, { construct: (_target, args) => create(args[0]) });
}

function decoder() {
	const configure = vi.fn();
	const close = vi.fn();
	const chunk = constructorStub(({ timestamp }: EncodedVideoChunkInit) => ({
		timestamp,
	}));
	const video = constructorStub(
		({ output }: { output: (frame: object) => void }) => ({
			configure,
			close,
			decode({ timestamp }: Pick<EncodedVideoChunk, "timestamp">) {
				output({
					timestamp,
					displayWidth: width,
					displayHeight: height,
					close: vi.fn(),
				});
			},
		}),
	);
	vi.stubGlobal("EncodedVideoChunk", chunk);
	vi.stubGlobal("VideoDecoder", video);

	return { configure, close };
}

function physicalViewer() {
	const session = open(id);
	const videoDecoder = decoder();
	session.receive({ id, kind: "start", protocol: "physical-signin" });

	function show() {
		vi.advanceTimersToNextFrame();
		session.receive({
			id,
			kind: "picture",
			picture: { generation: 1, image: "gkmDQg==", codec: "VP9" },
		});
	}

	function key(value: string, modifiers: KeyboardEventInit = {}) {
		session.inputs.video.dispatchEvent(
			new KeyboardEvent("keydown", { key: value, bubbles: true, ...modifiers }),
		);
	}

	return { session, videoDecoder, show, key };
}

it("物理サインインの描画後だけ専用の入力を送る", () => {
	const { session, videoDecoder, show, key } = physicalViewer();
	key("Enter");
	const signIn = expect.objectContaining({ kind: "signin" });
	expect(session.events).not.toContainEqual(signIn);

	show();
	expect(videoDecoder.configure).toHaveBeenCalledWith({
		codec: "vp09.00.41.08",
		optimizeForLatency: true,
	});
	expect(session.host.drawImage).toHaveBeenCalledOnce();
	expect(session.inputs.video.width).toBe(width);
	expect(session.inputs.video.height).toBe(height);
	expect(session.events).toContainEqual(
		expect.objectContaining({ kind: "shown", generation: 1 }),
	);

	key("@");
	key("a", { ctrlKey: true });
	session.inputs.video.dispatchEvent(
		new MouseEvent("click", { clientX: midpoint, clientY: midpoint }),
	);
	const inputs = session.events.filter(
		(event) =>
			!!event &&
			typeof event === "object" &&
			"kind" in event &&
			event.kind === "signin",
	);
	expect(inputs).toEqual([
		expect.objectContaining({
			generation: 1,
			signIn: { kind: "text", text: "@" },
		}),
		expect.objectContaining({
			generation: 1,
			signIn: { kind: "click", point: { x: normalized, y: normalized } },
		}),
	]);
	expect(session.events).not.toContainEqual(
		expect.objectContaining({ kind: "key" }),
	);
});

it("通常共有への切り替え中は物理サインインの入力を停止する", () => {
	const { session, videoDecoder, show, key } = physicalViewer();
	show();

	session.receive({ id, kind: "end", reason: "switching" });
	expect(videoDecoder.close).toHaveBeenCalledOnce();
	expect(session.inputs.video.hidden).toBe(false);
	key("Enter");
	expect(session.events).not.toContainEqual(
		expect.objectContaining({ signIn: { kind: "key", code: "Enter" } }),
	);
	session.receive({ id, kind: "end", reason: "handoff" });
	expect(session.host.retry).toHaveBeenCalledOnce();
});
