import type { DeviceReply } from "./deviceReply";
import type { Reply } from "./viewerTypes";

type Replies = {
	textReply?: (nonce: string, value: string) => void;
	copyReply?: (seq: number, isSuccessful: boolean) => void;
	saveReply?: (result: "saved" | "cancelled" | "failed") => void;
	endpointReply?: (url: string, saved: boolean | null) => void;
	viewerReply?: (reply: Reply) => void;
	deviceReply?: (reply: DeviceReply | null) => void;
	signalReply?: (event: Record<"ID" | "Kind" | "Data", string>) => void;
};
export const replies: typeof globalThis & Replies = globalThis;
