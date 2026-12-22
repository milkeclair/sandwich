import { query } from "./query";
import { statusText } from "./status";

function receiver(row, { device, home, request, valid, reload }) {
	const button = document.createElement("button");
	button.textContent = device.receiver ? "受信登録を解除" : "受信用に登録";
	row.append(button);
	button.onclick = async (event) => {
		if (!event.isTrusted || !valid() || home.inert || button.disabled) {
			return;
		}

		button.disabled = true;
		home.inert = true;
		try {
			await request(device.receiver ? "disable-host" : "enable-host", {
				device,
			});
		} catch {
			if (valid()) {
				statusText(
					"受信登録の変更結果を確認できません。一覧を再取得してください。",
				);
			}

			return;
		} finally {
			home.inert = false;
		}

		if (valid()) {
			await reload();
		}
	};
}

function disable(row, { home, request, device, valid }) {
	return async (event) => {
		if (!event.isTrusted || !valid() || home.inert) {
			return;
		}

		home.inert = true;
		try {
			await request("disable", { device });
			row.remove();

			if (valid()) {
				statusText("端末の登録を削除しました。");
			}
		} catch {
			if (valid()) {
				statusText("失効結果を確認できません。一覧を再取得してください。");
			}
		} finally {
			home.inert = false;
		}
	};
}

function removal(row, options) {
	const button = document.createElement("button");
	button.textContent = "失効";
	row.append(button);
	button.onclick = () => {
		if (!options.valid()) {
			return;
		}

		const warning = document.createElement("span");
		warning.textContent =
			"この登録での接続を停止します。再登録には本人確認が必要です。";
		const cancel = document.createElement("button");
		cancel.textContent = "取り消す";
		cancel.onclick = () => {
			warning.remove();
			cancel.remove();
			confirm.remove();
			button.hidden = false;
		};
		const confirm = document.createElement("button");
		confirm.textContent = options.device.id + " を失効";
		confirm.onclick = disable(row, options);
		button.hidden = true;
		row.append(warning, cancel, confirm);
	};
}

function entry(device, { self, actions }) {
	const row = document.createElement("article");
	const info = document.createElement("div");
	const time = document.createElement("small");
	info.textContent = [device.name, device.id].filter(Boolean).join(" · ");
	time.textContent =
		"最終認証 " + new Date(device.seen).toLocaleString("ja-JP");
	info.append(document.createElement("br"), time);

	if (device.receiver) {
		time.append(" · 受信登録済み");
	}

	row.append(info);

	if (device.key === self.key) {
		info.append(" · この端末");

		if (device.generation && typeof device.receiver === "boolean") {
			receiver(row, { ...actions, device });
		}
	} else {
		removal(row, { ...actions, device });
	}

	return row;
}

function show(peers, { self, owned, actions }) {
	query("#verifyHost").hidden = true;
	const heading = document.createElement("h3");
	heading.textContent = "自分の端末";
	peers.append(heading);

	for (const device of owned ?? []) {
		peers.append(entry(device, { self, actions }));
	}
}

export function bindDirectory(connection, { home, request, clear }) {
	const peers = query("#peers");

	function available() {
		return (
			!connection.opening && (!connection.current || connection.current.waiting)
		);
	}

	async function load() {
		if (!available() || home.inert) {
			return;
		}

		const isCurrent = clear();
		const valid = () => isCurrent() && available();
		home.inert = true;
		try {
			const { self, owned } = await request("owned");

			if (valid()) {
				show(peers, {
					self,
					owned,
					actions: { home, request, valid, reload: load },
				});
			}
		} catch {
			if (valid()) {
				peers.textContent =
					"一覧を取得できません。本人確認後にもう一度お試しください。";
				query("#verifyHost").hidden = false;
			}
		} finally {
			home.inert = false;
		}
	}

	query("#owned").onclick = load;
}
