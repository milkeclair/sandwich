import { playback } from "./audio.mjs";
import { bindRecovery } from "./bindRecovery";
import { devices } from "./devices";
import { bindDevices } from "./session/devices";
import { ending } from "./session/finish";
import { prepareHandoff } from "./session/handoff";
import { bindHome } from "./session/home";
import { bindHost } from "./session/host";
import { bindMedia } from "./session/media";
import { messages } from "./session/messages";
import { opening } from "./session/open";
import { query } from "./session/query";
import { recovery } from "./session/retry";
import { socket } from "./session/socket";
import { bindTray } from "./session/tray";
import { bindUpdates } from "./session/updates";

const prefix = "sandwich:";

function nativeBridge(token) {
	const handler =
		window.sandwichAndroid ??
		window.chrome?.webview ??
		window.webkit?.messageHandlers?.external;

	return (
		handler && {
			postMessage(raw) {
				const message =
					token && raw.startsWith(prefix)
						? `${prefix}${token}:${raw.slice(prefix.length)}`
						: raw;
				handler.postMessage(message);
			},
		}
	);
}

function bind(connection, options) {
	const { token, platform, bridge, request, finish, tray, connect } = options;
	const updates = query("#updates");
	const retry = recovery(connection, { request, connect, finish });
	const { transmit, scale, viewer } = bindMedia(connection, {
		...options,
		retry,
	});
	const host = bindHost(connection, { bridge, tray, request, finish, retry });

	const listen = messages(connection, {
		updates,
		platform,
		request,
		tray,
		finish,
		...host,
		...viewer,
	});
	const actions = bindHome(connection, {
		token,
		bridge,
		updates,
		transmit,
		tray,
		connect,
		finish,
	});

	const start = socket(connection, {
		bridge,
		tray,
		retry,
		finish,
		listen,
		...actions,
	});

	return { start, host, actions, scale };
}

function session(connection, options) {
	const { home, tray, request, view } = options;
	const connect = opening(connection, {
		home,
		tray,
		request,
		finish,
		start: (role, params) => start(role, params),
	});
	const { start, host, actions, scale } = bind(connection, {
		...options,
		finish,
		connect,
	});
	const end = ending(connection, {
		view,
		actions,
		scale,
		host,
		connect,
		request,
		tray,
	});

	function finish(text, params) {
		return end(text, params);
	}

	return { finish, connect, actions };
}

export function startApp(token, platform) {
	const handoff = window.sandwichHandoff;
	delete window.sandwichHandoff;

	const view = {
		video: query("canvas"),
		monitor: query("#monitor"),
		fps: query("#fps"),
		zoom: query("#zoom"),
	};
	const bridge = nativeBridge(token);
	const notifyTray = bindTray(token ? bridge : undefined);
	const tray = handoff ? handoffTray(bridge) : notifyTray;

	const request = devices(bridge);

	if (token && bridge && (platform === "linux" || platform === "windows")) {
		bindRecovery(request, platform);
	}

	const home = query("#home");
	const connection = {
		current: null,
		opening: undefined,
		cancelled: undefined,
		pendingRetry: undefined,
		sound: undefined,
		deferredCheck: undefined,
	};

	const { finish, connect, actions } = session(connection, {
		view,
		token,
		platform,
		bridge,
		request,
		tray,
		home,
		handoff: Boolean(handoff),
	});
	bindDevices(connection, { bridge, home, request, connect, finish });
	window.startListening = actions.startListening;

	if (handoff) {
		connection.sound = playback(query("#sound"));
		void prepareHandoff(handoff, { bridge, connect, request });
	} else {
		bindUpdates(connection, { token, home, bridge, finish, connect });
	}

	if (window.sandwichAndroid) {
		bridge?.postMessage("sandwich:startup");
	}
}

function handoffTray(bridge) {
	return (mode) => {
		if (mode === "viewing") {
			bridge?.postMessage("sandwich:handoff:ready");
		} else if (mode === "idle") {
			bridge?.postMessage("sandwich:handoff:ended");
		}
	};
}
