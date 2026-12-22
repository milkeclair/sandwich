import { playback } from "./audio.mjs";
import { devices } from "./devices";
import { identifier } from "./identifier";
import { cancelMove } from "./pointer/cancelMove.mjs";
import { bindRecovery } from "./Recovery";
import { channel } from "./session/channel";
import { bindControls } from "./session/controls";
import { bindDesktop } from "./session/desktop";
import { bindDevices } from "./session/devices";
import { display } from "./session/display";
import { bindHome } from "./session/home";
import { bindHost } from "./session/host";
import { bindInput } from "./session/input";
import { messages } from "./session/messages";
import { peer } from "./session/peer";
import { query } from "./session/query";
import { recovery } from "./session/retry";
import { socket } from "./session/socket";
import { statusText } from "./session/status";
import { bindTray } from "./session/tray";
import { trayMode } from "./session/trayMode";
import { bindUpdates } from "./session/updates";

const prefix = "sandwich:";

export function startApp(token, platform) {
	const video = query("canvas");
	const monitor = query("#monitor");
	const fps = query("#fps");
	const zoom = query("#zoom");
	const handler =
		window.sandwichAndroid ??
		window.chrome?.webview ??
		window.webkit?.messageHandlers?.external;

	const bridge = handler && {
		postMessage(raw) {
			const message =
				token && raw.startsWith(prefix)
					? `${prefix}${token}:${raw.slice(prefix.length)}`
					: raw;
			handler.postMessage(message);
		},
	};
	const tray = bindTray(token ? bridge : undefined);
	const updates = query("#updates");
	const request = devices(bridge);

	if (token && bridge && (platform === "linux" || platform === "windows")) {
		bindRecovery(request, platform);
	}

	const home = query("#home");
	const state = {
		current: null,
		opening: undefined,
		cancelled: undefined,
		pendingRetry: undefined,
		sound: undefined,
		deferredCheck: undefined,
	};
	const view = { video, monitor, fps, zoom };
	const transmit = bindInput(state, { video, finish });
	const { scale, updateStats, adapt, restore } = bindControls(state, {
		...view,
		transmit,
		finish,
		request,
	});

	const output = display(state, {
		...view,
		tray,
		request,
		finish,
		updateStats,
		restore,
	});
	const retry = recovery(state, { request, connect, finish });
	window.desktopReply = bindDesktop(state, {
		video,
		bridge,
		tray,
		finish,
		retry,
	});
	const receive = channel(state, {
		token,
		platform,
		video,
		fps,
		adapt,
		...output,
		retry,
		finish,
	});
	const viewer = peer(state, {
		video,
		bridge,
		...output,
		receive,
		retry,
		finish,
		describe,
	});
	const host = bindHost(state, { bridge, tray, request, finish, retry });
	const listen = messages(state, {
		updates,
		platform,
		request,
		tray,
		finish,
		...host,
		...viewer,
	});
	const actions = bindHome(state, {
		token,
		bridge,
		updates,
		transmit,
		tray,
		connect,
		finish,
	});

	const start = socket(state, {
		bridge,
		tray,
		retry,
		finish,
		listen,
		...actions,
	});
	bindDevices(state, { bridge, home, request, connect, finish });
	window.startListening = actions.startListening;
	bindUpdates(state, { token, home, bridge, finish, connect });

	if (window.sandwichAndroid) {
		bridge?.postMessage("sandwich:startup");
	}

	async function connect(
		role,
		{ id: target, resume, shouldVerify = false } = {},
	) {
		if (role === "viewer" && state.current?.waiting && !home.inert) {
			finish("発信に切り替えます。", { pause: true });
		}

		if (state.current || state.opening || home.inert) {
			return;
		}

		if (role === "host") {
			state.listening = true;
		}

		if (role === "viewer") {
			query("#outcome").textContent = "";
		}

		const previous = state.cancelled;

		if (role === "viewer") {
			state.cancelled = undefined;
		}

		const attempt = { role, resume };
		state.opening = attempt;
		tray(trayMode(role, resume));

		if (role === "viewer" && !resume) {
			state.sound = playback(query("#sound"));
		}

		query("#home").hidden = true;
		query("#end").hidden = false;
		statusText("端末鍵を確認中です。");
		try {
			const restarting =
				previous &&
				previous.id === target &&
				performance.now() < previous.until;
			const local = restarting ? identifier() : undefined;
			const { self, devices } = resume
				? await request("list")
				: await request("begin", {
						device: restarting ? previous : undefined,
						exchange: { local },
					});

			if (state.opening !== attempt) {
				return;
			}

			if (target === self.id) {
				return finish("この端末自身には接続できません。");
			}

			if (resume) {
				const { known } = await request("known", { device: resume.device });

				if (state.opening !== attempt) {
					return;
				}

				if (!known) {
					return finish("登録が解除されたため再接続を中止しました。");
				}
			}
			// 取り消した要求は再送しない。利用者が同じ登録先を選び直したときだけ受付再開を待つ。

			const saved =
				restarting &&
				devices.find(
					(item) =>
						item.id === target &&
						item.key === previous.key &&
						item.binding === previous.binding,
				);
			start(role, {
				id: target ?? self.id,
				resume: saved ? { device: saved, local } : resume,
				shouldVerify,
			});
		} catch {
			if (state.opening === attempt) {
				finish("OSの鍵保管と登録情報を確認してください。");
			}
		} finally {
			if (state.opening === attempt) {
				state.opening = undefined;
			}
		}
	}

	function finish(text, { reconnecting = false, pause = false, level } = {}) {
		const interrupted = !!state.pendingRetry;
		clearTimeout(state.pendingRetry?.timer);
		state.pendingRetry = undefined;
		tray(reconnecting ? "resuming" : "idle");

		if (reconnecting) {
			state.sound?.detach();
		} else {
			state.sound?.close();
			state.sound = undefined;
		}

		const opening = state.opening;
		opening?.cancel?.();
		state.opening = undefined;
		query("#remote").textContent = "";
		query("#partner").hidden = true;
		const session = state.current;
		state.current = null;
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

		if (session) {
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
				host.native(session, "stop");
			}

			clearTimeout(session.timer);
			clearTimeout(session.wait);

			if (!reconnecting && session.channel?.readyState === "open") {
				try {
					session.channel.send(session.stop ?? '{"kind":"stop"}');
				} catch {}
			}

			for (const reader of session.readers?.values() ?? []) {
				reader.cancel().catch(() => {});
			}

			for (const player of session.players?.values() ?? []) {
				player.pause();
				player.srcObject = null;
			}

			session.peer?.close();
			session.ws.close();
		}

		query("#rate").hidden = true;
		fps.value = "30";
		query("#quality").hidden = true;
		query("#resolution").value = "auto";
		zoom.value = "100";
		scale();
		video.width = 0;
		monitor.replaceChildren();
		video.hidden =
			query("#end").hidden =
			query("#waiting").hidden =
			query("#prompt").hidden =
			query("#tools").hidden =
				true;
		actions.resetHome();
		statusText(text, level);

		if (reconnecting || pause) {
			return;
		}

		if (session) {
			state.deferredCheck?.();
		}

		if (
			state.listening &&
			(interrupted ||
				session?.device ||
				(session ?? opening)?.resume ||
				(session ?? opening)?.role === "viewer")
		) {
			query("#outcome").textContent = text;
			connect("host");
		}
	}

	async function describe(session, type, sdp) {
		const { signature } = await request("seal", {
			device: session.device,
			description: {
				type,
				sdp,
				local: session.nonce,
				remote: session.remote,
			},
		});

		if (state.current === session) {
			session.ws.send(JSON.stringify({ type, sdp, signature }));
		}
	}
}
