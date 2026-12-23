import type { Stage } from "./negotiation";

type Device = { id: string; key: string };
type Phase = {
	stage: Stage;
	nonce: string;
	expires: number;
	partner?: string;
	session?: string;
};
export type State = {
	endpoint: {
		role: "host" | "viewer";
		target: string;
		email: string;
		origin: string;
	};
	phase: Phase;
	auth: {
		generation?: string;
		permission?: string;
		receiverKey?: string;
		device?: Device;
	};
	features: { lease?: boolean; viewerRevocation?: boolean };
};
export function readSession(ws: WebSocket): State {
	const raw = ws.deserializeAttachment();

	return {
		endpoint: {
			role: raw.role,
			target: raw.target,
			email: raw.email,
			origin: raw.origin,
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
			device: raw.device,
		},
		features: { lease: raw.lease, viewerRevocation: raw.viewerRevocation },
	};
}
