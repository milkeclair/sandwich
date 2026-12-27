import assert from "node:assert/strict";
import { test } from "vitest";
import { recoverVideo } from "./recoverVideo";

const firstDrawn = 1000;
const firstRequest = 3000;
const retryAt = 6000;
const fullBuffer = 4097;
const pulseBytes = 16;

function viewer() {
	const messages: unknown[] = [];
	const session = {
		screen: 2,
		generation: 4,
		enabled: true,
		header: { codec: "VP9", screen: 2, generation: 4 },
		players: new Map([[2, {}]]),
		lastDrawn: firstDrawn,
		channel: {
			readyState: "open",
			bufferedAmount: 0,
			send: (message: string) => messages.push(JSON.parse(message)),
		},
	};

	return { session, messages };
}

test("映像停止中も接続が維持されていれば復旧を要求する", () => {
	const { session, messages } = viewer();

	recoverVideo(session, {
		playback: session,
		now: firstRequest,
		visible: true,
	});

	assert.deepEqual(messages, [{ kind: "refresh", screen: 2, generation: 4 }]);
});

test("復旧要求を連続送信せず描画が止まったままなら再要求する", () => {
	const { session, messages } = viewer();

	recoverVideo(session, {
		playback: session,
		now: firstRequest,
		visible: true,
	});
	recoverVideo(session, { playback: session, now: retryAt - 1, visible: true });
	recoverVideo(session, { playback: session, now: retryAt, visible: true });

	assert.equal(messages.length, 2);
});

test("描画が再開したら復旧要求を止める", () => {
	const { session, messages } = viewer();

	recoverVideo(session, {
		playback: session,
		now: firstRequest,
		visible: true,
	});
	session.lastDrawn = retryAt - 1;
	recoverVideo(session, { playback: session, now: retryAt, visible: true });

	assert.equal(messages.length, 1);
});

test("正常な描画中に復旧を要求しない", () => {
	const { session, messages } = viewer();

	recoverVideo(session, {
		playback: session,
		now: firstRequest - 1,
		visible: true,
	});

	assert.equal(messages.length, 0);
});

test("非表示中は復旧を要求しない", () => {
	const { session, messages } = viewer();

	recoverVideo(session, { playback: session, now: retryAt, visible: false });

	assert.equal(messages.length, 0);
});

test("切替中は旧世代の復旧を要求しない", () => {
	const { session, messages } = viewer();

	session.generation++;
	recoverVideo(session, { playback: session, now: retryAt, visible: true });

	assert.equal(messages.length, 0);
});

test("操作経路が混雑していれば新たな要求を積まない", () => {
	const { session, messages } = viewer();

	session.channel.bufferedAmount = fullBuffer;
	recoverVideo(session, { playback: session, now: retryAt, visible: true });

	assert.equal(messages.length, 0);
});

test("Linux固有の復旧処理に重ねて要求しない", () => {
	const { session, messages } = viewer();

	Reflect.deleteProperty(session, "players");
	recoverVideo(session, { playback: session, now: retryAt, visible: true });

	assert.equal(messages.length, 0);
});

test("生存通知だけが送出待ちでも映像の復旧を要求する", () => {
	const { session, messages } = viewer();

	session.channel.bufferedAmount = pulseBytes;
	recoverVideo(session, { playback: session, now: retryAt, visible: true });

	assert.equal(messages.length, 1);
});

test("AV1の映像が止まった場合も復旧を要求する", () => {
	const { session, messages } = viewer();
	session.header.codec = "AV1";
	recoverVideo(session, {
		playback: session,
		now: firstRequest,
		visible: true,
	});
	assert.deepEqual(messages, [{ kind: "refresh", screen: 2, generation: 4 }]);
});
