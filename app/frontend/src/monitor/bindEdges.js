import { content } from "../pointer/content.mjs";
import { cancelPreview } from "./cancelPreview";
import { crossing } from "./crossing";
import { placeCursor } from "./placeCursor";
import { preload } from "./preload";

const dwellMs = 200;

function blocked(session, { event, video }) {
	return (
		!session?.enabled ||
		session.role !== "viewer" ||
		!session.edges?.length ||
		event.pointerType !== "mouse" ||
		event.buttons ||
		session.drag ||
		session.keys?.size ||
		document.activeElement !== video ||
		!document.hasFocus() ||
		document.hidden
	);
}

function switchScreen(connection, { video, choose, pending, macCursor }) {
	const { session, generation, event, target } = pending;

	if (
		connection.current !== session ||
		session.generation !== generation ||
		blocked(session, { event, video })
	) {
		return;
	}

	const box = content(video);
	const current = box && crossing(session, { event, box });

	if (current?.screen !== target.screen || current.side !== target.side) {
		return;
	}

	choose(current.screen);

	if (
		connection.current === session &&
		!session.enabled &&
		session.screen === current.screen
	) {
		session.landing = { ...current, trusted: event.isTrusted };

		// 映像の受信中にマウスがウィンドウ外へ出るとmacOS側の移動は取り消される。
		if (macCursor && (current.side === "top" || current.side === "bottom")) {
			placeCursor(video, { target: session.landing, bridge: macCursor });
		}
	}
}

function matches(wait, { session, target }) {
	return (
		wait?.session === session &&
		wait.generation === session.generation &&
		wait.target.screen === target.screen &&
		wait.target.side === target.side
	);
}

export function bindEdges(connection, { video, choose, macCursor }) {
	const timer = {};
	function cancel() {
		clearTimeout(timer.id);
		cancelPreview(timer.pending?.session);
		timer.pending = undefined;
	}

	function leave() {
		cancel();

		if (connection.current) {
			connection.current.inside = undefined;
		}
	}

	function move(event) {
		const session = connection.current;

		if (!session || event.timeStamp <= session.inputSince) {
			return;
		}

		const box = content(video);

		if (!box || blocked(session, { event, video })) {
			return leave();
		}

		const target = crossing(session, { event, box });

		if (!target) {
			return cancel();
		}

		if (matches(timer.pending, { session, target })) {
			// 同じ辺に沿った移動では開始時刻を維持し、移動先の座標だけを更新する。
			timer.pending.event = event;

			return;
		}

		cancel();
		const pending = { session, generation: session.generation, event, target };
		timer.pending = pending;
		preload(session, target.screen);
		timer.id = setTimeout(() => {
			timer.pending = undefined;
			switchScreen(connection, { video, choose, pending, macCursor });
			cancelPreview(session);
		}, dwellMs);
	}

	video.addEventListener("pointermove", move);
	video.addEventListener("pointerleave", leave);
	video.addEventListener("pointerdown", leave);
	video.addEventListener("pointercancel", leave);
	video.addEventListener("keydown", leave);
	video.addEventListener("wheel", leave);
	video.addEventListener("blur", leave);
}
