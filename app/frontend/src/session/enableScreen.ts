import { requests } from "../copyRequests";
import { arrive } from "../monitor/arrive";
import { recordSwitch } from "../monitor/recordSwitch";
import { showTabs } from "../monitor/showTabs";
import type { Services } from "../sessionActions";
import type { Session } from "../sessionState";
import type { Bridge } from "../sessionTypes";
import { enableInput } from "./enableInput";
import { query } from "./query";
import { showPartner } from "./showPartner";
import { statusText } from "./status";

type ShowControlsOptions = {
	monitor: Services["monitor"];
	fps: Services["fps"];
	screen: number;
	count: number;
};

type EnableScreenOptions = Readonly<
	Pick<
		Services,
		"finish" | "fps" | "monitor" | "restore" | "tray" | "updateStats" | "video"
	> & {
		bridge?: Bridge;
	}
>;

function showControls(
	session: Pick<
		Session,
		| "active"
		| "device"
		| "email"
		| "enabled"
		| "inputSince"
		| "preloads"
		| "switchStart"
	>,
	{ monitor, fps, screen, count }: ShowControlsOptions,
) {
	session.active = true;
	enableInput(session);
	recordSwitch(session);
	showTabs(monitor, { screen, count });
	query("#resolution").disabled = false;
	fps.disabled = false;
}

export function enableScreen({
	bridge,
	video,
	monitor,
	fps,
	tray,
	updateStats,
	restore,
	finish,
}: EnableScreenOptions) {
	return function enable(
		session: Pick<
			Session,
			| "active"
			| "channel"
			| "cursorSync"
			| "embeddedCursor"
			| "device"
			| "email"
			| "enabled"
			| "generation"
			| "inputSince"
			| "preloads"
			| "settings"
			| "switchStart"
			| "timer"
		>,
		{ screen, count }: { screen: number; count: number },
	) {
		if (session.channel?.readyState !== "open") {
			return;
		}

		try {
			session.channel.send(
				JSON.stringify({
					kind: "shown",
					cursorSync: session.cursorSync || undefined,
					sync: requests.desktop || window.sandwichAndroid ? true : undefined,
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
		showVideo(video, session.embeddedCursor);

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

function showVideo(video: HTMLCanvasElement, hasCursor?: boolean) {
	if (hasCursor) {
		video.dataset.synced = "true";
		video.style.cursor = "none";
		document.getElementById("touchCursor")?.setAttribute("hidden", "");
	}

	video.hidden = query("#tools").hidden = false;
	query("#size").textContent = `${video.width} × ${video.height}`;
	statusText("操作中");
	video.focus();
	video.dispatchEvent(new Event("inputchange"));
}
