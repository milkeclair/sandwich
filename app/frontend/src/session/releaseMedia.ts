import type { Session } from "../sessionState";

export function releaseMedia(
	session: Pick<Session, "players" | "readers" | "stopConsent">,
) {
	session.stopConsent?.();

	for (const reader of session.readers?.values() ?? []) {
		reader.cancel().catch(() => {});
	}

	for (const player of session.players?.values() ?? []) {
		player.pause();
		player.srcObject = null;
	}
}
