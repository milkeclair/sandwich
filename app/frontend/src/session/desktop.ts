import { desktop } from "../desktop";
import { cancelMove } from "../pointer/cancelMove";
import type { Services } from "../sessionActions";
import type { Connection, Session } from "../sessionState";
import type { Channel, DesktopEvent } from "../sessionTypes";
import { enableInput } from "./enableInput";
import { end } from "./end";
import { login } from "./login";
import { query } from "./query";
import { showPartner } from "./showPartner";
import { bindSignInInput } from "./signInInput";
import { statusText } from "./status";
import { transport } from "./transport";

function attach(
	session: Pick<
		Session,
		| "desktop"
		| "peer"
		| "nonce"
		| "keys"
		| "drag"
		| "wheel"
		| "generation"
		| "closeLogin"
		| "device"
		| "email"
		| "active"
		| "enabled"
		| "inputSince"
		| "position"
		| "channel"
		| "timer"
		| "system"
		| "protocol"
	>,
	{
		connection,
		options,
	}: {
		connection: Pick<Connection, "current">;
		options: Pick<Services, "bridge" | "video" | "tray" | "finish" | "retry">;
	},
) {
	const { bridge, video, tray, finish } = options;
	const { channel, post } = transport(session, bridge);
	const physical = session.protocol === "physical-signin";
	if (physical) {
		session.enabled = false;
	}
	const stopInput = physical
		? bindSignInInput(
				video,
				() =>
					session === connection.current &&
					session.active === true &&
					channel.readyState === "open",
				(signIn) => {
					post({ kind: "signin", generation: session.generation, signIn });
				},
			)
		: undefined;
	session.channel = channel;
	const screen = desktop(video, {
		protocol: session.protocol,
		next() {
			if (session === connection.current) {
				post({ kind: "next" });
			}
		},
		shown(generation) {
			if (session !== connection.current) {
				return;
			}

			cancelMove(session);
			session.keys?.clear();
			session.drag = session.wheel = undefined;
			session.generation = generation;
			post({ kind: "shown", generation });
			session.active = true;
			if (!physical) {
				enableInput(session);
			}
			clearTimeout(session.timer);
			query("#monitor").hidden = query("#stats").hidden = true;
			query("#size").textContent = `${video.width} × ${video.height}`;
			video.hidden = query("#tools").hidden = false;
			showPartner(session);
			tray("viewing");
			statusText(
				physical
					? "Windows のサインイン画面を操作中"
					: `${session.system}を操作中`,
			);
			video.focus();
		},
		failed() {
			if (session === connection.current) {
				finish(`${session.system}の復旧画面を表示できません。`);
			}
		},
	});
	session.desktop = {
		receive: screen.receive,
		close() {
			stopInput?.();
			screen.close();
		},
	};

	session.peer = {
		close() {
			close(session, { channel, post });
		},
	};
}

function close(
	session: Pick<
		Session,
		"closeLogin" | "desktop" | "enabled" | "frame" | "generation" | "motion"
	>,
	{
		channel,
		post,
	}: { channel: Pick<Channel, "readyState">; post: (event: object) => void },
) {
	if (channel.readyState === "closed") {
		return;
	}

	channel.readyState = "closed";
	session.enabled = false;
	session.closeLogin?.();
	session.desktop?.close();
	cancelMove(session);
	query("#stats").hidden = false;
	post({ kind: "stop" });
}

function accepts(
	session:
		| Pick<Session, "role" | "matched" | "device" | "nonce">
		| null
		| undefined,
	msg: Pick<DesktopEvent, "id">,
): session is NonNullable<typeof session> {
	return (
		session?.role === "viewer" &&
		!!session.matched &&
		!!session.device &&
		!!session.nonce &&
		msg.id === session.nonce
	);
}

export function bindDesktop(
	connection: Pick<Connection, "current">,
	options: Pick<Services, "bridge" | "video" | "tray" | "finish" | "retry">,
) {
	const { bridge, finish, retry } = options;

	return (msg: DesktopEvent) => {
		const session = connection.current;

		if (!accepts(session, msg)) {
			return;
		}

		if (canStart(session, msg)) {
			setProtocol(session, msg.protocol);
			attach(session, { connection, options });

			return;
		}

		if (msg.kind === "login" && canLogin(session)) {
			session.closeLogin = login(session, { msg, bridge });

			return;
		}

		if (msg.kind === "picture" && msg.picture) {
			void session.desktop?.receive(msg.picture);

			return;
		}

		if (msg.kind === "end" && session.desktop) {
			return end(session, { msg, retry, finish, video: options.video });
		}
	};
}

function setProtocol(
	session: Pick<Session, "protocol" | "fineWheel" | "system">,
	protocol?: string,
) {
	session.protocol = protocol;
	session.fineWheel = protocol === "rdp";
	session.system = protocol === "vnc" ? "WayVNC" : "Windows";
}

function canLogin(
	session: Pick<
		Session,
		| "active"
		| "channel"
		| "closeLogin"
		| "desktop"
		| "frame"
		| "generation"
		| "motion"
		| "protocol"
	>,
) {
	return (
		session.desktop &&
		!session.active &&
		!session.closeLogin &&
		session.protocol !== "physical-signin" &&
		session.channel?.readyState === "open"
	);
}

function canStart(
	session: Pick<Session, "channel" | "peer">,
	msg: Pick<DesktopEvent, "kind">,
) {
	return msg.kind === "start" && !session.peer && !session.channel;
}
