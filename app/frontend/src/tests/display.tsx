import { render } from "@testing-library/react";
import { vi } from "vitest";
import { App } from "../App";
import { display } from "../session/display.js";

const width = 320;
const height = 240;

function playback(video: HTMLCanvasElement, events: string[]) {
	const frame: { callback?: VideoFrameRequestCallback } = {};
	vi.stubGlobal("MediaStream", function MediaStream() {});
	vi.spyOn(HTMLMediaElement.prototype, "play").mockResolvedValue();
	vi.spyOn(HTMLVideoElement.prototype, "videoWidth", "get").mockReturnValue(
		width,
	);
	vi.spyOn(HTMLVideoElement.prototype, "videoHeight", "get").mockReturnValue(
		height,
	);
	Object.defineProperty(video, "getContext", {
		value: () => ({ drawImage: () => events.push("draw") }),
	});
	const create = document.createElement.bind(document);
	vi.spyOn(document, "createElement").mockImplementation((tag) => {
		const element = create(tag);

		if (element instanceof HTMLVideoElement) {
			element.requestVideoFrameCallback = (callback) => {
				frame.callback = callback;

				return 1;
			};
		}

		return element;
	});

	return () => {
		if (!frame.callback) {
			throw Error("描画処理が未登録です");
		}

		frame.callback(0, {
			presentedFrames: 1,
			width,
			height,
			mediaTime: 0,
			presentationTime: 0,
			expectedDisplayTime: 0,
		});
	};
}

export function viewer() {
	const { container } = render(<App />);
	const video = container.querySelector("canvas");

	if (!video) {
		throw Error("表示先がありません");
	}

	const events: string[] = [];
	const session = {
		role: "viewer",
		generation: 2,
		screen: 1,
		header: { generation: 2, screen: 1, count: 2 },
		channel: { readyState: "open", send: (raw: string) => events.push(raw) },
		registered: true,
		device: { id: "ABCD-EFGH-JKMN" },
		players: new Map(),
		readers: new Map(),
	};
	const restore = vi.fn();
	const request = vi.fn();
	const finish = vi.fn();

	const connection = { current: session };
	const screen = display(connection, {
		video,
		monitor: container.querySelector("#monitor"),
		fps: container.querySelector("#fps"),
		tray: vi.fn(),
		request,
		finish,
		updateStats: vi.fn(),
		restore,
	});
	const draw = playback(video, events);
	screen.watch(session, {
		track: { kind: "video" },
		streams: [{ id: "desktop-1" }],
	});

	return {
		video,
		events,
		actions: { request, restore, finish },
		connection,
		draw,
	};
}
