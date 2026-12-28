export function recoveryOffer(signal: object) {
	if (!("sdp" in signal) || typeof signal.sdp !== "string") {
		return;
	}

	const lines = signal.sdp.split(/\r?\n/);

	return lines.find(
		(line) =>
			line === "a=sandwich-rdp" ||
			line === "a=sandwich-vnc" ||
			line === "a=sandwich-signin",
	);
}
