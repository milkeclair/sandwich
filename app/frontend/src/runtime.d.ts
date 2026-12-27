type FrameProcessor = new (init: {
	track: MediaStreamTrack;
	maxBufferSize: number;
}) => { readable: ReadableStream<VideoFrame> };

import type { Bridge, DesktopEvent, Resume } from "./sessionTypes";

declare global {
	interface Window
		extends Partial<Record<"MediaStreamTrackProcessor", FrameProcessor>> {
		sandwichAndroid?: Bridge;
		sandwichHandoff?: Resume & { wait?: boolean };
		startSandwichHandoff?: () => void;
		chrome?: { webview?: Bridge };
		webkit?: { messageHandlers?: { external?: Bridge } };
		scheduleUpdate?: (hasRestarted: boolean, hasAccess?: boolean) => void;
		prepareUpdate?: () => void;
		finishUpdate?: (failure?: string) => void;
		updateReply?: (reply: Record<string, string>) => void;
		endpointReply?: (url: string, saved: boolean | null) => void;
		logoutReply?: (isLoggedOut: boolean, isSaved: boolean) => void;
		listeningError?: (isStopping: boolean) => void;
		desktopReply?: (event: DesktopEvent) => void;
		sandwichPulse?: () => void;
	}
}
