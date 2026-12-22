import { strict as assert } from "node:assert";
import { test } from "node:test";
import { Frames } from "./frames.mjs";

test("描画より先に届いた次のフレームを描画落ちに含めない", () => {
	const frames = new Frames();
	const first = frames.receive(100);
	frames.receive(150);
	assert.equal(frames.draw(first), 1);
});

test("復号されなかったフレームを次の描画時に数える", () => {
	const frames = new Frames();
	frames.receive(100);
	const next = frames.receive(150);
	assert.equal(frames.draw(next), 2);
});

test("同じ時刻に届いたフレームを区別する", () => {
	const frames = new Frames();
	frames.receive(100);
	const next = frames.receive(100);
	assert.equal(frames.draw(next), 2);
});
