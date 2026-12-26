import { content } from "../pointer/content.mjs";
import { crossing } from "./crossing";

function blocked(session, { event, video }) {
	return (
		event.pointerType !== "mouse" ||
		event.buttons ||
		session.drag ||
		session.keys?.size ||
		document.activeElement !== video ||
		!document.hasFocus()
	);
}

export function bindEdges(connection, { video, choose }) {
	function move(event) {
		const session = connection.current;

		if (
			!session?.enabled ||
			!session.edges?.length ||
			session.role !== "viewer" ||
			event.timeStamp <= session.inputSince
		) {
			return;
		}

		if (blocked(session, { event, video })) {
			session.inside = undefined;

			return;
		}

		const box = content(video);

		if (!box) {
			return;
		}

		const target = crossing(session, { event, box });

		if (event.type === "pointerleave") {
			session.inside = undefined;
		}

		if (!target) {
			return;
		}

		choose(target.screen);

		if (
			connection.current === session &&
			!session.enabled &&
			session.screen === target.screen
		) {
			session.landing = { ...target, trusted: event.isTrusted };
		}
	}
	video.addEventListener("pointermove", move);
	video.addEventListener("pointerleave", move);
}
