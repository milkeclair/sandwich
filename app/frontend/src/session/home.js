import { version } from "../../../../signaling/src/release";
import { clipboard } from "../clipboard";
import { copyText } from "../copyText";
import { logExport } from "../Diagnostics";
import { parseId } from "./parseId";
import { query } from "./query";
import { statusText } from "./status";

const onlineTimeoutMs = 30000;
const cancellationMs = 15000;

export function bindTray(bridge) {
	return (mode) => {
		const end = query("#end");

		if (mode === "starting" || mode === "listening" || mode === "offline") {
			end.textContent = "受信を停止";
		} else if (mode === "resuming") {
			end.textContent = "再接続を取り消す";
		} else {
			end.textContent = "切断";
		}

		bridge?.postMessage("sandwich:tray:" + mode);
	};
}

export function bindHome(
	state,
	{ token, bridge, updates, transmit, tray, connect, finish },
) {
	clipboard(token ? bridge : undefined);
	updates.textContent = version + " · 更新を確認";
	updates.onclick = () => bridge.postMessage("sandwich:releases");
	query("#minimise").hidden = !bridge;
	query("#minimise").onclick = (e) => {
		if (!e.isTrusted) {
			return;
		}

		transmit("reset");
		bridge.postMessage("sandwich:minimise");
	};
	// 同梱HTMLではランタイムの準備完了を通知しないとGoからの応答が保留される。
	bridge?.postMessage("wails:runtime:ready");
	query("#receive").hidden = !bridge;
	// Android は保存先を選ぶために別画面へ移ると、操作側の接続が切れる。
	logExport(token || window.sandwichAndroid ? bridge : undefined, () =>
		Boolean(window.sandwichAndroid && state.current?.role === "viewer"),
	);
	const home = query("#home");
	function startListening(verify = false) {
		if (state.current || state.opening || state.pendingRetry || home.inert) {
			return;
		}

		if (navigator.onLine) {
			return connect("host", undefined, undefined, verify);
		}

		waitOnline(onlineTimeoutMs, verify);
	}

	function waitOnline(delayMs, verify = false) {
		const waiting = { role: "host", cancel };
		state.opening = waiting;
		tray("offline");
		home.hidden = true;
		query("#end").hidden = false;
		statusText("ネットワークの接続を待っています。");
		// WebView の判定と Go の通信可否が異なる場合もあるため、通知だけに頼らない。
		const timer = delayMs && setTimeout(resume, delayMs);
		window.addEventListener("online", resume);
		function cancel() {
			clearTimeout(timer);
			window.removeEventListener("online", resume);
		}

		function resume() {
			cancel();

			if (state.opening !== waiting) {
				return;
			}

			state.opening = undefined;
			connect("host", undefined, undefined, verify);
		}
	}
	const verifyHost = query("#verifyHost");
	verifyHost.onclick = (event) => {
		if (
			!event.isTrusted ||
			verifyHost.hidden ||
			home.inert ||
			state.opening ||
			state.pendingRetry
		) {
			return;
		}

		if (state.current && !state.current.waiting) {
			return;
		}

		if (state.current) {
			finish("本人確認に切り替えます。", { pause: true });
		}

		verifyHost.hidden = true;
		bridge?.postMessage("sandwich:verifyListening");
	};
	query("#host").onclick = (event) => {
		if (event.isTrusted && !home.inert) {
			bridge?.postMessage("sandwich:enableListening");
		}
	};
	window.listeningError = (stopping) => {
		statusText(
			stopping
				? "受信を停止しましたが、設定を保存できませんでした。次回起動時に受信が再開する可能性があります。"
				: "停止設定を解除できません。設定の保存先を確認してください。",
			"エラー",
		);
	};
	query("#join").onclick = () => {
		const id = parseId(query("#code").value);

		if (!id) {
			return statusText("端末 ID を ABCD-EFGH-JKMN の形式で入力してください。");
		}

		connect("viewer", id);
	};
	query("#copy").onclick = async () => {
		try {
			await copyText(query("#number").textContent);
			query("#copy").textContent = "コピー済み";
		} catch {
			statusText("表示された端末IDを手動でコピーしてください。");
		}
	};
	function stopSession() {
		if (!state.current && !state.opening && !state.pendingRetry) {
			return;
		}

		if (
			state.current?.role === "viewer" &&
			state.current.device &&
			!state.current.peer
		) {
			state.cancelled = {
				...state.current.device,
				until: performance.now() + cancellationMs,
			};
		}

		if (
			state.current?.waiting ||
			(!state.current?.device &&
				!state.current?.resume &&
				state.current?.role === "host") ||
			(state.opening?.role === "host" && !state.opening.resume)
		) {
			state.listening = false;
			bridge?.postMessage("sandwich:stopListening");

			return finish("受信を停止しました。");
		}

		finish("切断しました。");
	}
	query("#end").onclick = stopSession;
	query("#leave").onclick = stopSession;

	if (token) {
		window.stopSession = stopSession;
		window.listeningStopped = () => {
			state.listening = false;

			if (
				state.current?.role === "host" ||
				state.opening?.role === "host" ||
				state.pendingRetry?.role === "host"
			) {
				finish("受信を停止しました。", { pause: true });
			}
		};
	}

	return { resetHome, startListening, waitOnline };
	function resetHome() {
		home.hidden = false;
		query("#receive").hidden = !bridge;
		query("#saveEndpoint").disabled = false;
		query("#copy").textContent = "コピー";
		query("#number").textContent = "";
		query("#identity").textContent = "";
		query("#peers").replaceChildren();
		query("#tools").open = false;
		query("#size").textContent = "";
	}
}
