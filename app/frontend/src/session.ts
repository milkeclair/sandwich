import { bindRecovery } from "./bindRecovery";
import { devices } from "./devices";
import { bindDevices } from "./session/devices";
import { ending } from "./session/finish";
import { bindFullscreen } from "./session/fullscreen";
import { handoffWindow } from "./session/handoff";
import { bindHome } from "./session/home";
import { bindHost } from "./session/host";
import { bindMedia } from "./session/media";
import { messages } from "./session/messages";
import { opening } from "./session/open";
import { query } from "./session/query";
import { recovery } from "./session/retry";
import { socket } from "./session/socket";
import { bindTray } from "./session/tray";
import { bindUnavailable } from "./session/unavailable";
import { bindUpdates } from "./session/updates";
import type { FinishOptions, Services, Target, View } from "./sessionActions";
import type { Connection } from "./sessionState";

const prefix = "sandwich:";

function nativeBridge(token: string) {
	const handler =
		window.sandwichAndroid ??
		window.chrome?.webview ??
		window.webkit?.messageHandlers?.external;

	return (
		handler && {
			postMessage(raw: string) {
				const message =
					token && raw.startsWith(prefix)
						? `${prefix}${token}:${raw.slice(prefix.length)}`
						: raw;
				handler.postMessage(message);
			},
		}
	);
}

function bind(
	connection: Connection,
	options: Pick<
		Services,
		| "token"
		| "platform"
		| "bridge"
		| "request"
		| "finish"
		| "tray"
		| "connect"
		| "view"
		| "home"
		| "handoff"
	>,
) {
	const { token, platform, bridge, request, finish, tray, connect } = options;
	const updates = query("#updates");
	bindFullscreen(options.view.video, bridge);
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

function session(
	connection: Connection,
	options: Pick<
		Services,
		| "token"
		| "platform"
		| "bridge"
		| "request"
		| "home"
		| "tray"
		| "view"
		| "handoff"
	>,
) {
	const { home, tray, request, view } = options;
	const connect = opening(connection, {
		home,
		tray,
		request,
		finish,
		start: (role: string, params: Target & { id: string }) =>
			start(role, params),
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

	function finish(text: string, params?: FinishOptions) {
		return end(text, params);
	}

	return { finish, connect, actions };
}

export function startApp(token = "", platform = "") {
	const handoff = handoffWindow.take();

	const view: View = {
		video: query("canvas"),
		monitor: query("#monitor"),
		fps: query("#fps"),
		zoom: query("#zoom"),
	};
	const bridge = nativeBridge(token);
	const tray = handoff
		? handoffWindow.tray(bridge)
		: bindTray(token ? bridge : undefined);

	if (!bridge) {
		return bindUnavailable(view);
	}

	const request = devices(bridge);

	if (token && bridge && (platform === "linux" || platform === "windows")) {
		bindRecovery(request, platform);
	}

	const home = query("#home");
	const connection: Connection = {
		current: null,
		platform,
		administrative: !!token && platform === "windows",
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
		handoffWindow.bind(connection, { handoff, bridge, connect, request });
	} else {
		bindUpdates(connection, { token, home, bridge, finish, connect });
	}

	if (window.sandwichAndroid) {
		bridge?.postMessage("sandwich:startup");
	}
}
