import type { DeviceReply } from "./deviceReply";
import type { Reply } from "./viewerTypes";

type Replies = {
	viewerReply?: (reply: Reply) => void;
	deviceReply?: (reply: DeviceReply | null) => void;
	signalReply?: (event: Record<"ID" | "Kind" | "Data", string>) => void;
};
export const replies: Window & Replies = window;
