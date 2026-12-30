import { cleanup, fireEvent } from "@testing-library/react";
import { afterEach, vi } from "vitest";
import { bindControls } from "../session/controls";
import { bindInput } from "../session/input";
import { query } from "../session/query";
import { viewer } from "./display";

const width = 320;
const height = 240;
const middle = 120;

export function setup(
	macCursor?: { postMessage(message: string): void },
	platform = macCursor ? "darwin" : "",
) {
	vi.useFakeTimers();
	const { connection, video, draw, events } = viewer();
	const transmit = bindInput(connection, {
		video,
		finish: vi.fn(),
		platform,
	});
	const monitor = query("#monitor");
	bindControls(connection, {
		macCursor,
		video,
		monitor,
		fps: query("#fps"),
		zoom: query("#zoom"),
		transmit,
		request: vi.fn().mockResolvedValue({}),
		finish: vi.fn(),
	});
	video.getBoundingClientRect = () => new DOMRect(0, 0, width, height);

	if (video.parentElement) {
		video.parentElement.scrollTo = vi.fn();
	}

	const current = connection.current;
	Object.assign(current, {
		count: 2,
		edges: [
			{ screen: 0, side: "right", span: height, offset: 0, length: height },
		],
	});
	draw();
	vi.advanceTimersByTime(1);
	events.length = 0;
	function move(clientX: number, buttons = 0) {
		fireEvent.pointerMove(video, {
			pointerType: "mouse",
			clientX,
			clientY: middle,
			buttons,
		});
	}

	return { current, move, video, events, draw };
}

afterEach(() => {
	cleanup();
	vi.useRealTimers();
	vi.unstubAllGlobals();
	vi.restoreAllMocks();
});
