import { lowDelay } from "../monitor/lowDelay";
import type { Services } from "../sessionActions";
import type { Connection, Session } from "../sessionState";

import { linuxViewer } from "../viewer";
import { changes } from "./changes";
import { closeMessage } from "./closeMessage";
import { gather } from "./gather";
import { linuxMedia } from "./linuxMedia";
import { statusText } from "./status";

type DeadlineOptions = {
	session: Session;
	retry: Services["retry"];
	finish: Services["finish"];
	message: string;
};

type LinuxOptions = Pick<
	Services,
	"activate" | "bridge" | "describe" | "finish" | "receive" | "retry" | "video"
>;

type BrowserOptions = {
	watch: Services["watch"];
	receive: Services["receive"];
	finish: Services["finish"];
	retry: Services["retry"];
};

const connectionTimeoutMs = 25000;

function deadline(
	connection: Pick<Connection, "current">,
	{ session, retry, finish, message }: DeadlineOptions,
) {
	return setTimeout(() => {
		if (connection.current !== session) {
			return;
		}

		// 操作経路が開いた後は、映像固有のエラーを再接続で隠さない。
		if (session.resume && session.channel?.readyState !== "open") {
			return retry(session, "failed");
		}

		finish(message);
	}, connectionTimeoutMs);
}

function linux(
	connection: Pick<Connection, "current">,
	{ finish, bridge, describe, receive, retry, video, activate }: LinuxOptions,
) {
	return function prepareLinux(
		session: Pick<
			Session,
			"active" | "blockReason" | "channel" | "peer" | "role" | "timer"
		>,
		sdp: string,
	) {
		statusText("端末間の通信を確立しています…");
		session.timer = deadline(connection, {
			session,
			retry,
			finish,
			message:
				"Linuxで映像を開始できません。通信とGStreamerの構成を確認してください。",
		});
		session.peer = linuxViewer(sdp, {
			post: (raw) => bridge.postMessage(raw),
			sign: (answer) => describe(session, answer),
			open: (channel) => receive(session, channel),
			end: (message, kind) => {
				if (connection.current !== session) {
					return;
				}

				if (kind === "lost") {
					retry(session);
				} else if (kind === "end") {
					finish(closeMessage(session, message));
				} else {
					finish(message);
				}
			},

			media: linuxMedia(connection, { session, video, activate }),
		});
	};
}

function browser(
	connection: Pick<Connection, "current" | "sound">,
	{ watch, receive, finish, retry }: BrowserOptions,
) {
	return function prepare(
		session: Pick<
			Session,
			| "active"
			| "blockReason"
			| "channel"
			| "peer"
			| "players"
			| "readers"
			| "role"
			| "timer"
		>,
	) {
		statusText("端末間の通信を確立しています…");
		const peer = new RTCPeerConnection({
			iceServers: [{ urls: "stun:stun.cloudflare.com:3478" }],
		});
		session.peer = peer;
		session.players = new Map();
		session.readers = new Map();
		peer.ontrack = (event) => {
			if (session !== connection.current) {
				return;
			}

			if (event.track.kind === "audio") {
				connection.sound?.attach(event.track);
			} else {
				lowDelay(event.receiver);
				watch(session, event);
			}
		};
		peer.ondatachannel = (event) => {
			if (event.channel.label === "desktop" && !session.channel) {
				receive(session, event.channel);
			} else {
				event.channel.close();
			}
		};
		session.timer = deadline(connection, {
			session,
			retry,
			finish,
			message:
				"操作を開始できません。両端末のアプリと通信状態を確認してください。",
		});

		peer.onconnectionstatechange = changes(connection, {
			session,
			peer,
			retry,
			finish,
		});
	};
}

export function peer(
	connection: Pick<Connection, "current">,
	options: Pick<
		Services,
		| "finish"
		| "bridge"
		| "describe"
		| "receive"
		| "retry"
		| "video"
		| "activate"
		| "watch"
	>,
) {
	async function send(session: Pick<Session, "peer">) {
		const peer = session.peer;

		if (!peer || !("setLocalDescription" in peer)) {
			throw Error();
		}

		await peer.setLocalDescription();

		if (peer.iceGatheringState !== "complete") {
			await gather(peer);
		}

		if (session === connection.current && peer.localDescription) {
			await options.describe(session, peer.localDescription.sdp);
		}
	}

	return {
		prepareLinux: linux(connection, options),
		prepare: browser(connection, options),
		send,
	};
}
