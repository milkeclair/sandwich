import { cancelMove } from "../pointer/cancelMove";
import type { Services } from "../sessionActions";
import type { Connection, Session } from "../sessionState";
import { enableInput } from "./enableInput";
import { query } from "./query";
import { showPartner } from "./showPartner";
import { statusText } from "./status";

export function showDesktop(
	connection: Pick<Connection, "current">,
	{
		session,
		video,
		post,
		tray,
	}: {
		session: Session;
		video: HTMLCanvasElement;
		post: (event: object) => void;
		tray: Services["tray"];
	},
) {
	const physical = session.protocol === "physical-signin";

	return (generation: number) => {
		if (session !== connection.current) {
			return;
		}

		cancelMove(session);
		session.keys?.clear();
		session.drag = session.wheel = undefined;
		session.generation = generation;
		post({ kind: "shown", generation });
		session.active = true;

		if (!physical) {
			enableInput(session);
		}

		clearTimeout(session.timer);
		video.dispatchEvent(new Event("inputchange"));
		query("#monitor").hidden = query("#stats").hidden = true;
		query("#size").textContent = `${video.width} × ${video.height}`;
		video.hidden = query("#tools").hidden = false;
		showPartner(session);
		tray("viewing");
		statusText(
			physical
				? "Windows のサインイン画面を操作中"
				: `${session.system}を操作中`,
		);
		video.focus();
	};
}
