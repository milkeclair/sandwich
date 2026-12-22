import { query } from "./query";
import { statusText } from "./status";

export function bindDirectory(state, home, request, invalidate) {
	const peers = query("#peers");
	let revision = 0;
	function clear() {
		revision++;
		peers.replaceChildren();
	}

	function available() {
		return !state.opening && (!state.current || state.current.waiting);
	}
	query("#owned").onclick = load;
	async function load() {
		if (!available() || home.inert) {
			return;
		}

		invalidate();
		clear();
		const current = revision;
		home.inert = true;
		try {
			const { self, owned } = await request("owned");

			if (revision !== current || !available()) {
				return;
			}

			query("#verifyHost").hidden = true;
			const heading = document.createElement("h3");
			heading.textContent = "自分の端末";
			peers.append(heading);

			for (const device of owned ?? []) {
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
						bindReceiver(row, device, current);
					}
				} else {
					bindRemoval(row, device, current);
				}

				peers.append(row);
			}
		} catch {
			if (revision === current && available()) {
				peers.textContent =
					"一覧を取得できません。本人確認後にもう一度お試しください。";
				query("#verifyHost").hidden = false;
			}
		} finally {
			home.inert = false;
		}
	}

	function bindReceiver(row, device, current) {
		const button = document.createElement("button");
		button.textContent = device.receiver ? "受信登録を解除" : "受信用に登録";
		row.append(button);
		button.onclick = async (event) => {
			if (
				!event.isTrusted ||
				!available() ||
				home.inert ||
				button.disabled ||
				revision !== current
			) {
				return;
			}

			button.disabled = true;
			home.inert = true;
			try {
				await request(device.receiver ? "disable-host" : "enable-host", {
					device,
				});
			} catch {
				if (available() && revision === current) {
					statusText(
						"受信登録の変更結果を確認できません。一覧を再取得してください。",
					);
				}

				return;
			} finally {
				home.inert = false;
			}

			if (revision === current) {
				await load();
			}
		};
	}

	function bindRemoval(row, device, current) {
		const button = document.createElement("button");
		button.textContent = "失効";
		row.append(button);
		button.onclick = () => {
			if (!available() || revision !== current) {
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
			confirm.textContent = device.id + " を失効";
			confirm.onclick = async (event) => {
				if (
					!event.isTrusted ||
					!available() ||
					home.inert ||
					revision !== current
				) {
					return;
				}

				home.inert = true;
				try {
					await request("disable", { device });
					row.remove();

					if (available() && revision === current) {
						statusText("端末の登録を削除しました。");
					}
				} catch {
					if (available() && revision === current) {
						statusText("失効結果を確認できません。一覧を再取得してください。");
					}
				} finally {
					home.inert = false;
				}
			};
			button.hidden = true;
			row.append(warning, cancel, confirm);
		};
	}

	return clear;
}
