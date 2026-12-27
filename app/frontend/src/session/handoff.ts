import { playback } from "../audio";
import type { Services } from "../sessionActions";
import type { Connection } from "../sessionState";
import type { Bridge, Resume } from "../sessionTypes";
import { prepareHandoff } from "./prepareHandoff";
import { query } from "./query";

type Handoff = Resume & { wait?: boolean };
type HandoffControls = Pick<Services, "bridge" | "connect" | "request">;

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
	{ handoff, ...controls }: HandoffControls & { handoff: Handoff },
) {
	connection.sound = playback(query("#sound"));
	void prepareHandoff(handoff, controls);
}

export const handoffWindow = { take, tray, bind };
