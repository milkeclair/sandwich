import { receivePreview } from "../monitor/receivePreview";
import type { Services } from "../sessionActions";
import type { Connection, Session } from "../sessionState";
import type { Channel, Header } from "../sessionTypes";
import { closeMessage } from "./closeMessage";
import { pictures } from "./pictures";
import { readDisplay } from "./readDisplay";
import { syncText } from "./syncText";
import { videoInfo } from "./videoInfo";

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
type AcceptOptions = {
	finish: Services["finish"];
	retry: Services["retry"];
	info: (header: Header) => void;
	begin: (header: Header) => void;
};

const pulseMs = 900;

const monitorLimit = 64;

function accept(
	session: Pick<
		Session,
		| "active"
		| "blockReason"
		| "channel"
		| "count"
		| "edges"
		| "fineWheel"
		| "generation"
		| "halt"
		| "role"
		| "route"
		| "screen"
	>,
	{ finish, retry, info, begin }: AcceptOptions,
) {
	return (header: Header) => {
		if (header.stop === true) {
			if (header.expired === true) {
				return session.halt?.("expired");
			}

			return finish(closeMessage(session, "相手が切断しました。"));
		}

		if (header.lost === true) {
			return retry(session);
		}

		if (
			!Number.isInteger(header.count) ||
			header.count < 1 ||
			header.count > monitorLimit
		) {
			throw Error();
		}

		readDisplay(session, header);

		if (header.video === 1) {
			info(header);
		} else {
			begin(header);
		}
	};
}

function messages(
	connection: Pick<Connection, "current">,
	{
		session,
		pulse,
		options,
	}: {
		session: Pick<
			Session,
			| "device"
			| "channel"
			| "generation"
			| "screen"
			| "pulse"
			| "active"
			| "resume"
		>;
		pulse: () => void;
		options: ChannelOptions;
	},
) {
	const { video, activate, finish, retry } = options;
	const { begin, append } = pictures(connection, { session, video, activate });
	const info = videoInfo(session, { ...options, pulse });
	const handle = accept(session, { finish, retry, info, begin });

	return async (event: Pick<MessageEvent<string | ArrayBuffer>, "data">) => {
		if (connection.current !== session) {
			return;
		}

		try {
			if (typeof event.data === "string") {
				const header = JSON.parse(event.data);

				if (header?.clipboard !== undefined) {
					return syncText(session, header);
				}

				if (header?.previewId !== undefined) {
					return receivePreview(session, { header, length: event.data.length });
				}

				return handle(header);
			}

			await append(event.data);
		} catch {
			if (connection.current === session) {
				finish("画面の受信に失敗しました。");
			}
		}
	};
}

export function channel(
	connection: Pick<Connection, "current">,
	options: ChannelOptions,
) {
	const { token, platform, finish, retry } = options;

	return function receive(
		session: Pick<
			Session,
			| "device"
			| "channel"
			| "generation"
			| "screen"
			| "pulse"
			| "active"
			| "resume"
		>,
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
		function pulse() {
			if (connection.current === session && wire.readyState === "open") {
				wire.send('{"kind":"alive"}');
			}
		}

		if (platform === "darwin" && token) {
			window.sandwichPulse = pulse;
		}

		session.pulse = setInterval(pulse, pulseMs);
		session.generation = 1;
		session.screen = 0;
		wire.binaryType = "arraybuffer";
		wire.onclose = () => {
			if (connection.current !== session) {
				return;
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
