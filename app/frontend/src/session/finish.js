import { cancelPreview } from "../monitor/cancelPreview";
import { cancelMove } from "../pointer/cancelMove.mjs";
import { query } from "./query";
import { statusText } from "./status";

function release(session) {
	for (const reader of session.readers?.values() ?? []) {
		reader.cancel().catch(() => {});
	}

	for (const player of session.players?.values() ?? []) {
		player.pause();
		player.srcObject = null;
	}
}

function close(session, { host, reconnecting }) {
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
	session.ws.close();
}

function reset({ view, actions, scale }) {
	const { video, fps, zoom, monitor } = view;
	query("#rate").hidden = true;
	fps.value = "30";
	query("#quality").hidden = true;
	query("#resolution").value = "auto";
	zoom.value = "100";
	scale();
	video.width = 0;
	monitor.hidden = true;
	monitor.replaceChildren();
	video.hidden =
		query("#end").hidden =
		query("#waiting").hidden =
		query("#prompt").hidden =
		query("#tools").hidden =
			true;
	actions.resetHome();
}

function sound(connection, reconnecting) {
	if (reconnecting) {
		connection.sound?.detach();
	} else {
		connection.sound?.close();
		connection.sound = undefined;
	}
}

function detach(connection, { reconnecting, tray, request }) {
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

function shouldListen({ interrupted, session, opening }) {
	const prior = session ?? opening;

	return (
		interrupted || session?.device || prior?.resume || prior?.role === "viewer"
	);
}

export function ending(connection, options) {
	const { host, connect } = options;

	return function finish(
		text,
		{ reconnecting = false, pause = false, level } = {},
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
