const payload = "data" satisfies keyof EncodedVideoChunkInit;

export function chunk(
	bytes: Uint8Array<ArrayBuffer>,
	{ key, timestamp }: { key: boolean; timestamp: number },
) {
	return new EncodedVideoChunk({
		type: key ? "key" : "delta",
		timestamp,
		[payload]: bytes,
	});
}
