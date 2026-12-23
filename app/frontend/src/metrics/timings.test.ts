import { expect, it } from "vitest";
import { timings } from "./timings";

const fastFrames = 19;
const slow = 100;
const capacity = 256;

it("20枚のうち1枚だけ遅い場合は19番目の時間をP95とする", () => {
	const elapsed = timings();
	elapsed.add(slow);

	for (const index of Array(fastFrames).keys()) {
		elapsed.add(index);
	}

	expect(elapsed.report()).toEqual({
		count: 20,
		mean: 13.55,
		p95: 18,
		max: slow,
	});
});

it("記録できない時間をゼロとして扱わない", () => {
	const elapsed = timings();
	elapsed.add(Number.NaN);
	elapsed.add(-1);
	expect(elapsed.report()).toBeUndefined();
});

it("上限を超えたときも全件の平均と最大を保持してP95だけを欠測とする", () => {
	const elapsed = timings();

	for (const index of Array(capacity).keys()) {
		elapsed.add(index);
	}

	elapsed.add(capacity);
	expect(elapsed.report()).toEqual({
		count: capacity + 1,
		mean: capacity / 2,
		p95: undefined,
		max: capacity,
	});
});
