export function cancelMove(session: {
	generation?: number;
	frame?: number;
	motion?: PointerEvent;
}) {
	if (session.frame === undefined) {
		return;
	}

	cancelAnimationFrame(session.frame);
	session.frame = undefined;
	session.motion = undefined;
}
