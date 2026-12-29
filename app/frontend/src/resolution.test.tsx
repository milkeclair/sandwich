// @vitest-environment happy-dom

import { cleanup, fireEvent, render } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { App } from "./App";
import { bindControls } from "./session/controls";
import { query } from "./session/query";

function viewer() {
	vi.useFakeTimers();
	const { container } = render(<App />);
	const video = container.querySelector("canvas");
	const resolution = container.querySelector<HTMLSelectElement>("#resolution");

	if (!video || !resolution) {
		throw Error("操作欄がありません");
	}

	const session = {
		enabled: true,
		generation: 1,
		screen: 1,
		header: { limit: 0, fps: 60 },
	};
	const transmit = vi.fn();
	const request = vi.fn().mockResolvedValue({});
	const { adapt, restore } = bindControls(
		{ current: session },
		{
			video,
			monitor: query("#monitor"),
			fps: query("#fps"),
			zoom: query("#zoom"),
			transmit,
			request,
			finish: vi.fn(),
		},
	);

	return {
		session,
		resolution,
		transmit,
		settings: { adapt, restore },
		request,
	};
}
afterEach(() => {
	cleanup();
	vi.useRealTimers();
});

it("720pを選ぶと同じモニターに解像度だけを要求する", () => {
	const { resolution, transmit } = viewer();
	fireEvent.change(resolution, { target: { value: "720" } });
	expect(transmit.mock.calls).toEqual([
		["reset"],
		["select", { screen: 1, limit: 720, fixed: true }],
	]);
});
it("自動ではホストの提案を採用し新しい画面まで入力を止める", () => {
	const {
		session,
		settings: { adapt },
	} = viewer();
	adapt(session, { limit: 0, suggested: 900 });
	expect(session).toMatchObject({ generation: 2, enabled: false });
});
it("原寸の指定を自動調整で上書きしない", () => {
	const {
		session,
		resolution,
		settings: { adapt },
		transmit,
	} = viewer();
	fireEvent.change(resolution, { target: { value: "0" } });
	adapt(session, { limit: 0, suggested: 720 });
	expect(transmit.mock.calls).toEqual([["quality", { fixed: true }]]);
});
it("ドラッグ操作中は自動変更を見送る", () => {
	const {
		session,
		settings: { adapt },
		transmit,
	} = viewer();
	Object.assign(session, { drag: { id: 1 } });
	adapt(session, { limit: 0, suggested: 720 });
	expect(transmit).not.toHaveBeenCalled();
});
it("登録済みの設定を復元するときは目標FPSを先に送る", () => {
	const {
		session,
		settings: { restore },
		transmit,
	} = viewer();
	restore(session, { resolution: "720", fps: 30 });
	expect(transmit.mock.calls).toEqual([
		["rate", { fps: 30 }],
		["reset"],
		["select", { screen: 1, limit: 720, fixed: true }],
	]);
});
it("自動で一段下げた値は保存しない", () => {
	const {
		session,
		settings: { adapt },
		request,
	} = viewer();
	adapt(session, { limit: 0, suggested: 900 });
	expect(request).not.toHaveBeenCalled();
});
it("選んだ固定解像度を保存する", () => {
	const { resolution, request } = viewer();
	fireEvent.change(resolution, { target: { value: "1080" } });
	expect(request.mock.lastCall?.[1].video).toEqual({
		resolution: "1080",
		fps: 30,
	});
});
it("キーを押している間は自動調整で入力を解除しない", () => {
	const {
		session,
		settings: { adapt },
		transmit,
	} = viewer();
	Object.assign(session, { keys: new Set(["ArrowDown"]) });
	adapt(session, { limit: 0, suggested: 720 });
	expect(transmit).not.toHaveBeenCalled();
});
it("キーを離した後は新しい調整の提案を受け付ける", () => {
	const {
		session,
		settings: { adapt },
		transmit,
	} = viewer();
	const keys = new Set(["ArrowDown"]);
	Object.assign(session, { keys });
	adapt(session, { limit: 0, suggested: 720 });
	keys.clear();
	adapt(session, { limit: 0, suggested: 900 });
	expect(transmit.mock.calls).toEqual([
		["reset"],
		["select", { screen: 1, limit: 900 }],
	]);
});

it("自動選択中と同じ720pを指定しても固定を通知する", () => {
	const { session, resolution, transmit } = viewer();
	const limit = 720;
	session.header.limit = limit;
	fireEvent.change(resolution, { target: { value: "720" } });
	expect(transmit.mock.calls).toEqual([["quality", { fixed: true }]]);
});

it("原寸設定を復元するときも画質優先を通知する", () => {
	const {
		session,
		settings: { restore },
		transmit,
	} = viewer();
	restore(session, { resolution: "0", fps: 60 });
	expect(transmit.mock.calls).toEqual([["quality", { fixed: true }]]);
});

it("原寸から自動に戻すと同じ寸法でも固定を解除する", () => {
	const { resolution, transmit } = viewer();
	fireEvent.change(resolution, { target: { value: "0" } });
	fireEvent.change(resolution, { target: { value: "auto" } });
	expect(transmit).toHaveBeenLastCalledWith("quality", { fixed: false });
});
