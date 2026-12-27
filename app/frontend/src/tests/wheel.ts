export function wheelEvent(init: WheelEventInit) {
	const event = new WheelEvent("wheel", init);
	Object.defineProperties(event, {
		clientX: { value: init.clientX ?? 0 },
		clientY: { value: init.clientY ?? 0 },
	});

	return event;
}
