// @vitest-environment happy-dom

import {
	act,
	cleanup,
	fireEvent,
	render,
	screen,
} from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { App } from "./App";
import { journal } from "./journal";
import { clear as clearSamples } from "./samples/clear";
import { text as samples } from "./samples/text";
import { bindControls } from "./session/controls";
import { query } from "./session/query";

const intervalMs = 1000;
const toggleMs = 300;
const remainingMs = 2 * (intervalMs - toggleMs);

function controls() {
	vi.useFakeTimers();
	const { container } = render(<App />);
	const video = container.querySelector("canvas");

	if (!video) {
		throw Error();
	}

	const peer = { close: vi.fn(), getStats: vi.fn(async () => new Map()) };
	const session = { enabled: true, header: { codec: "VP9", fps: 60 }, peer };
	const transmit = vi.fn();
	const connection = { current: session };
	const { updateStats } = bindControls(connection, {
		video,
		zoom: query("#zoom"),
		monitor: query("#monitor"),
		fps: query("#fps"),
		transmit,
		request: vi.fn(),
		finish: vi.fn(),
	});

	return {
		replaceVideo(next: { fps: number; width: number; height: number }) {
			session.header = { codec: "VP9", fps: next.fps };
			video.width = next.width;
			video.height = next.height;
		},
		transmit,
		peer,
		start: () => updateStats(session),
		stats: container.querySelector("#stats"),
	};
}
afterEach(() => {
	if (journal.isEnabled) {
		fireEvent.click(screen.getByLabelText("この起動中に記録"));
	}

	cleanup();
	clearSamples();
	vi.useRealTimers();
});
it("初期状態で性能を閉じている間は統計を要求しない", async () => {
	const view = controls();
	view.start();
	await vi.advanceTimersByTimeAsync(intervalMs);
	expect(view.peer.getStats).not.toHaveBeenCalled();
});
it("表示を開かず記録した区間に映像サイズと目標FPSがある", async () => {
	const view = controls();
	fireEvent.click(screen.getByLabelText("この起動中に記録"));
	view.start();
	await act(async () => {
		await vi.advanceTimersByTimeAsync(intervalMs);
	});
	expect(JSON.parse(samples())).toMatchObject({
		targetFps: 60,
		width: 300,
		height: 150,
	});
});
it("統計の取得中に映像が変わっても、集計した時点の時刻と映像設定を記録する", async () => {
	const view = controls();
	fireEvent.click(screen.getByLabelText("この起動中に記録"));
	const end = Date.now() + intervalMs;
	view.peer.getStats.mockImplementationOnce(async () => {
		await new Promise((resolve) => setTimeout(resolve, toggleMs));

		return new Map();
	});
	view.start();
	await vi.advanceTimersByTimeAsync(intervalMs);
	view.replaceVideo({ fps: 30, width: 1280, height: 720 });
	await act(async () => {
		await vi.advanceTimersByTimeAsync(toggleMs);
	});
	expect(JSON.parse(samples())).toMatchObject({
		timeMs: end,
		targetFps: 60,
		width: 300,
		height: 150,
	});
});
it("性能の開閉を挟んでも記録の周期を変えない", async () => {
	const view = controls();
	fireEvent.click(screen.getByLabelText("この起動中に記録"));
	view.start();

	if (!view.stats) {
		throw Error();
	}

	await vi.advanceTimersByTimeAsync(toggleMs);
	fireEvent.click(view.stats);
	await vi.advanceTimersByTimeAsync(toggleMs);
	fireEvent.click(view.stats);
	await act(async () => {
		await vi.advanceTimersByTimeAsync(remainingMs);
	});
	expect(samples().split("\n")).toHaveLength(2);
});
it("性能を閉じると記録していないホストの計測も止まる", () => {
	const view = controls();

	if (!view.stats) {
		throw Error();
	}

	fireEvent.click(view.stats);
	fireEvent.click(view.stats);
	expect(view.transmit.mock.calls).toEqual([
		["metrics", { enabled: true }],
		["metrics", { enabled: false }],
	]);
});

it("性能を閉じる前に開始した取得結果を再表示しない", async () => {
	const view = controls();

	if (!view.stats) {
		throw Error();
	}

	view.peer.getStats.mockImplementationOnce(async () => {
		await new Promise((resolve) => setTimeout(resolve, toggleMs));

		return new Map();
	});
	fireEvent.click(view.stats);
	await vi.advanceTimersByTimeAsync(intervalMs);
	expect(view.peer.getStats).toHaveBeenCalledOnce();
	fireEvent.click(view.stats);
	await vi.advanceTimersByTimeAsync(toggleMs);
	expect(document.querySelector("#metrics")?.textContent).toBe("");
});
