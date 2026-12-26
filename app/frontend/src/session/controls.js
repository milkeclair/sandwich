import { bindEdges } from "../monitor/bindEdges";
import { bindPreview } from "../monitor/bindPreview";
import { cancelPreview } from "../monitor/cancelPreview";
import { query } from "./query";
import { showPreview } from "./showPreview";
import { bindStats } from "./stats";
import { statusText } from "./status";
import { bindViewport } from "./viewport";

const switchTimeoutMs = 10000;

export function bindControls(connection, options) {
	const scale = bindViewport(connection, options);
	const updateStats = bindStats(connection, options);
	const resolution = query("#resolution");
	const select = selector(connection, { ...options, updateStats, resolution });
	const { fps, transmit } = options;

	bindSettings(connection, { ...options, select, resolution });
	const restore = restoration({ fps, transmit, resolution, select });

	return { scale, updateStats, adapt: adaptation(resolution, select), restore };
}

function restoration({ fps, transmit, resolution, select }) {
	return function restore(session, settings) {
		if (session.header?.limit === undefined) {
			return;
		}

		resolution.value = settings.resolution;
		fps.value = String(settings.fps);

		if (settings.fps !== session.header.fps) {
			transmit("rate", { fps: settings.fps });
		}

		if (
			settings.resolution !== "auto" &&
			Number(settings.resolution) !== session.header.limit
		) {
			select(session.screen, Number(settings.resolution));
		}
	};
}

function bindSettings(
	connection,
	{ video, fps, monitor, transmit, request, resolution, select, macCursor },
) {
	function save(session) {
		const settings = { resolution: resolution.value, fps: Number(fps.value) };
		request("video", {
			device: session.device,
			exchange: { local: session.nonce },
			video: settings,
		}).catch(() => {
			if (connection.current === session) {
				statusText("映像設定を保存できませんでした。");
			}
		});
	}
	fps.onchange = () => {
		if (!connection.current?.enabled) {
			return;
		}

		save(connection.current);
		cancelPreview(connection.current);
		transmit("rate", { fps: Number(fps.value) });
		video.focus({ preventScroll: true });
	};

	function choose(index) {
		select(index, resolution.value === "auto" ? 0 : Number(resolution.value));
	}
	bindEdges(connection, { video, choose, macCursor });
	bindPreview(connection, { monitor, video, choose });
	resolution.onchange = () => {
		const session = connection.current;

		if (!session?.enabled) {
			return;
		}

		save(session);
		const limit =
			resolution.value === "auto"
				? session.header.limit
				: Number(resolution.value);

		if (limit === session.header.limit) {
			return video.focus();
		}

		select(session.screen, limit);
	};
}

function adaptation(resolution, select) {
	return function adapt(session, header) {
		if (
			session.drag ||
			session.keys?.size ||
			!session.enabled ||
			resolution.value !== "auto" ||
			header.suggested === header.limit
		) {
			return;
		}

		if (
			!Number.isInteger(header.suggested) ||
			!Array.from(resolution.options).some(
				(option) => option.value === String(header.suggested),
			)
		) {
			return;
		}

		select(session.screen, header.suggested);
	};
}

function suspend(session, { monitor, fps, resolution }) {
	session.enabled = false;
	session.landing = undefined;
	session.inside = undefined;
	query("#size").textContent = "";
	resolution.disabled = fps.disabled = true;

	for (const tab of monitor.children) {
		tab.disabled = true;
	}
}

function selector(
	connection,
	{ video, transmit, updateStats, monitor, fps, resolution, finish },
) {
	return function select(screen, limit) {
		const session = connection.current;

		if (!session?.enabled) {
			return;
		}

		const isSwitching = screen !== session.screen;

		if (isSwitching) {
			session.returnEdge = undefined;
			video.parentElement.scrollTo(0, 0);
		}

		transmit("reset");
		transmit("select", { screen, limit });

		if (session !== connection.current) {
			return;
		}

		if (isSwitching) {
			showPreview(session, { screen, video });
		} else {
			cancelPreview(session);
		}

		suspend(session, { monitor, fps, resolution });
		updateStats(session);
		session.generation++;
		session.screen = screen;
		statusText(
			isSwitching ? "モニターを切り替えています…" : "解像度を変更しています…",
		);
		session.timer = setTimeout(() => {
			if (session === connection.current) {
				finish("切り替えがタイムアウトしました。");
			}
		}, switchTimeoutMs);
	};
}
