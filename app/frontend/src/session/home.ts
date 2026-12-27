import { version } from "../../../../signaling/src/release";
import { clipboard } from "../clipboard";
import { logExport } from "../logExport";
import type { Services } from "../sessionActions";
import type { Connection } from "../sessionState";
import type { Bridge } from "../sessionTypes";

import { bindJoin } from "./bindJoin";

import { query } from "./query";
import { statusText } from "./status";
import { bindStop } from "./stop";

type RuntimeOptions = {
	token: string;
	bridge: Bridge;
	updates: HTMLElement;
	transmit: Services["transmit"];
};

const onlineTimeoutMs = 30000;

function runtime(
	connection: Pick<Connection, "current">,
	{ token, bridge, updates, transmit }: RuntimeOptions,
) {
	clipboard(token ? bridge : undefined);
	const setup = query("#setup");
	setup.hidden = !window.sandwichAndroid;
	setup.onclick = (event) => {
		if (event.isTrusted && window.sandwichAndroid) {
			bridge.postMessage("sandwich:setup");
		}
	};

	updates.textContent = `${version} · 更新を確認`;
	query("#minimise").hidden = !bridge;
	query("#minimise").onclick = (event) => {
		if (!event.isTrusted) {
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
		Boolean(window.sandwichAndroid && connection.current?.role === "viewer"),
	);
}

function listening(
	connection: Pick<Connection, "current" | "opening" | "pendingRetry">,
	{
		home,
		connect,
		tray,
	}: {
		home: HTMLElement;
		connect: Services["connect"];
		tray: Services["tray"];
	},
) {
	function startListening(mode = "start") {
		if (
			connection.current ||
			connection.opening ||
			connection.pendingRetry ||
			home.inert
		) {
			return;
		}

		const shouldVerify = mode === "verify";

		// 既存の受付を引き継ぐときは、WebViewの回線判定でGoの通知を止めない。
		if (mode === "attach" || navigator.onLine) {
			return connect("host", { shouldVerify });
		}

		waitOnline(onlineTimeoutMs, shouldVerify);
	}

	function waitOnline(delayMs = 0, shouldVerify = false) {
		const waiting = { role: "host", cancel };
		connection.opening = waiting;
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

			if (connection.opening !== waiting) {
				return;
			}

			connection.opening = undefined;
			connect("host", { shouldVerify });
		}
	}

	return { startListening, waitOnline };
}

function receive(
	connection: Pick<Connection, "current" | "opening" | "pendingRetry">,
	{
		home,
		bridge,
		finish,
	}: { home: HTMLElement; bridge: Bridge; finish: Services["finish"] },
) {
	const verifyHost = query("#verifyHost");
	verifyHost.onclick = (event) => {
		if (
			!event.isTrusted ||
			verifyHost.hidden ||
			home.inert ||
			connection.opening ||
			connection.pendingRetry
		) {
			return;
		}

		if (connection.current && !connection.current.waiting) {
			return;
		}

		if (connection.current) {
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
}

export function bindHome(
	connection: Pick<
		Connection,
		"current" | "opening" | "pendingRetry" | "listening"
	>,
	options: Pick<
		Services,
		"token" | "bridge" | "updates" | "transmit" | "tray" | "connect" | "finish"
	>,
) {
	const { token, bridge, updates, transmit, tray, connect, finish } = options;
	runtime(connection, { token, bridge, updates, transmit });
	const home = query("#home");
	const { startListening, waitOnline } = listening(connection, {
		home,
		connect,
		tray,
	});
	receive(connection, { home, bridge, finish });
	bindJoin(connect);
	bindStop(connection, { token, bridge, finish });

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
