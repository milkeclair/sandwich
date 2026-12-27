// @vitest-environment happy-dom

import { cleanup, render } from "@testing-library/react";
import { afterEach, vi } from "vitest";
import { App } from "../App";
import { bindDesktop } from "../session/desktop";
import { bindInput } from "../session/input";
import type { Viewer } from "./viewer";

const side = 100;

function canvas() {
	vi.useFakeTimers();
	const { container } = render(<App />);
	const video = container.querySelector("canvas");

	if (!video) {
		throw Error("操作画面がありません");
	}

	const drawImage = vi.fn();
	Object.defineProperty(video, "getContext", { value: () => ({ drawImage }) });
	video.getBoundingClientRect = () => new DOMRect(0, 0, side, side);
	Object.defineProperty(HTMLImageElement.prototype, "decode", {
		configurable: true,
		value: () => Promise.resolve(),
	});
	vi.spyOn(HTMLImageElement.prototype, "naturalWidth", "get").mockReturnValue(
		side,
	);
	vi.spyOn(HTMLImageElement.prototype, "naturalHeight", "get").mockReturnValue(
		side,
	);

	return { video, drawImage };
}

export function open(id: string, platform = "") {
	const { video, drawImage } = canvas();
	const events: unknown[] = [];
	const bridge = {
		postMessage(raw: string) {
			events.push(JSON.parse(raw.slice("sandwich:desktop:".length)));
		},
	};
	const current: Viewer = {
		role: "viewer",
		nonce: id,
		device: { id: "ABCD-EFGH-JKMN", key: "test" },
		matched: true,
	};
	const connection = { current };

	const finish = vi.fn(() => current.peer?.close());
	bindInput(connection, { video, finish, platform });
	const retry = vi.fn();
	const receive = bindDesktop(connection, {
		video,
		bridge,
		finish,
		retry,
		tray: vi.fn(),
	});
	async function show(generation: number, elapsed = 1) {
		vi.advanceTimersToNextFrame();
		receive({
			id,
			kind: "picture",
			picture: { generation, image: "/9j/2Q==" },
		});
		await Promise.resolve();
		vi.advanceTimersByTime(elapsed);
	}

	const key = (type: string, { repeat = false } = {}) => {
		video.dispatchEvent(
			new KeyboardEvent(type, { code: "KeyA", bubbles: true, repeat }),
		);
	};

	return {
		receive,
		show,
		events,
		inputs: { key, video },
		host: { retry, current, drawImage },
	};
}

afterEach(() => {
	cleanup();
	Reflect.deleteProperty(HTMLImageElement.prototype, "decode");
	vi.restoreAllMocks();
	vi.useRealTimers();
});
