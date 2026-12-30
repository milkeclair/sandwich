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
		scheduleUpdate?: (hasRestarted: boolean) => void;
		prepareUpdate?: () => void;
		finishUpdate?: (failure?: string) => void;
		updateReply?: (reply: Record<string, string>) => void;
		endpointReply?: (url: string, saved: boolean | null) => void;
		logoutReply?: (isLoggedOut: boolean, isSaved: boolean) => void;
		listeningError?: (isStopping: boolean) => void;
		desktopReply?: (event: DesktopEvent) => void;
		sandwichMouse?: (isConnected: boolean) => void;
		sandwichButton?: (code: "left" | "right", isDown: boolean) => void;
		sandwichWheel?: (delta: number) => void;
		sandwichMotion?: (x: number, y: number) => void;
		sandwichLock?: (status: "locked" | "released" | "failed") => void;
		sandwichIme?: (code: "IMEOn" | "IMEOff") => void;
		sandwichKeep?: (id: string, action: "pulse" | "stop" | "ended") => void;
		sandwichPulse?: () => void;
	}
}
