import { cancelPreview } from "../monitor/cancelPreview";
import type { Services } from "../sessionActions";
import type { Connection, Session } from "../sessionState";
import { clearCursor } from "./clearCursor";

import { showPreview } from "./showPreview";
import { statusText } from "./status";

type SelectorOptions = Readonly<
	Pick<
		Services,
		"finish" | "fps" | "monitor" | "transmit" | "updateStats" | "video"
	> & {
		resolution: HTMLSelectElement;
	}
>;

const switchTimeoutMs = 10000;

function suspend(
	session: Pick<Session, "enabled" | "inside" | "landing">,
	{
		monitor,
		fps,
		resolution,
	}: {
		monitor: Services["monitor"];
		fps: Services["fps"];
		resolution: HTMLSelectElement;
	},
) {
	session.enabled = false;
	session.landing = undefined;
	session.inside = undefined;

	resolution.disabled = fps.disabled = true;

	for (const tab of monitor.children) {
		if (tab instanceof HTMLButtonElement) {
			tab.disabled = true;
		}
	}
}

export function selector(
	connection: Pick<Connection, "current">,
	{
		video,
		transmit,
		updateStats,
		monitor,
		fps,
		resolution,
		finish,
	}: SelectorOptions,
) {
	return function select(screen: number, limit: number) {
		const session = connection.current;

		if (!session?.enabled || session.generation === undefined) {
			return;
		}

		const isSwitching = screen !== session.screen;

		if (isSwitching) {
			session.returnEdge = undefined;
		}

		transmit("reset");
		transmit("select", {
			screen,
			limit,
			fixed: resolution.value !== "auto" || undefined,
		});

		if (session !== connection.current) {
			return;
		}

		if (isSwitching) {
			showPreview(session, { screen, video });
		} else {
			cancelPreview(session);
		}

		clearCursor(video);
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
