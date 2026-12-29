import { content } from "../pointer/content";
import type { Connection, Session } from "../sessionState";
import type { Bridge, Landing, Timer, Wait } from "../sessionTypes";

import { cancelPreview } from "./cancelPreview";
import { crossing } from "./crossing";
import { placeCursor } from "./placeCursor";
import { preload } from "./preload";

type SwitchScreenOptions = {
	video: HTMLCanvasElement;
	choose: (index: number) => void;
	pending: Wait;
	macCursor?: Bridge | undefined;
};

const dwellMs = 2_000;
// 端に入った瞬間に先読みすると、切り替える前に画像の有効期限が切れる。
const previewLeadMs = 200;
const previewDelayMs = dwellMs - previewLeadMs;

function blocked(
	session: Pick<Session, "enabled" | "role" | "edges" | "drag" | "keys"> | null,
	{ event, video }: { event: PointerEvent; video: HTMLCanvasElement },
) {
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

function currentTarget(
	connection: Pick<Connection, "current">,
	{ video, pending }: Pick<SwitchScreenOptions, "video" | "pending">,
) {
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

	return current;
}

function switchScreen(
	connection: Pick<Connection, "current">,
	{ video, choose, pending, macCursor }: SwitchScreenOptions,
) {
	const { session, event } = pending;
	const current = currentTarget(connection, { video, pending });

	if (!current) {
		return;
	}

	choose(current.screen);

	if (
		connection.current === session &&
		!session.enabled &&
		session.screen === current.screen
	) {
		session.landing = { ...current, trusted: event.isTrusted };

		const previewed = session.preloads?.previewMs !== undefined;
		const vertical = current.side === "top" || current.side === "bottom";

		if (macCursor && previewed && vertical) {
			placeCursor(video, { target: session.landing, bridge: macCursor });
		}
	}
}

function matches(
	wait: Wait | undefined,
	{
		session,
		target,
	}: {
		session: Pick<Session, "generation">;
		target: Pick<Landing, "screen" | "side">;
	},
) {
	return (
		wait?.session === session &&
		wait.generation === session.generation &&
		wait.target.screen === target.screen &&
		wait.target.side === target.side
	);
}

function waiting(connection: Pick<Connection, "current">) {
	const timer: { id?: Timer; preview?: Timer; pending?: Wait } = {};
	function cancel() {
		clearTimeout(timer.id);
		clearTimeout(timer.preview);
		cancelPreview(timer.pending?.session);
		timer.pending = undefined;
	}

	function leave() {
		cancel();

		if (connection.current) {
			connection.current.inside = undefined;
		}
	}

	function schedule(video: HTMLCanvasElement, pending: Wait) {
		timer.preview = setTimeout(() => {
			if (currentTarget(connection, { video, pending })) {
				preload(pending.session, pending.target.screen);
			}
		}, previewDelayMs);
	}

	return { timer, cancel, leave, schedule };
}

export function bindEdges(
	connection: Pick<Connection, "current">,
	{
		video,
		choose,
		macCursor,
	}: {
		video: HTMLCanvasElement;
		choose: (index: number) => void;
		macCursor?: Bridge | undefined;
	},
) {
	const { timer, cancel, leave, schedule } = waiting(connection);
	function move(event: PointerEvent) {
		const session = connection.current;

		if (
			!session ||
			session.generation === undefined ||
			event.timeStamp <= (session.inputSince ?? -1)
		) {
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

		if (timer.pending && matches(timer.pending, { session, target })) {
			// 同じ辺に沿った移動では開始時刻を維持し、移動先の座標だけを更新する。
			timer.pending.event = event;

			return;
		}

		cancel();
		const pending = { session, generation: session.generation, event, target };
		timer.pending = pending;
		schedule(video, pending);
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
