const windowSize = 8;

export function variation(samples: Float32Array, edge?: "end") {
	const segment =
		edge === "end"
			? samples.subarray(-windowSize)
			: samples.subarray(0, windowSize);

	const edgeState = { peak: 0, previous: segment[0] };

	for (const sample of segment) {
		edgeState.peak = Math.max(
			edgeState.peak,
			Math.abs(sample - edgeState.previous),
		);
		edgeState.previous = sample;
	}

	return edgeState.peak;
}
