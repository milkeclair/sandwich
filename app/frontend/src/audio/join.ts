import { format } from "./format";
import { variation } from "./variation";

const threshold = 0.04;
const multiplier = 4;
const length = format.fade * format.rate;

// 受信側では通信中に抜けた区間が分からない。通常の傾きから外れた段差だけをならす。
export function join(
	samples: Float32Array,
	{
		previous,
		slope,
		hasSkipped,
	}: { previous: number; slope: number; hasSkipped: boolean },
) {
	const jump = Math.abs(samples[0] - previous);
	const adjacent = Math.max(slope, variation(samples));

	if (!hasSkipped && jump <= Math.max(threshold, multiplier * adjacent)) {
		return;
	}

	samples.subarray(0, length).forEach((sample, index) => {
		samples[index] = previous + (sample - previous) * (index / length);
	});
}
