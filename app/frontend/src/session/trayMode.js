export function trayMode(role, resume) {
	if (resume) {
		return "resuming";
	}

	return role === "host" ? "starting" : "connecting";
}
