const gatheringTimeoutMs = 5000;

export function gather(peer: RTCPeerConnection) {
	return new Promise<void>((resolve) => {
		const timer = setTimeout(resolve, gatheringTimeoutMs);
		peer.onicegatheringstatechange = () => {
			if (peer.iceGatheringState === "complete") {
				clearTimeout(timer);
				resolve();
			}
		};
	});
}
