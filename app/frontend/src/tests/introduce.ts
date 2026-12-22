import { replies } from "../replies";
import { device } from "./device";
export function introduce(id: string, isKnown: boolean) {
	replies.signalReply?.({ ID: id, Kind: "open", Data: "" });
	replies.signalReply?.({
		ID: id,
		Kind: "message",
		Data: JSON.stringify({ type: "ready", nonce: crypto.randomUUID() }),
	});
	replies.signalReply?.({
		ID: id,
		Kind: "message",
		Data: JSON.stringify({
			type: "request",
			device,
			email: "test@example.com",
			name: "試験端末",
			nonce: crypto.randomUUID(),
		}),
	});
	replies.signalReply?.({
		ID: id,
		Kind: "message",
		Data: JSON.stringify({
			type: "viewerKey",
			known: isKnown,
			automatic: false,
			compare: !isKnown,
			code: "123 456 789",
		}),
	});
}
