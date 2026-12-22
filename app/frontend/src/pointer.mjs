export function queueMove(session, event, send) {
	session.motion = event;

	if (session.frame !== undefined) {
		return;
	}

	const generation = session.generation;
	function flush() {
		const latest = session.motion;
		session.motion = undefined;

		if (latest && session.generation === generation) {
			send(latest);
		}
	}

	function tick() {
		session.frame = session.motion ? requestAnimationFrame(tick) : undefined;
		flush();
	}

	// 初動を次の描画まで待つと、表示周期の分だけ操作が遅れる。
	const first = requestAnimationFrame(tick);
	session.frame = first;
	queueMicrotask(() => {
		if (session.frame === first) {
			flush();
		}
	});
}

export function cancelMove(session) {
	if (session.frame === undefined) {
		return;
	}

	cancelAnimationFrame(session.frame);
	session.frame = undefined;
	session.motion = undefined;
}

export function released(drag, event) {
	if (!drag || drag.id !== event.pointerId) {
		return false;
	}
	// 複数ボタンを押すと最後の解放までpointerupが届かない。

	const mask = drag.code === "right" ? 2 : 1;

	return (event.buttons & mask) === 0;
}
