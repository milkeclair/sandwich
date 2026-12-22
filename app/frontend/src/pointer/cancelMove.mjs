export function cancelMove(session) {
	if (session.frame === undefined) {
		return;
	}

	cancelAnimationFrame(session.frame);
	session.frame = undefined;
	session.motion = undefined;
}
