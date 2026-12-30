import { receivePreview } from "../monitor/receivePreview";
import type { Services } from "../sessionActions";
import type { Connection, Session } from "../sessionState";
import type { Header } from "../sessionTypes";
import { closeMessage } from "./closeMessage";
import { beginConsent } from "./consent";
import { restoreConsent } from "./consentResume";
import { pictures } from "./pictures";
import { readDisplay } from "./readDisplay";
import { remoteCursor } from "./remoteCursor";
import { syncText } from "./syncText";
import { videoInfo } from "./videoInfo";

type MessageOptions = Pick<
	Services,
	"finish" | "retry" | "video" | "activate" | "fps" | "play" | "adapt"
>;
type AcceptOptions = {
	finish: Services["finish"];
	retry: Services["retry"];
	info: (header: Header) => void;
	begin: (header: Header) => void;
};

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

export function messages(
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
			| "consent"
			| "suspended"
			| "resume"
		>;
		pulse: () => void;
		options: MessageOptions;
	},
) {
	const { video, activate, finish, retry } = options;
	const { begin, append } = pictures(connection, { session, video, activate });
	const info = videoInfo(session, { ...options, pulse });
	const handle = accept(session, { finish, retry, info, begin });

	const receiveHeader = (raw: string) => {
		const header = JSON.parse(raw);

		if (header?.consentResume !== undefined) {
			return restoreConsent(connection, { session, video, header });
		}

		if (session.suspended && header?.consent !== undefined) {
			return finish("確認画面に切り替わったため切断しました。");
		}

		if (header?.consent !== undefined) {
			return begin(beginConsent(session, { header, video }));
		}

		if (inactive(session, header)) {
			return;
		}

		if (header?.cursor !== undefined) {
			return remoteCursor(session, { video, packet: header });
		}

		if (header?.clipboard !== undefined) {
			return syncText(session, header);
		}

		if (header?.previewId !== undefined) {
			return receivePreview(session, { header, length: raw.length });
		}

		return handle(header);
	};

	return async (event: Pick<MessageEvent<string | ArrayBuffer>, "data">) => {
		if (connection.current !== session) {
			return;
		}

		try {
			if (typeof event.data === "string") {
				return await receiveHeader(event.data);
			}

			await append(event.data);
		} catch {
			if (connection.current === session) {
				finish("画面の受信に失敗しました。");
			}
		}
	};
}

function inactive(
	session: Pick<Session, "consent" | "suspended">,
	header: Pick<Header, "stop" | "lost">,
) {
	return (
		(session.consent || session.suspended) &&
		header?.stop !== true &&
		header?.lost !== true
	);
}
