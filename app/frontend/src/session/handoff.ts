import { playback } from "../audio";
import type { Services } from "../sessionActions";
import type { Connection } from "../sessionState";
import type { Bridge, Resume } from "../sessionTypes";
import { query } from "./query";

type HandoffControls = Pick<Services, "connect">;

function take() {
	const handoff = window.sandwichHandoff;
	delete window.sandwichHandoff;

	return handoff;
}

function tray(bridge?: Bridge) {
	return (mode: string) => {
		if (mode === "viewing") {
			bridge?.postMessage("sandwich:handoff:ready");
		} else if (mode === "idle") {
			bridge?.postMessage("sandwich:handoff:ended");
		}
	};
}

function bind(
	connection: Pick<Connection, "sound">,
	{ handoff, connect }: HandoffControls & { handoff: Resume },
) {
	connection.sound = playback(query("#sound"));
	connect("viewer", { id: handoff.device.id, resume: handoff });
}

export const handoffWindow = { take, tray, bind };
