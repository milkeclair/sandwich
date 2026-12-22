import { keyCode } from "../keyboard.mjs";
import { cancelMove, queueMove, released } from "../pointer.mjs";

export function enableInput(session) {
	// WebViewの配送待ちの入力と同じ時計で、画面を操作可能にした時点を記録する。
	session.inputSince = new Event("shown").timeStamp;
	session.enabled = true;
}

export function bindInput(state, { video, finish }) {
	function stale(event) {
		return event.timeStamp <= state.current?.inputSince;
	}

	function transmit(kind, props = {}) {
		if (kind === "reset" && state.current) {
			cancelMove(state.current);
			state.current.keys?.clear();
			state.current.drag = undefined;
			state.current.wheel = undefined;
		}

		if (
			!state.current?.enabled ||
			state.current.role !== "viewer" ||
			state.current.channel.readyState !== "open"
		) {
			return;
		}

		if (state.current.channel.bufferedAmount > 65536) {
			return finish("操作が遅延したため切断しました。");
		}

		state.current.channel.send(
			JSON.stringify({ kind, generation: state.current.generation, ...props }),
		);
	}

	function controlling() {
		return (
			state.current?.enabled &&
			state.current.role === "viewer" &&
			document.activeElement === video
		);
	}
	video.onblur = () => transmit("reset");
	window.addEventListener("blur", () => transmit("reset"));
	window.addEventListener("focus", () => {
		if (state.current?.enabled && state.current.role === "viewer") {
			video.focus();
		}
	});
	document.addEventListener("keydown", keyboard);
	document.addEventListener("keyup", keyboard);
	function keyboard(e) {
		if (stale(e) || !document.hasFocus() || document.hidden) {
			return;
		}

		if (
			e.target === document.body &&
			state.current?.enabled &&
			state.current.role === "viewer"
		) {
			video.focus();
		}

		if (!controlling()) {
			return;
		}

		e.preventDefault();
		const code = keyCode(e);

		if (!code) {
			return;
		}

		state.current.keys ??= new Set();
		const { keys } = state.current;
		const down = e.type === "keydown";
		// 切り替え中もOSのキーリピートは続くため、今の画面で押し始めたキーだけを送る。

		if (down) {
			if (e.repeat && !keys.has(code)) {
				return;
			}

			keys.add(code);
		} else if (!keys.delete(code)) {
			return;
		}

		transmit("key", { code, down });
	}

	function move(e, wheel = false) {
		const rect = video.getBoundingClientRect();
		const scale = Math.min(
			rect.width / video.width,
			rect.height / video.height,
		);

		if (!Number.isFinite(scale) || !scale) {
			return false;
		}

		const width = video.width * scale,
			height = video.height * scale;
		const x = (e.clientX - rect.left - (rect.width - width) / 2) / width;
		const y = (e.clientY - rect.top - (rect.height - height) / 2) / height;

		if (x < 0 || x > 1 || y < 0 || y > 1) {
			return false;
		}

		const session = state.current;
		const position = { x: Math.round(x * 65535), y: Math.round(y * 65535) };
		const last = session.wheel;

		if (
			wheel &&
			last?.generation === session.generation &&
			last.x === position.x &&
			last.y === position.y
		) {
			return true;
		}

		session.wheel = wheel
			? { ...position, generation: session.generation }
			: undefined;
		session.position = position;
		transmit("move", position);

		return true;
	}
	video.onpointermove = (e) => {
		if (stale(e) || !controlling()) {
			return;
		}

		const session = state.current;

		if (session.drag && session.drag.id !== e.pointerId) {
			return;
		}

		if (released(session.drag, e)) {
			return endDrag(e);
		}

		queueMove(session, e, (latest) => {
			if (state.current === session && controlling()) {
				move(latest);
			}
		});
	};
	video.onpointerdown = (e) => {
		if (
			stale(e) ||
			!state.current?.enabled ||
			state.current.role !== "viewer" ||
			state.current.drag ||
			![0, 2].includes(e.button)
		) {
			return;
		}

		e.preventDefault();
		video.focus();
		cancelMove(state.current);

		if (!move(e) || !controlling()) {
			return;
		}

		video.setPointerCapture(e.pointerId);
		const code = e.button === 2 ? "right" : "left";
		state.current.drag = { id: e.pointerId, code };
		transmit("button", { ...state.current.position, code, down: true });
	};
	function endDrag(e) {
		if (stale(e) || !controlling() || state.current.drag?.id !== e.pointerId) {
			return;
		}

		const { code } = state.current.drag;
		state.current.drag = undefined;
		// 短いスワイプは描画予約より先に終わるため、指を離した位置をここで確定する。
		cancelMove(state.current);
		move(e);

		if (!controlling()) {
			return;
		}

		transmit("button", {
			...state.current.position,
			code,
			down: false,
		});
	}
	video.onpointerup = endDrag;
	video.onlostpointercapture = (e) => {
		if (!stale(e) && state.current?.drag?.id === e.pointerId) {
			transmit("reset");
		}
	};
	video.onpointercancel = (e) => {
		if (!stale(e)) {
			transmit("reset");
		}
	};
	video.oncontextmenu = (e) => {
		if (controlling()) {
			e.preventDefault();
		}
	};
	video.onwheel = (e) => {
		if (!controlling()) {
			return;
		}

		e.preventDefault();

		if (stale(e) || !e.deltaY) {
			return;
		}
		// ホイールはホストの現在位置に届く。描画待ちの移動に追い越されないようにする。

		cancelMove(state.current);

		if (!move(e, true) || !controlling()) {
			return;
		}

		transmit("wheel", { y: e.deltaY > 0 ? -120 : 120 });
	};

	return transmit;
}
