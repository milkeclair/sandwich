import { journal } from "../journal";
import { createMetrics } from "../performance";
import { append as addSample } from "../samples/append";
import type { Services } from "../sessionActions";
import type { Connection, Session } from "../sessionState";

import { query } from "./query";

type StartOptions = {
	session: Pick<
		Session,
		"metrics" | "header" | "peer" | "preloads" | "stats" | "route"
	>;
	connection: Pick<Connection, "current">;
	video: HTMLCanvasElement;
	output: HTMLElement;
};

const intervalMs = 1000;

function switching(session: Pick<Session, "preloads">) {
	const stats = session.preloads;

	if (!stats) {
		return {};
	}

	return {
		previewRequests: stats.requests,
		previewHits: stats.hits,
		previewBytes: stats.bytes,
		previewMs: stats.previewMs,
		switchMs: stats.inputMs,
	};
}

function summary(session: Pick<Session, "preloads">) {
	const stats = session.preloads;

	if (!stats) {
		return "";
	}

	const elapsed =
		stats.inputMs === undefined ? "—" : `${Math.round(stats.inputMs)}ms`;

	return `\n先読み ${stats.hits}/${stats.requests} 回使用 · ${stats.bytes} B受信 · 入力再開 ${elapsed}`;
}

function start({ session, connection, video, output }: StartOptions) {
	const metrics = createMetrics(session.header?.codec ?? "JPEG");
	const poll = { isReading: false };
	session.metrics = metrics;

	if (!output.hidden) {
		output.textContent = "計測中…";
	}

	session.stats = setInterval(async () => {
		if (poll.isReading) {
			return;
		}

		poll.isReading = true;
		const timeMs = Date.now();
		const { width, height } = video;
		const targetFps = session.header?.fps;
		const text = session.peer?.getStats
			? await metrics
					.read({
						getStats: () =>
							session.peer?.getStats?.() ?? Promise.reject(Error()),
					})
					.catch(() => "未取得")
			: "未取得";
		poll.isReading = false;

		if (session !== connection.current || session.metrics !== metrics) {
			return;
		}

		if (!output.hidden) {
			const route = session.route?.name ?? "判定不能";
			output.textContent = `経路 ${route} ｜ ${text}${summary(session)}`;
		}

		if (journal.isEnabled && metrics.sample) {
			addSample(
				{ ...metrics.sample, ...switching(session), width, height, targetFps },
				timeMs,
			);
		}
	}, intervalMs);
}

export function bindStats(
	connection: Pick<Connection, "current">,
	{
		video,
		transmit,
	}: { video: HTMLCanvasElement; transmit: Services["transmit"] },
) {
	query("#stats").onclick = () => {
		const session = connection.current;

		if (!session?.enabled) {
			return;
		}

		const output = query("#metrics");
		output.hidden = !output.hidden;
		updateStats(session);
		video.focus();
	};
	function updateStats(
		session: Pick<Session, "enabled" | "metrics" | "stats">,
	) {
		const output = query("#metrics");

		if (session.enabled && journal.isEnabled && session.metrics) {
			output.textContent = output.hidden ? "" : "計測中…";

			return;
		}

		const isMeasuring =
			session.enabled && (!output.hidden || journal.isEnabled);

		if (session.enabled && Boolean(session.metrics) !== isMeasuring) {
			transmit("metrics", { enabled: isMeasuring });
		}

		clearInterval(session.stats);
		output.textContent = "";
		session.metrics = undefined;

		if (isMeasuring) {
			start({ session, connection, video, output });
		}
	}

	return updateStats;
}
