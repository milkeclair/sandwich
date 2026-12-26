import { cleanup } from "@testing-library/react";
import { afterEach, vi } from "vitest";
import { replies } from "../replies";

declare global {
	interface Window {
		startListening?: (mode?: "attach" | "verify") => void;
	}
}
export const updates: Window & {
	scheduleUpdate?: (hasRestarted: boolean, hasAccess?: boolean) => void;
	prepareUpdate?: () => void;
	finishUpdate?: (failure?: string) => void;
	updateReply?: (reply: Record<string, string>) => void;
} = window;
afterEach(() => {
	cleanup();
	vi.useRealTimers();
	delete window.startListening;
	delete replies.signalReply;
	delete replies.deviceReply;
	delete updates.scheduleUpdate;
	delete updates.prepareUpdate;
	delete updates.finishUpdate;
	delete updates.updateReply;
	vi.restoreAllMocks();
	vi.unstubAllGlobals();
});
