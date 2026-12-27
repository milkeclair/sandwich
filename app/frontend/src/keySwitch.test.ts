// @vitest-environment happy-dom
import { afterEach, expect, it, vi } from "vitest";
import { bindInput } from "./session/input";

function viewer() {
	const video = document.createElement("canvas");
	video.tabIndex = 0;
	document.body.append(video);
	video.focus();
	const events: unknown[] = [];
	const send = (raw: string) => events.push(JSON.parse(raw));
	const channel = { readyState: "open", bufferedAmount: 0, send };
	const current = { enabled: true, role: "viewer", generation: 1, channel };
	const transmit = bindInput({ current }, { video, finish: vi.fn() });
	function key(type: string, { repeat = false } = {}) {
		video.dispatchEvent(
			new KeyboardEvent(type, { code: "KeyA", bubbles: true, repeat }),
		);
	}

	return { events, current, transmit, key };
}

afterEach(() => document.body.replaceChildren());

it("画面を切り替える前の長押しと解放を新しい画面に送らない", () => {
	const { events, current, transmit, key } = viewer();
	key("keydown");
	transmit("reset");
	current.generation++;
	events.length = 0;
	key("keydown", { repeat: true });
	key("keyup");
	expect(events).toEqual([]);
});

it("初回描画を待っているときに始まった長押しを送らない", () => {
	const { events, current, key } = viewer();
	current.enabled = false;
	key("keydown");
	current.enabled = true;
	key("keydown", { repeat: true });
	expect(events).toEqual([]);
});

it("切り替え後に押し直したキーは長押しも解放も送る", () => {
	const { events, current, transmit, key } = viewer();
	key("keydown");
	transmit("reset");
	current.generation++;
	key("keyup");
	events.length = 0;
	key("keydown");
	key("keydown", { repeat: true });
	key("keyup");
	expect(events).toEqual([
		{ kind: "key", generation: 2, code: "KeyA", down: true },
		{ kind: "key", generation: 2, code: "KeyA", down: true },
		{ kind: "key", generation: 2, code: "KeyA", down: false },
	]);
});
