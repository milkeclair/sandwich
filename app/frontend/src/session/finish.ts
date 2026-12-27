import { cancelPreview } from "../monitor/cancelPreview";
import { cancelMove } from "../pointer/cancelMove";
import type { FinishOptions, Services } from "../sessionActions";
import type { Connection, Session } from "../sessionState";
import type { Attempt } from "../sessionTypes";

import { query } from "./query";
import { reset } from "./reset";
import { statusText } from "./status";

function release(
	session: Pick<Session, "players" | "readers" | "stopConsent">,
) {
	session.stopConsent?.();

	for (const reader of session.readers?.values() ?? []) {
		reader.cancel().catch(() => {});
	}

	for (const player of session.players?.values() ?? []) {
		player.pause();
		player.srcObject = null;
	}
}

function close(
	session: Pick<
		Session,
		| "stopConsent"
		| "stopText"
		| "pulse"
		| "stats"
		| "token"
		| "timer"
		| "wait"
		| "channel"
		| "stop"
		| "peer"
		| "ws"
		| "readers"
		| "players"
		| "frame"
		| "motion"
		| "generation"
		| "preview"
	>,
	{ host, reconnecting }: { host: Services["host"]; reconnecting: boolean },
) {
	session.stopText?.();
	cancelPreview(session, { shouldNotify: false });
	cancelMove(session);
	clearInterval(session.pulse);
	delete window.sandwichPulse;
	clearInterval(session.stats);
	query("#metrics").hidden = true;
	query("#metrics").textContent = "";

	if (document.fullscreenElement) {
		document.exitFullscreen().catch(() => {});
	}

	if (session.token) {
		host.native(
			session,
			reconnecting && window.sandwichAndroid ? "retry" : "stop",
		);
	}

	clearTimeout(session.timer);
	clearTimeout(session.wait);

	if (!reconnecting && session.channel?.readyState === "open") {
		try {
			session.channel.send(session.stop ?? '{"kind":"stop"}');
		} catch {}
	}

	release(session);
	session.peer?.close();
	session.ws?.close();
}

function sound(connection: Pick<Connection, "sound">, isReconnecting: boolean) {
	if (isReconnecting) {
		connection.sound?.detach();
	} else {
		connection.sound?.close();
		connection.sound = undefined;
	}
}

function detach(
	connection: Pick<
		Connection,
		"current" | "opening" | "pendingRetry" | "sound"
	>,
	{
		reconnecting,
		tray,
		request,
	}: {
		reconnecting: boolean;
		tray: Services["tray"];
		request: Services["request"];
	},
) {
	const interrupted = !!connection.pendingRetry;
	clearTimeout(connection.pendingRetry?.timer);
	connection.pendingRetry = undefined;
	tray(reconnecting ? "resuming" : "idle");

	sound(connection, reconnecting);
	const opening = connection.opening;
	opening?.cancel?.();
	connection.opening = undefined;
	query("#remote").textContent = "";
	query("#partner").hidden = true;
	document.querySelector("#textSync")?.setAttribute("hidden", "");
	const session = connection.current;
	connection.current = null;
	query("#comparison").hidden = true;
	query("#digits").textContent = "";
	query("#match").hidden = true;

	if (session?.nonce && session.exchanging) {
		request("discard", {
			exchange: {
				local: session.nonce,
			},
		}).catch(() => {});
	}

	return { session, opening, interrupted };
}

function shouldListen({
	interrupted,
	session,
	opening,
}: {
	interrupted: boolean;
	session: Pick<Session, "device" | "resume" | "role"> | null | undefined;
	opening: Attempt | undefined;
}) {
	const prior = session ?? opening;

	return (
		interrupted || session?.device || prior?.resume || prior?.role === "viewer"
	);
}

export function ending(
	connection: Pick<
		Connection,
		| "current"
		| "deferredCheck"
		| "listening"
		| "opening"
		| "pendingRetry"
		| "sound"
	>,
	options: Pick<
		Services,
		"host" | "connect" | "view" | "actions" | "scale" | "tray" | "request"
	>,
) {
	const { host, connect } = options;

	return function finish(
		text: string,
		{ reconnecting = false, pause = false, level }: FinishOptions = {},
	) {
		const prior = detach(connection, { ...options, reconnecting });

		if (prior.session) {
			close(prior.session, { host, reconnecting });
		}

		if (
			!reconnecting &&
			window.sandwichAndroid &&
			(prior.interrupted || prior.opening?.resume || prior.session?.resume)
		) {
			window.sandwichAndroid.postMessage("sandwich:finishRetry");
		}

		reset(options);
		statusText(text, level);

		if (reconnecting || pause) {
			return;
		}

		if (prior.session) {
			connection.deferredCheck?.();
		}

		if (connection.listening && shouldListen(prior)) {
			query("#outcome").textContent = text;
			connect("host");
		}
	};
}
