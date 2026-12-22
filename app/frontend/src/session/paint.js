const milliseconds = 1000;

function record(metrics, { header, meta, trackId }) {
	metrics.counters.frames++;
	metrics.source.track = trackId;
	metrics.counters.encode =
		header.encode < 0 ? undefined : header.encode / milliseconds;

	if (meta) {
		metrics.present(meta.presentedFrames);

		if (Number.isFinite(meta.processingDuration)) {
			metrics.counters.decoded++;
			metrics.counters.decode += meta.processingDuration * milliseconds;
		}
	}
}

function matches(session, { header, index, width, height }) {
	return (
		header &&
		session.screen === index &&
		header.screen === index &&
		header.generation === session.generation &&
		(header.width === undefined ||
			(header.width === width && header.height === height))
	);
}

export function painter(
	connection,
	{ session, video, index, track, activate },
) {
	return (image, { width, height, meta }) => {
		if (session !== connection.current || !width || !height) {
			return;
		}

		const header = session.header;

		if (!matches(session, { header, index, width, height })) {
			return;
		}

		if (video.width !== width || video.height !== height) {
			video.width = width;
			video.height = height;
		}

		video.getContext("2d").drawImage(image, 0, 0);

		if (session.metrics) {
			record(session.metrics, { header, meta, trackId: track.id });
		}

		activate(session, { screen: index, count: header.count });
	};
}
