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

function record(session, screen) {
	const { source, counters } = session.metrics;
	source.track = `screen-${screen}`;
	counters.frames++;
	counters.received++;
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

	function decoded({ screen, generation, elapsed, replaced }) {
		if (
			session !== connection.current ||
			session.generation !== generation ||
			session.screen !== screen ||
			!session.metrics
		) {
			return;
		}

		const { source, counters } = session.metrics;
		source.track = `screen-${screen}`;
		source.isWebCodecs = true;
		counters.decode.add(elapsed);

		// 描画待ちの最新の1枚は、実際に置き換わるまで破棄に含めない。
		if (replaced) {
			counters.received++;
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
			timing: session.metrics?.counters.draw,
			width: frame.displayWidth,
			height: frame.displayHeight,
			options: { willReadFrequently: true },
		});

		if (session.metrics) {
			record(session, screen);
		}

		activate(session, { screen, count: session.header.count });
	}

	return { audio, decoded, draw };
}
