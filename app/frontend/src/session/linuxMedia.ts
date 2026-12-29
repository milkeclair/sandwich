import type { Services } from "../sessionActions";
import type { Connection, Session } from "../sessionState";
import type { Display, Header } from "../sessionTypes";

import { present } from "./present";

type DecodedOptions = {
	screen: number;
	generation: number;
	elapsed: number;
	replaced: boolean;
};

const microsecondsPerMs = 1000;

function matches(
	header: Partial<Header> | undefined,
	{
		generation,
		frame,
	}: {
		generation: number;
		frame: CanvasImageSource & { displayWidth: number; displayHeight: number };
	},
) {
	return (
		header?.generation === generation &&
		(header.width === undefined ||
			(header.width === frame.displayWidth &&
				header.height === frame.displayHeight))
	);
}

function record(session: Pick<Session, "header" | "metrics">, screen: number) {
	if (!session.metrics || session.header?.encode === undefined) {
		return;
	}

	const { source, counters } = session.metrics;
	source.track = `screen-${screen}`;
	counters.frames++;
	counters.received++;
	counters.encode =
		session.header.encode < 0
			? undefined
			: session.header.encode / microsecondsPerMs;
}

function observer(
	connection: Pick<Connection, "current">,
	session: Pick<Session, "screen" | "generation" | "metrics">,
) {
	return function decoded({
		screen,
		generation,
		elapsed,
		replaced,
	}: DecodedOptions) {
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
	};
}

export function linuxMedia(
	connection: Pick<Connection, "current" | "sound">,
	{
		session,
		video,
		activate,
	}: {
		session: Session;
		video: Parameters<typeof present>[0]["video"];
		activate: Services["activate"];
	},
) {
	function audio(packet: ArrayBuffer) {
		if (session === connection.current && !session.consent) {
			connection.sound?.play(packet);
		}
	}

	function draw(
		frame: CanvasImageSource & { displayWidth: number; displayHeight: number },
		info: Display,
	) {
		const { screen, generation } = info;

		if (
			session !== connection.current ||
			session.consent ||
			session.generation !== generation ||
			session.screen !== screen ||
			!matches(session.header, { generation, frame })
		) {
			return;
		}

		// WebKitGTK の仮想画面では既定の描画経路で復号後の待ちが増える。
		const drawn = present(
			{ video, session },
			{
				image: frame,
				timing: session.metrics?.counters.draw,
				width: frame.displayWidth,
				height: frame.displayHeight,
				options: { willReadFrequently: true },
			},
		);

		if (!drawn) {
			return;
		}

		if (session.metrics) {
			record(session, screen);
		}

		if (session.header?.count !== undefined) {
			activate(session, { screen, count: session.header.count });
		}
	}

	return { audio, decoded: observer(connection, session), draw };
}
