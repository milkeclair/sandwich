const capacity = 128;
const microseconds = 1000;

// 最小化中は描画が止まっても復号は続くため、復号待ちだけを上限の対象にする。
export function timeline() {
	const pending: number[] = [];
	const clock = { last: -1 };
	function receive(now: number) {
		if (pending.length >= capacity) {
			throw Error("映像の復号が進んでいません。");
		}

		clock.last = Math.max(clock.last + 1, Math.round(now * microseconds));
		pending.push(clock.last);

		return clock.last;
	}

	function decoded(timestamp: number) {
		const index = pending.indexOf(timestamp);

		if (index < 0) {
			return 0;
		}

		pending.splice(0, index + 1);

		return index + 1;
	}

	return { receive, decoded };
}
