import { strict as assert } from "node:assert";
import { test } from "node:test";
import { timeline } from "./frames.mjs";

const start = 100;
const later = 150;
test("復号中に届いた次のフレームを今回の枚数に含めない", () => {
	const frames = timeline();
	const first = frames.receive(start);
	frames.receive(later);
	assert.equal(frames.decoded(first), 1);
});

test("復号されなかったフレームを次の復号完了時に数える", () => {
	const frames = timeline();
	frames.receive(start);
	const next = frames.receive(later);
	assert.equal(frames.decoded(next), 2);
});

test("同じ時刻に届いたフレームを区別する", () => {
	const frames = timeline();
	frames.receive(start);
	const next = frames.receive(start);
	assert.equal(frames.decoded(next), 2);
});

test("既に破棄したフレームが返っても次のフレームの受信数を変えない", () => {
	const frames = timeline();
	const first = frames.receive(start);
	const second = frames.receive(later);
	frames.decoded(first);
	frames.decoded(first);
	assert.equal(frames.decoded(second), 1);
});

test("復号が一度も完了しない場合は待機数に上限を設ける", () => {
	const frames = timeline();
	const capacity = 128;

	for (const index of Array(capacity).keys()) {
		frames.receive(index);
	}

	assert.throws(() => frames.receive(capacity), /映像の復号が進んでいません/);
});
