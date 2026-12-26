export function sendPreview(session, { kind, item }) {
	const wire = session.channel;

	if (wire?.readyState !== "open" || wire.bufferedAmount > 0) {
		return false;
	}

	try {
		wire.send(
			JSON.stringify({
				kind,
				screen: item.screen,
				generation: item.generation,
				previewId: item.id,
			}),
		);

		return true;
	} catch {
		return false;
	}
}
