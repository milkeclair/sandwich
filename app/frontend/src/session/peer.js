import { linuxViewer } from "../viewer";
import { closeMessage } from "./closeMessage";
import { linuxMedia } from "./linuxMedia";
import { statusText } from "./status";

const connectionTimeoutMs = 25000;
const gatheringTimeoutMs = 5000;

function linux(
	connection,
	{ finish, bridge, describe, receive, retry, video, activate },
) {
	return function prepareLinux(session, sdp) {
		statusText("端末間の通信を確立しています…");
		session.timer = setTimeout(() => {
			if (connection.current === session) {
				finish(
					"Linuxで映像を開始できません。通信とGStreamerの構成を確認してください。",
				);
			}
		}, connectionTimeoutMs);
		session.peer = linuxViewer(sdp, {
			post: (raw) => bridge.postMessage(raw),
			sign: (answer) => describe(session, "answer", answer),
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

function changes(connection, { session, peer, retry, finish }) {
	return () => {
		if (session !== connection.current) {
			return;
		}

		if (peer.connectionState === "connected" && !session.enabled) {
			statusText("操作の準備中…");
		}

		if (
			(session.active || session.resume) &&
			["failed", "disconnected"].includes(peer.connectionState)
		) {
			return retry(session, peer.connectionState);
		}

		if (["failed", "disconnected", "closed"].includes(peer.connectionState)) {
			finish(
				session.active
					? "通信が途切れたため終了しました。"
					: closeMessage(session, "端末間の直接通信を確立できません。"),
			);
		}
	};
}

function browser(connection, { watch, receive, finish, retry }) {
	return function prepare(session) {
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
		session.timer = setTimeout(() => {
			if (connection.current === session) {
				finish(
					"操作を開始できません。両端末のアプリと通信状態を確認してください。",
				);
			}
		}, connectionTimeoutMs);

		peer.onconnectionstatechange = changes(connection, {
			session,
			peer,
			retry,
			finish,
		});
	};
}

function gather(peer) {
	return new Promise((resolve) => {
		const timer = setTimeout(resolve, gatheringTimeoutMs);
		peer.onicegatheringstatechange = () => {
			if (peer.iceGatheringState === "complete") {
				clearTimeout(timer);
				resolve();
			}
		};
	});
}

export function peer(connection, options) {
	async function send(session) {
		const peer = session.peer;
		await peer.setLocalDescription();

		if (peer.iceGatheringState !== "complete") {
			await gather(peer);
		}

		if (session === connection.current) {
			await options.describe(session, "answer", peer.localDescription.sdp);
		}
	}

	return {
		prepareLinux: linux(connection, options),
		prepare: browser(connection, options),
		send,
	};
}
