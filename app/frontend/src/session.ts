import { bindRecovery } from "./bindRecovery";
import { devices } from "./devices";
import { bindJoin } from "./session/bindJoin";
import { bindDevices } from "./session/devices";
import { ending } from "./session/finish";
import { bindHome } from "./session/home";
import { bindHost } from "./session/host";
import { bindMedia } from "./session/media";
import { messages } from "./session/messages";
import { opening } from "./session/open";
import { query } from "./session/query";
import { recovery } from "./session/retry";
import { socket } from "./session/socket";
import { statusText } from "./session/status";
import { bindTray } from "./session/tray";
import { bindUpdates } from "./session/updates";
import { bindViewport } from "./session/viewport";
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
	>,
) {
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

function session(
	connection: Connection,
	options: Pick<
		Services,
		"token" | "platform" | "bridge" | "request" | "home" | "tray" | "view"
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
	const view: View = {
		video: query("canvas"),
		monitor: query("#monitor"),
		fps: query("#fps"),
		zoom: query("#zoom"),
	};
	const bridge = nativeBridge(token);

	const tray = bindTray(token ? bridge : undefined);

	if (!bridge) {
		bindJoin(() => statusText("アプリとの接続を確認してください。"));
		bindViewport(
			{ current: null },
			{
				video: view.video,
				zoom: view.zoom,
				transmit: () => {},
				finish: () => {},
			},
		);

		return;
	}

	const request = devices(bridge);

	if (token && bridge && (platform === "linux" || platform === "windows")) {
		bindRecovery(request, platform);
	}

	const home = query("#home");
	const connection: Connection = {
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
	});
	bindDevices(connection, { bridge, home, request, connect, finish });
	window.startListening = actions.startListening;
	bindUpdates(connection, { token, home, bridge, finish, connect });

	if (window.sandwichAndroid) {
		bridge?.postMessage("sandwich:startup");
	}
}
