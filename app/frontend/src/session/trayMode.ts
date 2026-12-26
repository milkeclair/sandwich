import type { Resume } from "../sessionTypes";

export function trayMode(role: string, resume: Resume | undefined) {
	if (resume) {
		return "resuming";
	}

	return role === "host" ? "starting" : "connecting";
}
