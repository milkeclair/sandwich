import type { State } from "./connection";
import { parentNonce } from "./parentNonce";
import { recoveryOffer } from "./recoveryOffer";
import type { Channel } from "./registration";

export async function validateHandoff(
	registry: Channel["registry"],
	{
		session,
		peer,
		next,
		signal,
	}: {
		session: State;
		peer: State;
		next: State["phase"]["stage"];
		signal: object;
	},
) {
	const mode = next === "offered" ? recoveryOffer(signal) : undefined;

	if (!session.endpoint.handoff) {
		if (next === "offered") {
			session.features.rdp = peer.features.rdp = mode === "a=sandwich-rdp";
		}

		return true;
	}

	if (mode) {
		return false;
	}

	const parent = await parentNonce(registry, {
		target: session.endpoint.target,
		role: session.endpoint.role,
		key: session.auth.device?.key,
		generation: session.auth.generation,
	});

	return (
		!!parent &&
		parent === session.auth.parentNonce &&
		parent === peer.auth.parentNonce
	);
}
