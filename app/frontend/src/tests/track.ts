import { vi } from "vitest";

export function track(index: number) {
	vi.stubGlobal("MediaStreamTrack", function Track() {});
	const video = Object.assign(new MediaStreamTrack(), {
		kind: "video",
		id: "track",
	});
	const stream = new MediaStream();
	Object.defineProperty(stream, "id", { value: `desktop-${index}` });

	return { track: video, streams: [stream] };
}
