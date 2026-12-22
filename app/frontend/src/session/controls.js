import { recording } from "../Diagnostics";
import { createMetrics } from "../performance";
import { append as addSample } from "../samples/append";
import { query } from "./query";
import { statusText } from "./status";

export function bindControls(
	state,
	{ video, zoom, fps, monitor, transmit, finish, request },
) {
	const tools = query("#tools");
	tools.ontoggle = () => {
		if (!tools.open && !video.hidden) {
			video.focus({ preventScroll: true });
		}
	};
	function scale() {
		const fit = zoom.value === "100";
		video.style.setProperty("--zoom", fit ? "" : zoom.value + "%");
		video.style.setProperty("--height", fit ? "" : "auto");
		video.parentElement.scrollTo(0, 0);
	}
	zoom.onchange = () => {
		transmit("reset");
		scale();
		video.focus({ preventScroll: true });
	};
	query("#stats").onclick = () => {
		const session = state.current;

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

		if (session.enabled && recording() && session.metrics) {
			output.textContent = output.hidden ? "" : "計測中…";

			return;
		}

		const measuring = session.enabled && (!output.hidden || recording());

		if (session.enabled && Boolean(session.metrics) !== measuring) {
			transmit("metrics", { enabled: measuring });
		}

		clearInterval(session.stats);
		output.textContent = "";
		session.metrics = undefined;

		if (measuring) {
			const metrics = createMetrics(session.header?.codec ?? "JPEG");
			session.metrics = metrics;

			if (!output.hidden) {
				output.textContent = "計測中…";
			}

			let reading = false;
			session.stats = setInterval(async () => {
				if (reading) {
					return;
				}

				reading = true;
				const text = await metrics.read(session.peer).catch(() => "未取得");
				reading = false;

				if (session !== state.current || session.metrics !== metrics) {
					return;
				}

				if (!output.hidden) {
					output.textContent = text;
				}

				if (recording() && metrics.sample) {
					addSample({
						...metrics.sample,
						width: video.width,
						height: video.height,
						targetFps: session.header?.fps,
					});
				}
			}, 1000);
		}
	}
	query("#full").onclick = async () => {
		try {
			if (document.fullscreenElement) {
				await document.exitFullscreen();
			} else {
				await query("#stage").requestFullscreen();
			}
		} catch {
			statusText("全画面表示に対応していません。");
		}
		video.focus();
	};
	document.addEventListener("visibilitychange", () => {
		if (!window.sandwichAndroid || !state.current) {
			return;
		}

		if (state.current.login) {
			if (!document.hidden && state.current.challenge) {
				const challenge = state.current.challenge;
				delete state.current.challenge;
				state.current.ws.onmessage(challenge);
			}

			return;
		}

		if (document.hidden && state.current.role === "viewer") {
			transmit("reset");
			finish("バックグラウンドに移動したため切断しました。");
		}
	});
	window.addEventListener("pagehide", () =>
		finish("接続を終了しました。", { pause: true }),
	);
	function restore(session, settings) {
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
	}

	function save(session) {
		const settings = { resolution: resolution.value, fps: Number(fps.value) };
		request(
			"video",
			session.device,
			undefined,
			undefined,
			{ local: session.nonce },
			settings,
		).catch(() => {
			if (state.current === session) {
				statusText("映像設定を保存できませんでした。");
			}
		});
	}
	fps.onchange = () => {
		if (!state.current?.enabled) {
			return;
		}

		save(state.current);
		transmit("rate", { fps: Number(fps.value) });
		video.focus({ preventScroll: true });
	};
	const resolution = query("#resolution");
	monitor.onchange = () =>
		select(
			Number(monitor.value),
			resolution.value === "auto" ? 0 : Number(resolution.value),
		);
	resolution.onchange = () => {
		const session = state.current;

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
	function adapt(session, header) {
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
	}

	function select(screen, limit) {
		const session = state.current;

		if (!session?.enabled) {
			return;
		}

		const switching = screen !== session.screen;

		if (switching) {
			video.parentElement.scrollTo(0, 0);
		}

		transmit("reset");
		transmit("select", { screen, limit });

		if (session !== state.current) {
			return;
		}

		session.enabled = false;
		updateStats(session);
		query("#size").textContent = "";
		resolution.disabled = true;
		monitor.disabled = true;
		fps.disabled = true;
		session.generation++;
		session.screen = screen;
		statusText(
			switching ? "モニターを切り替えています…" : "解像度を変更しています…",
		);
		session.timer = setTimeout(() => {
			if (session === state.current) {
				finish("切り替えがタイムアウトしました。");
			}
		}, 10000);
	}

	return { scale, updateStats, adapt, restore };
}
