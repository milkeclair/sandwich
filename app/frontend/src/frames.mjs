// 復号は非同期なので、描画時点の受信総数には次のフレームも含まれる。
export class Frames {
	#pending = [];
	#last = -1;

	receive(now) {
		if (this.#pending.length >= 128) {
			throw Error("映像の復号が進んでいません。");
		}

		this.#last = Math.max(this.#last + 1, Math.round(now * 1000));
		this.#pending.push(this.#last);

		return this.#last;
	}

	draw(timestamp) {
		const index = this.#pending.indexOf(timestamp);

		if (index < 0) {
			return 0;
		}

		this.#pending.splice(0, index + 1);

		return index + 1;
	}
}
