import { journal } from "../journal";
import { createMetrics } from "../performance";
import { append as addSample } from "../samples/append";
import { query } from "./query";

const intervalMs = 1000;

function switching(session) {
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

function summary(session) {
	const stats = session.preloads;

	if (!stats) {
		return "";
	}

	const elapsed =
		stats.inputMs === undefined ? "—" : `${Math.round(stats.inputMs)}ms`;

	return `\n先読み ${stats.hits}/${stats.requests} 回使用 · ${stats.bytes} B受信 · 入力再開 ${elapsed}`;
}

function start({ session, connection, video, output }) {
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
		const text = await metrics.read(session.peer).catch(() => "未取得");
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

export function bindStats(connection, { video, transmit }) {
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
	function updateStats(session) {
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
