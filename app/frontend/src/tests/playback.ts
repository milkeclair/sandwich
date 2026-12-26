import { vi } from "vitest";
import type { createMetrics } from "../performance";
import { display } from "../session/display";
import { track } from "./track";

type Metrics = ReturnType<typeof createMetrics>;
type Draw = (
	time: number,
	meta: Pick<VideoFrameCallbackMetadata, "presentedFrames">,
) => void;

const onFrame = "requestVideoFrameCallback" satisfies keyof HTMLVideoElement;

export function playback() {
	const callbacks: Partial<Record<"draw", Draw>> = {};
	const player = {
		videoWidth: 320,
		videoHeight: 240,
		play: async () => {},
		[onFrame](callback: Draw) {
			callbacks.draw = callback;
		},
	};
	const video = document.createElement("canvas");
	const monitor = document.createElement("div");
	const fps = document.createElement("select");
	Object.defineProperty(video, "getContext", {
		value: () => ({ drawImage: vi.fn() }),
	});
	vi.stubGlobal("window", {});

	vi.stubGlobal("document", { createElement: () => player });
	const measurement: { metrics?: Metrics } = {};
	const session = {
		enabled: true,
		screen: 0,
		generation: 1,
		header: { screen: 0, generation: 1, count: 1 },
		readers: new Map(),
		players: new Map(),
		get metrics() {
			return measurement.metrics;
		},
	};

	const screen = display(
		{ current: session },
		{
			video,
			monitor,
			fps,
			tray: vi.fn(),
			request: vi.fn(),
			finish: vi.fn(),
			updateStats: vi.fn(),
			restore: vi.fn(),
		},
	);
	screen.watch(session, track(0));

	return (metrics: Metrics | undefined, presentedFrames: number) => {
		measurement.metrics = metrics;

		if (!callbacks.draw) {
			throw Error("描画処理が未登録です");
		}

		callbacks.draw(0, { presentedFrames });
	};
}
