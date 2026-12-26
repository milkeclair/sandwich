import { vi } from "vitest";

export function track(index: number) {
	vi.stubGlobal("MediaStreamTrack", function Track() {});
	vi.stubGlobal("MediaStream", function Stream() {});
	const video = Object.assign(new MediaStreamTrack(), {
		kind: "video",
		id: "track",
	});
	const stream = Object.assign(new MediaStream(), { id: `desktop-${index}` });

	return { track: video, streams: [stream] };
}
