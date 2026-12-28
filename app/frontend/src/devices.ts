import type { DeviceReply } from "./deviceReply";
import { replies } from "./replies";

type Device = DeviceReply["self"];
type Bridge = { postMessage: (raw: string) => void };
type Action =
	| "nickname"
	| "recovery-list"
	| "recovery-save"
	| "administrative-prepare"
	| "administrative-allow"
	| "administrative-revoke"
	| "enroll"
	| "enroll-host"
	| "enable-host"
	| "disable-host"
	| "names"
	| "owned"
	| "disable"
	| "matched"
	| "invite"
	| "consent"
	| "discard"
	| "seal"
	| "verify"
	| "list"
	| "begin"
	| "retry"
	| "sign"
	| "known"
	| "register"
	| "video"
	| "revoke"
	| "auto"
	| "confirm";
type Description = {
	type: string;
	local: string;
	remote: string;
	sdp: string;
	signature?: string;
};
type Options = { nickname: string } | DeviceOptions;
type DeviceOptions = {
	device?: Device | { self: Device; selected: Device[] };
	challenge?: string;
	description?: Description;
	exchange?: { local?: string; reason?: string };
	video?: { resolution: string; fps: number };
};
type Pending = Map<number, (reply: DeviceReply) => void>;
const loginTimeout = 180000;
const timeout = 20000;
const directory = new Set<Action>([
	"names",
	"owned",
	"disable",
	"enable-host",
	"disable-host",
	"enroll",
	"enroll-host",
]);
function prefix(action: Action) {
	if (action.startsWith("administrative-")) {
		return "sandwich:administrative:";
	}

	if (action === "recovery-list" || action === "recovery-save") {
		return "sandwich:recovery:";
	}

	return directory.has(action) ? "sandwich:directory:" : "sandwich:devices:";
}
type Delivery = { action: Action; seq: number; options: Options };
function deliver(
	{ bridge, pending }: { bridge: Bridge; pending: Pending },
	{ action, seq, options }: Delivery,
) {
	return new Promise<DeviceReply>((resolve, reject) => {
		const expire = setTimeout(
			() => {
				pending.delete(seq);
				reject(Error());
			},
			action === "list" ||
				action === "begin" ||
				action === "administrative-prepare"
				? loginTimeout
				: timeout,
		);
		pending.set(seq, (reply) => {
			clearTimeout(expire);
			pending.delete(seq);

			if (reply.failed) {
				reject(Error());
			} else {
				resolve(reply);
			}
		});

		if ("nickname" in options) {
			bridge.postMessage(
				prefix(action) +
					JSON.stringify({ action, seq, nickname: options.nickname }),
			);

			return;
		}

		const { device, challenge, description, exchange, video } = options;
		bridge.postMessage(
			prefix(action) +
				JSON.stringify({
					action,
					seq,
					device,
					challenge,
					description,
					exchange,
					video,
				}),
		);
	});
}

export function devices(bridge: Bridge) {
	const queue: { writing?: Promise<DeviceReply>; sequence: number } = {
		sequence: 0,
	};
	const pending: Pending = new Map();
	replies.deviceReply = (reply) => {
		if (reply) {
			pending.get(reply.seq)?.(reply);
		}
	};

	return (action: Action, options: Options = {}) => {
		const send = () =>
			deliver({ bridge, pending }, { action, seq: ++queue.sequence, options });

		if (
			action === "names" ||
			action === "nickname" ||
			action === "sign" ||
			action === "seal" ||
			action === "verify"
		) {
			return send();
		}

		const result = queue.writing ? queue.writing.then(send, send) : send();

		if (action !== "known" && action !== "list") {
			queue.writing = result;
		}

		return result;
	};
}
