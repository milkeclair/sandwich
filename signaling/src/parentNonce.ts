import type { State } from "./connection";
import type { Channel } from "./registration";

type Participant = {
	target: string;
	role: State["endpoint"]["role"];
	key?: string;
	generation?: string;
};

export async function parentNonce(
	registry: Channel["registry"],
	{ target, role, key, generation }: Participant,
) {
	if (!key || !generation) {
		return null;
	}

	return registry(target).handoff({ role, key, generation });
}
