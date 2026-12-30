import { recoverVideo } from "../monitor/recoverVideo";
import type { Services } from "../sessionActions";
import type { Connection, Session } from "../sessionState";
import type { Channel } from "../sessionTypes";
import { messages } from "./channelMessages";
import { closeMessage } from "./closeMessage";

type ChannelOptions = Pick<
	Services,
	| "token"
	| "platform"
	| "finish"
	| "retry"
	| "video"
	| "activate"
	| "fps"
	| "play"
	| "adapt"
>;

const pulseMs = 900;
const checkMs = 150;

function heartbeat(
	connection: Pick<Connection, "current">,
	{
		session,
		wire,
	}: { session: Session; wire: Pick<Channel, "readyState" | "send"> },
) {
	const support = { announced: false };

	return () => {
		if (connection.current !== session || wire.readyState !== "open") {
			return;
		}

		wire.send('{"kind":"alive"}');

		if (
			session.active &&
			!support.announced &&
			typeof createImageBitmap === "function"
		) {
			wire.send('{"kind":"consent-resume-ready"}');
			wire.send('{"kind":"consent-ready"}');
			support.announced = true;
		}
	};
}

export function channel(
	connection: Pick<Connection, "current">,
	options: ChannelOptions,
) {
	const { token, platform, finish, retry } = options;

	return function receive(
		session: Session,
		wire: Pick<
			Channel,
			| "readyState"
			| "bufferedAmount"
			| "onclose"
			| "onmessage"
			| "send"
			| "binaryType"
		>,
	) {
		if (!session.device) {
			return finish("接続相手を確認できません。");
		}

		session.channel = wire;
		const pulse = heartbeat(connection, { session, wire });

		if ((platform === "darwin" && token) || window.sandwichAndroid) {
			window.sandwichPulse = pulse;
		}

		session.pulse = setInterval(pulse, pulseMs);
		session.stall = setInterval(() => {
			// 映像情報の通知自体が途切れたときも、操作経路から復旧を要求できるようにする。
			if (
				connection.current === session &&
				session.channel === wire &&
				!session.consent
			) {
				recoverVideo(session, {
					now: performance.now(),
					visible: document.visibilityState === "visible",
					playback: session,
				});
			}
		}, checkMs);
		session.generation = 1;
		session.screen = 0;
		wire.binaryType = "arraybuffer";
		wire.onclose = () => {
			if (connection.current !== session) {
				return;
			}

			if (session.suspended) {
				return finish("通信が切断されました。");
			}

			if (session.active || session.resume) {
				retry(session, "disconnected");
			} else {
				finish(closeMessage(session, "操作経路が切断されました。"));
			}
		};
		wire.onmessage = messages(connection, { session, pulse, options });
	};
}
