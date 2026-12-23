const capacity = 256;
const percentile = 0.95;

export function timings() {
	const values: number[] = [];
	const totals = { count: 0, sum: 0, max: 0 };

	function add(ms: number) {
		if (!Number.isFinite(ms) || ms < 0) {
			return;
		}

		totals.count++;
		totals.sum += ms;
		totals.max = Math.max(totals.max, ms);

		if (values.length < capacity) {
			values.push(ms);
		}
	}

	function report() {
		const { count, sum, max } = totals;

		if (!count) {
			return;
		}

		// タイマーが止まっている間に上限を超えたら、一部だけで分位点を推定しない。
		const rank = Math.ceil(count * percentile);
		const p95 =
			count === values.length
				? values.sort((left, right) => left - right)[rank - 1]
				: undefined;

		return { count, mean: sum / count, p95, max };
	}

	return { add, report };
}
