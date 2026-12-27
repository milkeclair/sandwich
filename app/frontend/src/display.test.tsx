// @vitest-environment happy-dom
import { cleanup } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { bindInput } from "./session/input";
import { linuxMedia } from "./session/linuxMedia";
import { viewer } from "./tests/display";

afterEach(() => {
	cleanup();
	vi.unstubAllGlobals();
	vi.restoreAllMocks();
});

const drawDelayMs = 50;
it("切り替え後に描いた最初の映像だけモニターと世代を通知する", () => {
	const { draw, events } = viewer();
	draw();
	draw();
	expect(events).toEqual([
		"draw",
		'{"kind":"shown","screen":1,"generation":2}',
		"draw",
	]);
});

it("前の世代の映像は通知しない", () => {
	const { events, draw, connection } = viewer();
	const session = connection.current;
	session.header.generation = 1;
	draw();
	expect(events).toEqual([]);
});

it("登録待ちに映像が続いても登録は一度だけで、成功後に描画を通知する", async () => {
	const {
		draw,
		events,
		actions: { request },
		connection,
	} = viewer();
	const session = connection.current;
	session.registered = false;
	request.mockResolvedValue({});
	draw();
	draw();
	expect(request).toHaveBeenCalledTimes(1);
	expect(events).toEqual(["draw", "draw"]);
	await Promise.resolve();
	expect(events.at(-1)).toBe('{"kind":"shown","screen":1,"generation":2}');
});

it("登録を解除されていたら描画を通知せず接続を終了する", async () => {
	const {
		draw,
		events,
		actions: { request, finish },
		connection,
	} = viewer();
	const session = connection.current;
	session.registered = false;
	request.mockRejectedValue(Error());
	draw();
	await vi.waitFor(() => expect(finish).toHaveBeenCalledOnce());
	expect(events).toEqual(["draw"]);
});

it("別の接続に変わった後で登録が完了しても操作を開始しない", async () => {
	const {
		draw,
		events,
		connection,
		actions: { request },
	} = viewer();
	const session = connection.current;
	session.registered = false;
	request.mockResolvedValue({});
	draw();
	connection.current = { ...session };
	await Promise.resolve();
	expect(events).toEqual(["draw"]);
});

it("登録待ちに画面が切り替わったら新しい世代の描画まで通知を待つ", async () => {
	const {
		draw,
		events,
		actions: { request },
		connection,
	} = viewer();
	const session = connection.current;
	session.registered = false;
	request.mockResolvedValue({});
	draw();
	session.generation++;
	await Promise.resolve();
	expect(events).toEqual(["draw"]);
	session.header.generation++;
	draw();
	expect(events.at(-1)).toBe('{"kind":"shown","screen":1,"generation":3}');
});

it("解像度の変更前に届いた寸法の違う映像では入力を再開しない", () => {
	const { events, draw, connection } = viewer();
	const session = connection.current;
	Object.assign(session.header, { width: 640, height: 480 });
	draw();
	expect(events).toEqual([]);
});

it("再接続時に最初の描画でだけ保存済みの設定を復元する", async () => {
	const {
		draw,
		actions: { request, restore },
		connection,
	} = viewer();
	const session = connection.current;
	session.registered = false;
	const video = { resolution: "720", fps: 60 };
	request.mockResolvedValue({ video });
	draw();
	await Promise.resolve();
	Object.assign(session, { enabled: false });
	draw();
	expect(restore.mock.calls).toEqual([[session, video]]);
});

it("通常画面の初回表示より前に発生したキーを新しい接続に渡さない", () => {
	vi.useFakeTimers();
	try {
		const {
			video,
			events,
			connection,
			draw,
			actions: { finish },
		} = viewer();
		bindInput(connection, { video, finish });
		const pending = new KeyboardEvent("keydown", {
			code: "KeyA",
			bubbles: true,
		});
		vi.advanceTimersByTime(drawDelayMs);
		draw();
		events.length = 0;
		video.dispatchEvent(pending);
		expect(events).toEqual([]);
	} finally {
		vi.useRealTimers();
	}
});

function linux() {
	const header = { generation: 1, width: 640, height: 480, count: 2 };
	const session = { header, generation: 1, screen: 0 };
	const getContext = vi.fn(() => ({ drawImage: vi.fn() }));
	const activate = vi.fn();
	const media = linuxMedia(
		{ current: session },
		{ session, video: { width: 0, height: 0, getContext }, activate },
	);

	return { media, getContext, activate };
}

const frame = Object.assign(document.createElement("canvas"), {
	displayWidth: 640,
	displayHeight: 480,
});
const sample = { generation: 1, screen: 0, elapsed: 1, received: 1 };

it("LinuxではWebKitGTK向けの設定で描画する", () => {
	const { media, getContext } = linux();
	media.draw(frame, sample);
	expect(getContext).toHaveBeenCalledWith("2d", { willReadFrequently: true });
});

it("Linuxで切替前のモニターの映像が届いても入力を有効にしない", () => {
	const { media, activate } = linux();
	media.draw(frame, { ...sample, screen: 1 });
	expect(activate).not.toHaveBeenCalled();
});

it("Linuxで解像度の変更中に異なる寸法の映像を描画しない", () => {
	const { media, getContext } = linux();
	media.draw(
		Object.assign(document.createElement("canvas"), {
			displayWidth: frame.displayHeight,
			displayHeight: frame.displayHeight,
		}),
		sample,
	);
	expect(getContext).not.toHaveBeenCalled();
});
