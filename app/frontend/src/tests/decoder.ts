import { vi } from "vitest";

const delayMs = 2;
function decodeVideo({
	output,
}: {
	output: (frame: Pick<VideoFrame, "timestamp" | "close">) => void;
}) {
	return {
		configure: vi.fn(),
		close: vi.fn(),
		decode({ timestamp }: EncodedVideoChunk) {
			setTimeout(() => output({ timestamp, close: vi.fn() }), delayMs);
		},
	};
}

export function decoder() {
	vi.stubGlobal(
		"EncodedVideoChunk",
		function chunk({ timestamp }: EncodedVideoChunkInit) {
			return { timestamp };
		},
	);
	vi.stubGlobal("VideoDecoder", decodeVideo);

	return delayMs;
}
