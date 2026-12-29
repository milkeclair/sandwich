import type { Services } from "../sessionActions";
import type { Connection, Session } from "../sessionState";
import type { Header, Metrics } from "../sessionTypes";

import { confirmConsent } from "./consentInput";
import { draw } from "./draw";
import { present } from "./present";

const frameLimit = 16_777_216;
const microsecondsPerMs = 1000;

function record(
	counters: Metrics["counters"],
	{
		received,
		started,
		encoding,
	}: { received: number; started: number; encoding?: number },
) {
	counters.received += received;
	counters.frames++;
	counters.decode.add(performance.now() - started);

	if (encoding !== undefined && Number.isFinite(encoding)) {
		counters.encode = encoding / microsecondsPerMs;
	}
}

function renderer(
	connection: Pick<Connection, "current">,
	{
		session,
		video,
		activate,
	}: {
		session: Session;
		video: HTMLCanvasElement;
		activate: Services["activate"];
	},
) {
	const order = { serial: 0, painted: 0 };
	const consent = confirmConsent(connection, { session, video });

	return async (header: Header, bytes: Uint8Array<ArrayBuffer>) => {
		const { generation, screen, count } = header;

		if (
			session.generation !== generation ||
			session.screen !== screen ||
			!!session.consent !== (header.consent === 1)
		) {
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
				session.screen !== screen ||
				!!session.consent !== (header.consent === 1) ||
				number <= order.painted
			) {
				return;
			}

			if (header.consent === 1) {
				order.painted = number;
				drawConsent(video, { bitmap, header });
				consent(header);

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

			if (showBitmap(session, { video, bitmap })) {
				activate(session, { screen, count });
			}
		} finally {
			bitmap.close();
		}
	};
}

function showBitmap(
	session: Pick<Session, "switchStart" | "metrics">,
	{ video, bitmap }: { video: HTMLCanvasElement; bitmap: ImageBitmap },
) {
	return present(
		{ video, session },
		{
			image: bitmap,
			width: bitmap.width,
			height: bitmap.height,
			timing: session.metrics?.counters.draw,
		},
	);
}

function drawConsent(
	video: HTMLCanvasElement,
	{ bitmap, header }: { bitmap: ImageBitmap; header: Header },
) {
	const { width, height } = bitmap;

	if (width !== header.width || height !== header.height) {
		throw Error();
	}

	draw(video, { image: bitmap, width, height });
}

export function pictures(
	connection: Pick<Connection, "current">,
	options: Parameters<typeof renderer>[1],
) {
	const paint = renderer(connection, options);
	const frame: {
		header?: Header;
		bytes?: Uint8Array<ArrayBuffer>;
		offset?: number;
	} = {};

	function begin(header: Header) {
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

	function append(chunk: ArrayBuffer) {
		if (!frame.bytes || !frame.header || frame.offset === undefined) {
			throw Error();
		}

		frame.bytes.set(new Uint8Array(chunk), frame.offset);
		frame.offset += chunk.byteLength;

		if (frame.offset === frame.bytes.length) {
			return paint(frame.header, frame.bytes);
		}
	}

	return { begin, append };
}
