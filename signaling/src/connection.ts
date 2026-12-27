import type { Stage } from "./negotiation";

type Device = { id: string; key: string };
type Phase = {
	stage: Stage;
	nonce: string;
	expires: number;
	partner?: string;
	session?: string;
};
type Endpoint = {
	role: "host" | "viewer";
	target: string;
	email: string;
	origin: string;
	handoff?: boolean;
};

type Authorization = {
	generation?: string;
	permission?: string;
	receiverKey?: string;
	parentNonce?: string;
	device?: Device;
};

export type State = {
	endpoint: Endpoint;
	phase: Phase;
	auth: Authorization;
	features: { lease?: boolean; rdp?: boolean; viewerRevocation?: boolean };
};
export function readSession(ws: WebSocket): State {
	const raw = ws.deserializeAttachment();

	return {
		endpoint: {
			role: raw.role,
			target: raw.target,
			email: raw.email,
			origin: raw.origin,
			...(raw.handoff ? { handoff: true } : {}),
		},
		phase: {
			stage: raw.stage,
			nonce: raw.nonce,
			expires: raw.expires,
			partner: raw.partner,
			session: raw.session,
		},
		auth: {
			generation: raw.generation,
			permission: raw.permission,
			receiverKey: raw.receiverKey,
			...(raw.parentNonce ? { parentNonce: raw.parentNonce } : {}),
			device: raw.device,
		},
		features: {
			lease: raw.lease,
			...(raw.rdp ? { rdp: true } : {}),
			viewerRevocation: raw.viewerRevocation,
		},
	};
}
