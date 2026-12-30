import { cancelPreview } from "../monitor/cancelPreview";
import type { Services } from "../sessionActions";
import type { Connection, Session } from "../sessionState";
import { query } from "./query";

type Actions = Pick<Services, "finish" | "transmit">;
const stopped = "バックグラウンドに移動したため切断しました。";

function available(session: Session) {
	return (
		session.keeping &&
		session.active &&
		session.enabled &&
		!session.consent &&
		!session.desktop &&
		session.header?.canPause === true
	);
}

function visibility(session: Session, { transmit, finish }: Actions) {
	if (session.role !== "viewer" || document.hidden === !!session.suspended) {
		return;
	}

	const wire = session.channel;

	if (
		wire?.readyState !== "open" ||
		session.generation === undefined ||
		(document.hidden && !available(session))
	) {
		finish(stopped);

		return;
	}

	if (document.hidden) {
		transmit("reset");
		session.enabled = false;
		session.stopText?.();
		cancelPreview(session, { shouldNotify: false });
	}

	const { screen, generation } = session;
	session.suspended = document.hidden;
	try {
		wire.send(
			JSON.stringify({
				kind: "visibility",
				screen,
				generation,
				enabled: !session.suspended,
			}),
		);
	} catch {
		finish("操作経路が切断されました。");

		return;
	}

	if (!session.suspended) {
		resume(session, finish);
	}
}

function resume(session: Session, finish: Services["finish"]) {
	if (session.generation === undefined) {
		return;
	}

	session.generation++;
	session.header = undefined;
	session.lastDrawn = undefined;
	const timeoutMs = 10000;
	session.timer = setTimeout(
		() => finish("画面の再開がタイムアウトしました。"),
		timeoutMs,
	);
}

export function background(
	connection: Pick<Connection, "current">,
	actions: Actions,
) {
	const bridge = window.sandwichAndroid;

	if (!bridge) {
		return;
	}

	window.sandwichKeep = (id, action) => {
		const session = connection.current;

		if (!session || session.nonce !== id || session.role !== "viewer") {
			return;
		}

		session.keeping = action === "pulse";

		if (action === "stop" || (!session.keeping && session.suspended)) {
			actions.finish("切断しました。");

			return;
		}

		if (session.suspended) {
			window.sandwichPulse?.();
		}
	};
	query("#stage").addEventListener("sessionend", () =>
		bridge.postMessage("sandwich:keep:"),
	);

	return (session: Session) => visibility(session, actions);
}
