import { type Bridge, requests } from "./copyRequests";
import { replies } from "./replies";

export function clipboard(bridge?: Bridge) {
	requests.desktop = bridge;
	replies.copyReply = (seq, isSuccessful) =>
		requests.pending.get(seq)?.(isSuccessful);
}
