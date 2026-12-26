import { arrive } from "../monitor/arrive";
import { recordSwitch } from "../monitor/recordSwitch";
import { showTabs } from "../monitor/showTabs";
import { enableInput } from "./enableInput";
import { query } from "./query";
import { showPartner } from "./showPartner";
import { statusText } from "./status";

function showControls(session, { monitor, fps, screen, count }) {
	session.active = true;
	enableInput(session);
	recordSwitch(session);
	showTabs(monitor, { screen, count });
	query("#resolution").disabled = false;
	fps.disabled = false;
}

function enableScreen({
	bridge,
	video,
	monitor,
	fps,
	tray,
	updateStats,
	restore,
	finish,
}) {
	return function enable(session, { screen, count }) {
		if (session.channel.readyState !== "open") {
			return;
		}

		try {
			session.channel.send(
				JSON.stringify({
					kind: "shown",
					screen,
					generation: session.generation,
				}),
			);
		} catch {
			return finish("操作経路が切断されました。");
		}

		if (!session.active) {
			showPartner(session);
		}

		showControls(session, { monitor, fps, screen, count });
		tray("viewing");
		updateStats(session);
		clearTimeout(session.timer);
		showVideo(video);
		try {
			arrive(session, { video, bridge });
		} catch {
			return finish("操作経路が切断されました。");
		}

		if (session.settings) {
			const settings = session.settings;
			session.settings = undefined;
			restore(session, settings);
		}
	};
}

export function activation(connection, options) {
	const enable = enableScreen(options);
	const { request, finish } = options;
	async function register(session, target) {
		session.registering = true;
		const generation = session.generation;

		try {
			const result = await request("register", {
				device: session.device,
				exchange: {
					local: session.nonce,
				},
			});

			if (session !== connection.current) {
				return;
			}

			session.settings = result?.video;
		} catch {
			if (session === connection.current) {
				finish("端末を登録できません。");
			}

			return;
		}

		session.registered = true;
		session.registering = false;

		if (session.generation === generation && session.screen === target.screen) {
			enable(session, target);
		}
	}

	return function activate(session, target) {
		if (
			session.enabled ||
			session.registering ||
			session.channel.readyState !== "open"
		) {
			return;
		}

		if (session.registered) {
			enable(session, target);
		} else {
			void register(session, target);
		}
	};
}

function showVideo(video) {
	video.hidden = query("#tools").hidden = false;
	query("#size").textContent = `${video.width} × ${video.height}`;
	statusText("操作中");
	video.focus();
}
