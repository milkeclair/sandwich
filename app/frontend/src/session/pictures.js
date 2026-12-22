const frameLimit = 16_777_216;
const microsecondsPerMs = 1000;

function record(counters, { received, started, encoding }) {
	counters.received += received;
	counters.frames++;
	counters.decoded++;
	counters.decode += performance.now() - started;

	if (Number.isFinite(encoding)) {
		counters.encode = encoding / microsecondsPerMs;
	}
}

function draw(video, bitmap) {
	if (video.width !== bitmap.width || video.height !== bitmap.height) {
		video.width = bitmap.width;
		video.height = bitmap.height;
	}

	video.getContext("2d").drawImage(bitmap, 0, 0);
}

function renderer(connection, { session, video, activate }) {
	const order = { serial: 0, painted: 0 };

	return async (header, bytes) => {
		const { generation, screen, count } = header;

		if (session.generation !== generation || session.screen !== screen) {
			return;
		}

		const number = ++order.serial;
		const started = performance.now();
		const bitmap = await createImageBitmap(
			new Blob([bytes], { type: "image/jpeg" }),
		);
		try {
			if (
				connection.current !== session ||
				session.generation !== generation ||
				number <= order.painted
			) {
				return;
			}

			if (session.metrics) {
				record(session.metrics.counters, {
					received: number - order.painted,
					started,
					encoding: header.encode,
				});
			}

			order.painted = number;
			draw(video, bitmap);
			activate(session, { screen, count });
		} finally {
			bitmap.close();
		}
	};
}

export function pictures(connection, options) {
	const paint = renderer(connection, options);
	const frame = {};

	function begin(header) {
		if (
			!Number.isInteger(header.size) ||
			header.size < 1 ||
			header.size > frameLimit
		) {
			throw Error();
		}

		frame.header = header;
		frame.bytes = new Uint8Array(header.size);
		frame.offset = 0;
	}

	function append(chunk) {
		frame.bytes.set(new Uint8Array(chunk), frame.offset);
		frame.offset += chunk.byteLength;

		if (frame.offset === frame.bytes.length) {
			return paint(frame.header, frame.bytes);
		}
	}

	return { begin, append };
}
