import { strict as assert } from "node:assert";
import { test } from "vitest";
import { monitorIndex } from "./monitor/monitorIndex";
import { playMonitor } from "./monitor/playMonitor";
import { readFrames } from "./monitor/readFrames";

test("WebKitがトラックIDを置き換えても4番目の画面を識別する", () => {
	const fourth = 3;
	const track = { kind: "video", id: "dcbce99a-67ff-4e9f-b53a-aa9e74bbd77a" };
	assert.equal(monitorIndex({ track, streams: [{ id: "desktop-3" }] }), fourth);
});

const video = { kind: "video", id: "screen-0" };

test("先頭の画面は0として識別する", () => {
	assert.equal(
		monitorIndex({ track: video, streams: [{ id: "desktop-0" }] }),
		0,
	);
});

test("ストリームがない場合にトラック名で推測しない", () => {
	assert.equal(monitorIndex({ track: video, streams: [] }), null);
});

test("複数の画面を指すトラックは拒否する", () => {
	assert.equal(
		monitorIndex({
			track: video,
			streams: [{ id: "desktop-0" }, { id: "desktop-1" }],
		}),
		null,
	);
});

test("範囲外の画面は拒否する", () => {
	assert.equal(
		monitorIndex({ track: video, streams: [{ id: "desktop-64" }] }),
		null,
	);
});

test("選択した画面のヘッダーが来るまで再生しない", () => {
	const session = {
		screen: 1,
		generation: 2,
		header: { screen: 0, generation: 2 },
		playing: undefined,
		players: new Map([[1, { play: assert.fail, pause: assert.fail }]]),
	};
	playMonitor(session, assert.fail);
	assert.equal(session.playing, undefined);
});

test("同じ画面でも前の切替世代のヘッダーでは再生しない", () => {
	const session = {
		screen: 0,
		generation: 3,
		header: { screen: 0, generation: 1 },
		playing: undefined,
		players: new Map([[0, { play: assert.fail, pause: assert.fail }]]),
	};
	playMonitor(session, assert.fail);
	assert.equal(session.playing, undefined);
});

test("直接描画が終わったフレームを次の読み取り前に解放する", async () => {
	const calls: string[] = [];
	const stream = new ReadableStream<{ close(): void }>({
		start(controller) {
			controller.enqueue({ close: () => calls.push("close") });
			controller.enqueue({ close: () => calls.push("close") });
			controller.close();
		},
	});
	await readFrames(stream.getReader(), () => calls.push("draw"));
	assert.deepEqual(calls, ["draw", "close", "draw", "close"]);
});

test("描画に失敗したフレームも解放する", async () => {
	const frames: string[] = [];
	const stream = new ReadableStream<{ close(): void }>({
		start(controller) {
			controller.enqueue({
				close: () => {
					frames.push("closed");
				},
			});
		},
	});
	await assert.rejects(
		readFrames(stream.getReader(), () => {
			throw Error("描画失敗");
		}),
		/描画失敗/,
	);
	assert.deepEqual(frames, ["closed"]);
});

test("切断すると待機中の読み取りを終了してロックを解放する", async () => {
	const stream = new ReadableStream<{ close(): void }>();
	const reader = stream.getReader();
	const finished = readFrames(reader, () => assert.fail());
	await reader.cancel();
	await finished;
	assert.ok(!stream.locked);
});
