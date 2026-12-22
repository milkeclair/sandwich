import { draw as paint } from "./draw";

const microsecondsPerMs = 1000;

function matches(header, { generation, frame }) {
	return (
		header?.generation === generation &&
		(header.width === undefined ||
			(header.width === frame.displayWidth &&
				header.height === frame.displayHeight))
	);
}

function record(session, { screen, elapsed, received }) {
	const { source, counters } = session.metrics;
	source.track = `screen-${screen}`;
	counters.frames++;
	counters.received += received;
	counters.decoded++;
	counters.decode += elapsed;
	counters.encode =
		session.header.encode < 0
			? undefined
			: session.header.encode / microsecondsPerMs;
}

export function linuxMedia(connection, { session, video, activate }) {
	function audio(packet) {
		if (session === connection.current) {
			connection.sound?.play(packet);
		}
	}

	function draw(frame, info) {
		const { screen, generation } = info;

		if (
			session !== connection.current ||
			session.generation !== generation ||
			session.screen !== screen ||
			!matches(session.header, { generation, frame })
		) {
			return;
		}

		// WebKitGTK の仮想画面では既定の描画経路で復号後の待ちが増える。
		paint(video, {
			image: frame,
			width: frame.displayWidth,
			height: frame.displayHeight,
			options: { willReadFrequently: true },
		});

		if (session.metrics) {
			record(session, info);
		}

		activate(session, { screen, count: session.header.count });
	}

	return { audio, draw };
}
