import type { Paint, Services } from "../sessionActions";
import type { Connection, Session } from "../sessionState";
import type { Header, Metrics } from "../sessionTypes";

import { present } from "./present";

type MatchesOptions = {
	header: Partial<Header> | undefined;
	index: number;
	width: number;
	height: number;
};
type PainterOptions = {
	session: Session;
	video: HTMLCanvasElement;
	index: number;
	track: MediaStreamTrack;
	activate: Services["activate"];
};

const milliseconds = 1000;

function record(
	metrics: Pick<Metrics, "counters" | "source" | "present">,
	{
		header,
		meta,
		trackId,
	}: {
		header: Partial<Header>;
		meta?: VideoFrameCallbackMetadata | undefined;
		trackId: string;
	},
) {
	metrics.counters.frames++;
	metrics.source.track = trackId;
	metrics.counters.encode =
		header.encode === undefined || header.encode < 0
			? undefined
			: header.encode / milliseconds;

	if (meta) {
		metrics.present(meta.presentedFrames);
		metrics.counters.decode.add((meta.processingDuration ?? 0) * milliseconds);
	}
}

function matches(
	session: Pick<Session, "generation" | "screen">,
	{ header, index, width, height }: MatchesOptions,
) {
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
	connection: Pick<Connection, "current">,
	{ session, video, index, track, activate }: PainterOptions,
) {
	return (
		image: CanvasImageSource,
		{ width, height, meta }: Parameters<Paint>[1],
	) => {
		if (
			session !== connection.current ||
			session.suspended ||
			session.consent ||
			(session.switchStart !== undefined && track.muted) ||
			!width ||
			!height
		) {
			return;
		}

		const header = session.header;

		if (
			!header ||
			header.count === undefined ||
			!matches(session, { header, index, width, height })
		) {
			return;
		}

		const drawn = present(
			{ video, session },
			{
				image,
				width,
				height,
				timing: session.metrics?.counters.draw,
			},
		);

		if (!drawn) {
			return;
		}

		if (session.rendering) {
			session.rendering.count++;
		}

		session.lastDrawn = performance.now();
		session.lastRefresh = undefined;

		if (session.metrics) {
			record(session.metrics, { header, meta, trackId: track.id });
		}

		activate(session, { screen: index, count: header.count });
	};
}
