const capacity = 128;
const microseconds = 1000;

// 復号は非同期なので、描画時点の受信総数には次のフレームも含まれる。
export function timeline() {
	const pending = [];
	const clock = { last: -1 };
	function receive(now) {
		if (pending.length >= capacity) {
			throw Error("映像の復号が進んでいません。");
		}

		clock.last = Math.max(clock.last + 1, Math.round(now * microseconds));
		pending.push(clock.last);

		return clock.last;
	}

	function draw(timestamp) {
		const index = pending.indexOf(timestamp);

		if (index < 0) {
			return 0;
		}

		pending.splice(0, index + 1);

		return index + 1;
	}

	return { receive, draw };
}
