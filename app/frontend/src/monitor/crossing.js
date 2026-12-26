const margin = 8;
const returnDistance = 24;

function unlock(session, { x, y, box }) {
	const guard = session.returnEdge;

	if (!guard) {
		return;
	}

	const distance = {
		left: x,
		right: box.width - x,
		top: y,
		bottom: box.height - y,
	};

	if (distance[guard.side] >= returnDistance) {
		guard.moved = true;
	}

	if (guard.moved && performance.now() >= guard.until) {
		session.returnEdge = undefined;
	}
}

function direction({ x, y }, { box, previous }) {
	if (x <= margin && x < previous.x) {
		return "left";
	}

	if (x >= box.width - margin && x > previous.x) {
		return "right";
	}

	if (y <= margin && y < previous.y) {
		return "top";
	}

	if (y >= box.height - margin && y > previous.y) {
		return "bottom";
	}

	return null;
}

function adjacent(edge, { side, ratio, session }) {
	const { screen, span, offset, length } = edge;

	if (
		edge.side !== side ||
		screen === session.screen ||
		!Number.isInteger(screen) ||
		screen < 0 ||
		screen >= session.count
	) {
		return;
	}

	if (
		![span, offset, length].every(Number.isSafeInteger) ||
		span <= 0 ||
		length <= 0
	) {
		return;
	}

	const distance = Math.min(span - 1, Math.floor(ratio * span)) - offset;

	if (distance < 0 || distance >= length) {
		return;
	}

	const along = distance / Math.max(1, length - 1);

	switch (side) {
		case "left":
			return { screen, x: 1, y: along };
		case "right":
			return { screen, x: 0, y: along };
		case "top":
			return { screen, x: along, y: 1 };
		case "bottom":
			return { screen, x: along, y: 0 };
	}
}

export function crossing(session, { box, event }) {
	const x = event.clientX - box.left;
	const y = event.clientY - box.top;

	if (x < 0 || y < 0 || x > box.width || y > box.height) {
		session.inside = undefined;

		return;
	}

	unlock(session, { x, y, box });
	const previous = session.inside;
	const interior =
		x > margin &&
		y > margin &&
		x < box.width - margin &&
		y < box.height - margin;

	if (interior) {
		session.inside = { x, y };

		return;
	}

	if (!previous) {
		return;
	}

	const side = direction({ x, y }, { box, previous });

	if (!side || session.returnEdge?.side === side) {
		return;
	}

	return destination(session, { side, x, y, box });
}

function destination(session, { side, x, y, box }) {
	const horizontal = side === "left" || side === "right";
	const ratio = horizontal ? y / box.height : x / box.width;

	if (ratio < 0 || ratio > 1 || !Number.isFinite(ratio)) {
		return;
	}

	for (const edge of session.edges) {
		const target = edge && adjacent(edge, { side, ratio, session });

		if (target) {
			return { ...target, side };
		}
	}
}
