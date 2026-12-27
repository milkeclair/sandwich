import type { Services } from "../sessionActions";
import type { Connection, Session } from "../sessionState";
import type { Bridge, Switch } from "../sessionTypes";
import { enableScreen } from "./enableScreen";

type Registration = Pick<
	Session,
	| "consent"
	| "generation"
	| "screen"
	| "device"
	| "nonce"
	| "registered"
	| "registering"
	| "settings"
	| "channel"
	| "active"
	| "timer"
	| "inputSince"
	| "enabled"
	| "preloads"
	| "email"
	| "switchStart"
>;
export function activation(
	connection: Pick<Connection, "current">,
	options: Readonly<
		{ bridge?: Bridge } & Pick<
			Services,
			| "video"
			| "monitor"
			| "fps"
			| "tray"
			| "updateStats"
			| "restore"
			| "finish"
			| "request"
		>
	>,
) {
	const enable = enableScreen(options);
	const { request, finish } = options;
	async function register(session: Registration, target: Switch) {
		session.registering = true;
		const generation = session.generation;

		try {
			const result = await request("register", {
				device: session.device,
				exchange: {
					local: session.nonce,
				},
			});

			if (session !== connection.current) {
				return;
			}

			session.settings = result?.video;
		} catch {
			if (session === connection.current) {
				finish("端末を登録できません。");
			}

			return;
		}

		session.registered = true;
		session.registering = false;

		if (
			!session.consent &&
			session.generation === generation &&
			session.screen === target.screen
		) {
			enable(session, target);
		}
	}

	return function activate(
		session: Pick<
			Session,
			"channel" | "consent" | "enabled" | "registered" | "registering"
		>,
		target: Switch,
	) {
		if (
			session.consent ||
			session.enabled ||
			session.registering ||
			session.channel?.readyState !== "open"
		) {
			return;
		}

		if (session.registered) {
			enable(session, target);
		} else {
			void register(session, target);
		}
	};
}
