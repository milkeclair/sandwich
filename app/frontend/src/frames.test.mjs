import { strict as assert } from "node:assert";
import { test } from "node:test";
import { timeline } from "./frames.mjs";

const start = 100;
const later = 150;
test("描画より先に届いた次のフレームを描画落ちに含めない", () => {
	const frames = timeline();
	const first = frames.receive(start);
	frames.receive(later);
	assert.equal(frames.draw(first), 1);
});

test("復号されなかったフレームを次の描画時に数える", () => {
	const frames = timeline();
	frames.receive(start);
	const next = frames.receive(later);
	assert.equal(frames.draw(next), 2);
});

test("同じ時刻に届いたフレームを区別する", () => {
	const frames = timeline();
	frames.receive(start);
	const next = frames.receive(start);
	assert.equal(frames.draw(next), 2);
});

test("既に破棄したフレームが返っても次のフレームの受信数を変えない", () => {
	const frames = timeline();
	const first = frames.receive(start);
	const second = frames.receive(later);
	frames.draw(first);
	frames.draw(first);
	assert.equal(frames.draw(second), 1);
});
