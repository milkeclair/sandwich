import { linuxViewer } from "../viewer";
import { closeMessage } from "./closeMessage";
import { statusText } from "./status";

const connectionTimeoutMs = 25000;
const gatheringTimeoutMs = 5000;
const microsecondsPerMs = 1000;

export function peer(
	state,
	{ video, bridge, activate, watch, receive, retry, finish, describe },
) {
	function prepareLinux(session, sdp) {
		statusText("端末間の通信を確立しています…");
		session.timer = setTimeout(() => {
			if (state.current === session) {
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
				if (state.current !== session) {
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
			media: {
				audio: (packet) => {
					if (session === state.current) {
						state.sound?.play(packet);
					}
				},
				draw(frame, { screen: index, generation, elapsed, received }) {
					if (
						session !== state.current ||
						session.generation !== generation ||
						session.screen !== index ||
						session.header?.generation !== generation ||
						(session.header.width !== undefined &&
							(session.header.width !== frame.displayWidth ||
								session.header.height !== frame.displayHeight))
					) {
						return;
					}

					if (
						video.width !== frame.displayWidth ||
						video.height !== frame.displayHeight
					) {
						video.width = frame.displayWidth;
						video.height = frame.displayHeight;
					}
					// WebKitGTK の仮想画面では既定の描画経路で復号後の待ちが増える。

					video
						.getContext("2d", { willReadFrequently: true })
						.drawImage(frame, 0, 0);

					if (session.metrics) {
						session.metrics.source.track = "screen-" + index;
						session.metrics.counters.frames++;
						session.metrics.counters.received += received;
						session.metrics.counters.decoded++;
						session.metrics.counters.decode += elapsed;
						session.metrics.counters.encode =
							session.header.encode < 0
								? undefined
								: session.header.encode / microsecondsPerMs;
					}

					activate(session, { screen: index, count: session.header.count });
				},
			},
		});
	}

	function prepare(session) {
		statusText("端末間の通信を確立しています…");
		const peer = new RTCPeerConnection({
			iceServers: [{ urls: "stun:stun.cloudflare.com:3478" }],
		});
		session.peer = peer;
		session.players = new Map();
		session.readers = new Map();
		peer.ontrack = (e) => {
			if (session !== state.current) {
				return;
			}

			if (e.track.kind === "audio") {
				state.sound?.attach(e.track);
			} else {
				watch(session, e);
			}
		};
		peer.ondatachannel = (e) => {
			if (e.channel.label === "desktop" && !session.channel) {
				receive(session, e.channel);
			} else {
				e.channel.close();
			}
		};
		session.timer = setTimeout(() => {
			if (state.current === session) {
				finish(
					"操作を開始できません。両端末のアプリと通信状態を確認してください。",
				);
			}
		}, connectionTimeoutMs);
		peer.onconnectionstatechange = () => {
			if (session !== state.current) {
				return;
			}

			if (peer.connectionState === "connected") {
				if (!session.enabled) {
					statusText("操作の準備中…");
				}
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

	async function send(session) {
		const peer = session.peer;
		await peer.setLocalDescription();

		if (peer.iceGatheringState !== "complete") {
			await new Promise((resolve) => {
				const timer = setTimeout(resolve, gatheringTimeoutMs);
				peer.onicegatheringstatechange = () => {
					if (peer.iceGatheringState === "complete") {
						clearTimeout(timer);
						resolve();
					}
				};
			});
		}

		if (session === state.current) {
			await describe(session, "answer", peer.localDescription.sdp);
		}
	}

	return { prepareLinux, prepare, send };
}
