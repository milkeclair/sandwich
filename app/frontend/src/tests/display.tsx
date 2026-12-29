import { render } from "@testing-library/react";
import { vi } from "vitest";
import { App } from "../App";
import { display } from "../session/display";
import { query } from "../session/query";
import { track } from "./track";

const width = 320;
const height = 240;

function playback(video: HTMLCanvasElement, events: string[]) {
	const frame: { callback?: VideoFrameRequestCallback; ready: boolean } = {
		ready: false,
	};

	vi.spyOn(HTMLMediaElement.prototype, "play").mockResolvedValue();
	Object.defineProperty(video, "getContext", {
		configurable: true,
		value: () => ({ drawImage: () => events.push("draw") }),
	});
	const create = document.createElement.bind(document);
	vi.spyOn(document, "createElement").mockImplementation((tag) => {
		const element = create(tag);

		if (element instanceof HTMLCanvasElement) {
			Object.defineProperty(element, "getContext", {
				configurable: true,
				value: () => ({ drawImage: vi.fn() }),
			});
		}

		if (element instanceof HTMLVideoElement) {
			Object.defineProperties(element, {
				readyState: { configurable: true, get: () => (frame.ready ? 2 : 0) },
				videoWidth: { value: width },
				videoHeight: { value: height },
			});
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

		frame.ready = true;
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
		channel: {
			bufferedAmount: 0,
			readyState: "open",
			send: (raw: string) => events.push(raw),
		},
		registered: true,
		device: { id: "ABCD-EFGH-JKMN", key: "test" },
		players: new Map(),
		readers: new Map(),
	};
	const restore = vi.fn();
	const request = vi.fn();
	const finish = vi.fn();

	const connection = { current: session };
	const screen = display(connection, {
		video,
		monitor: query("#monitor"),
		fps: query("#fps"),
		tray: vi.fn(),
		request,
		finish,
		updateStats: vi.fn(),
		restore,
	});
	const draw = playback(video, events);
	screen.watch(session, track(1));

	return {
		video,
		events,
		actions: { request, restore, finish },
		connection,
		draw,
	};
}
