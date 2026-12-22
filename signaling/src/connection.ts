import type { Stage } from "./negotiation";

type Device = { id: string; key: string };
export type State = {
	role: "host" | "viewer";
	target: string;
	stage: Stage;
	email: string;
	origin: string;
	nonce: string;
	expires: number;
	partner?: string;
	session?: string;
	generation?: string;
	permission?: string;
	receiverKey?: string;
	device?: Device;
	lease?: boolean;
	viewerRevocation?: boolean;
};
export function readSession(ws: WebSocket): State {
	return ws.deserializeAttachment();
}
