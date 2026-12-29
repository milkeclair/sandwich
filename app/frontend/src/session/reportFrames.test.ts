// @vitest-environment happy-dom
import assert from "node:assert/strict";
import { test } from "vitest";
import { reportFrames } from "./reportFrames";

function viewer() {
	const messages: string[] = [];
	const session = {
		enabled: true,
		players: new Map([[1, document.createElement("video")]]),
		screen: 1,
		generation: 2,
		channel: {
			readyState: "open" as const,
			bufferedAmount: 0,
			send: (message: string) => messages.push(message),
		},
		rendering: { start: 0, count: 7, screen: 1, generation: 2 },
	};

	return { session, messages };
}

const now = 1000;

test("操作画面に描画した枚数をホストへ通知する", () => {
	const { session, messages } = viewer();
	reportFrames(session, { now, visible: true });
	assert.deepEqual(
		messages.map((message) => JSON.parse(message)),
		[{ kind: "playback", screen: 1, generation: 2, fps: 7 }],
	);
});

test("最小化を挟んだ区間は描画低下に数えない", () => {
	const { session, messages } = viewer();
	reportFrames(session, { now, visible: false });
	reportFrames(session, { now: now * 2, visible: true });
	assert.equal(messages.length, 0);
});

test("モニター変更前の描画数を送信しない", () => {
	const { session, messages } = viewer();
	session.generation++;
	reportFrames(session, { now, visible: true });
	assert.equal(messages.length, 0);
});

test("映像停止中は0fpsも通知する", () => {
	const { session, messages } = viewer();
	session.rendering.count = 0;
	reportFrames(session, { now, visible: true });
	assert.equal(JSON.parse(messages[0]).fps, 0);
});

test("混雑時に描画通知を操作経路に追加しない", () => {
	const { session, messages } = viewer();
	const buffered = 5000;
	session.channel.bufferedAmount = buffered;
	reportFrames(session, { now, visible: true });
	assert.equal(messages.length, 0);
});
