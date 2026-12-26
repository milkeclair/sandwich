import { record } from "../record";
import type { Connection } from "../sessionState";
import type { Bridge, Update } from "../sessionTypes";

import { query } from "./query";

type BindInstallOptions = {
	update: Update;
	bridge: Bridge;
	available: () => boolean | undefined;
	button: HTMLButtonElement;
};

function description(reply: Record<string, string>) {
	const { current, latest } = reply;

	switch (reply.outcome) {
		case "available":
			return `現在 #${current} · 新しい版 #${latest} があります。`;
		case "current":
			return `#${current} は最新です。`;
		case "access":
			return "更新の認証を確認できません。本人確認後にもう一度お試しください。";
		case "origin":
			return "更新に使う接続先と現在の設定が異なります。";
		case "invalid":
			return "更新情報を検証できません。";
		default:
			return "更新情報を取得できません。";
	}
}

function notice(text: string, action = "") {
	query("#updateResult").hidden = !text;
	query("#updateNotice").textContent = text;
	const install = query("#installUpdate");
	install.hidden = !action;
	install.textContent = action;
}

function bindInstall(
	connection: Pick<Connection, "deferredCheck">,
	{ update, bridge, available, button }: BindInstallOptions,
) {
	const install = query("#installUpdate");
	install.onclick = () => {
		if (install.hidden || update.phase !== "idle") {
			return;
		}

		if (!update.enabled) {
			bridge.postMessage("sandwich:releases");

			return;
		}

		if (!available()) {
			notice(
				window.sandwichAndroid
					? "接続や受付を停止してから更新してください。"
					: "接続終了後に更新してください。",
				"更新する",
			);

			return;
		}

		connection.deferredCheck = undefined;
		update.requested = true;
		button.disabled = true;
		update.phase = "checking";
		notice("更新を取得しています…");
		bridge.postMessage("sandwich:check");
	};
}

export function manual(
	connection: Pick<Connection, "deferredCheck">,
	{
		update,
		bridge,
		available,
	}: {
		update: Update;
		bridge: Bridge;
		available: () => boolean | undefined;
	},
) {
	const button = query("#updates");
	bindInstall(connection, { update, bridge, available, button });

	function inspect() {
		button.disabled = true;
		notice("更新を確認中です。");

		if (update.phase !== "idle") {
			update.queued = true;

			return;
		}

		update.phase = "inspecting";
		bridge.postMessage("sandwich:inspect");
	}
	button.onclick = inspect;
	window.updateReply = (reply) => {
		if (update.phase !== "inspecting") {
			return;
		}

		update.phase = "idle";
		button.disabled = false;

		if (reply.outcome === "releases") {
			notice("");
			bridge.postMessage("sandwich:releases");

			return;
		}

		const message = description(reply);
		record(message);
		const action = update.enabled ? "更新する" : "配布ページを開く";
		notice(message, reply.outcome === "available" ? action : "");
	};

	return (failure?: string) => {
		const message = failure
			? description({ outcome: failure })
			: "更新を適用できませんでした。もう一度確認してください。";

		if (failure) {
			record(message, "エラー");
		}

		if (update.requested) {
			update.requested = false;
			button.disabled = false;
			notice(message);
		} else if (update.queued) {
			update.queued = false;
			inspect();
		}
	};
}
