import type { DeviceReply } from "./deviceReply";

type Replies = {
	deviceReply?: (reply: DeviceReply | null) => void;
	signalReply?: (event: Record<"ID" | "Kind" | "Data", string>) => void;
};
export const replies: Window & Replies = window;
