import type { Services } from "../sessionActions";
import type { Connection } from "../sessionState";
import type { Bridge, Update } from "../sessionTypes";

import { manual } from "./manual";
import { query } from "./query";
import { statusText } from "./status";

type PrepareOptions = {
	update: Pick<Update, "phase" | "shouldResume">;
	home: HTMLElement;
	bridge: Bridge;
	finish: Services["finish"];
};
type BindUpdatesOptions = {
	token: string;
	home: HTMLElement;
	bridge: Bridge;
	finish: Services["finish"];
	connect: Services["connect"];
};

const updateIntervalMs = 21_600_000;

function available(
	connection: Pick<Connection, "current" | "opening" | "pendingRetry">,
	home: HTMLElement,
) {
	if (connection.opening || connection.pendingRetry || home.inert) {
		return false;
	}

	const session = connection.current;

	if (!session) {
		return true;
	}

	// Android のインストーラーは更新後に Activity の再起動を保証しない。
	if (window.sandwichAndroid) {
		return false;
	}

	return (
		session.role === "host" &&
		!session.resume &&
		!session.pending &&
		!session.device &&
		!session.token &&
		!query("#waiting").hidden
	);
}

function schedule(
	connection: Pick<
		Connection,
		"current" | "deferredCheck" | "opening" | "pendingRetry"
	>,
	{
		update,
		home,
		bridge,
	}: {
		update: Pick<Update, "phase" | "enabled">;
		home: HTMLElement;
		bridge: Bridge;
	},
) {
	function check() {
		if (update.phase !== "idle") {
			return;
		}

		if (!available(connection, home)) {
			connection.deferredCheck = check;

			return;
		}

		connection.deferredCheck = undefined;
		update.phase = "checking";
		bridge.postMessage("sandwich:check");
	}

	return (hasRestarted: boolean, hasAccess = false) => {
		update.enabled = true;

		// 起動時に端末鍵を開くと、更新確認のためだけにOSの許可画面が出る。
		if (hasAccess && !hasRestarted) {
			connection.deferredCheck = check;
		} else if (!hasRestarted) {
			check();
		}

		setInterval(check, updateIntervalMs);
	};
}

function prepare(
	connection: Pick<Connection, "current">,
	{ update, home, bridge, finish }: PrepareOptions,
) {
	return () => {
		if (update.phase !== "checking") {
			return;
		}

		// 取得中に承認待ちへ進んだ場合にも、接続要求を優先する。
		if (!available(connection, home)) {
			return bridge.postMessage("sandwich:later");
		}

		update.phase = "applying";
		update.shouldResume = !!connection.current;

		if (update.shouldResume) {
			finish("更新しています…", { pause: true });
		}

		home.inert = true;
		bridge.postMessage(
			update.shouldResume ? "sandwich:resume" : "sandwich:apply",
		);
	};
}

export function bindUpdates(
	connection: Pick<
		Connection,
		"current" | "deferredCheck" | "opening" | "pendingRetry"
	>,
	{ token, home, bridge, finish, connect }: BindUpdatesOptions,
) {
	if (!token && !window.sandwichAndroid) {
		return;
	}

	const update: Update = {
		phase: "idle",
		shouldResume: false,
		enabled: false,
	};
	const finishManual = manual(connection, {
		update,
		bridge,
		available: () => available(connection, home),
	});
	window.scheduleUpdate = schedule(connection, { update, home, bridge });
	window.prepareUpdate = prepare(connection, { update, home, bridge, finish });
	window.finishUpdate = (failure) => {
		const wasApplying = update.phase === "applying";
		update.phase = "idle";
		finishManual(failure);

		if (!wasApplying) {
			return;
		}

		home.inert = false;
		statusText("更新を見送りました。");

		if (update.shouldResume) {
			connect("host");
		}
	};
	bridge?.postMessage("sandwich:ready");
}
