import type { Services } from "../sessionActions";
import type { Device, Directory, Owned } from "../sessionTypes";

import { statusText } from "./status";

type ReceiverOptions = {
	device: Owned;
	home: HTMLElement;
	request: Services["request"];
	valid: () => boolean;
	reload: () => void;
};

type DisableOptions = {
	home: HTMLElement;
	request: Services["request"];
	device: Owned;
	valid: () => boolean;
};

function receiver(
	row: HTMLElement,
	{ device, home, request, valid, reload }: ReceiverOptions,
) {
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

function disable(
	row: HTMLElement,
	{ home, request, device, valid }: DisableOptions,
) {
	return async (event: MouseEvent) => {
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

function removal(row: HTMLElement, options: Directory & { device: Owned }) {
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
		confirm.textContent = `${options.device.id} を失効`;
		confirm.onclick = disable(row, options);
		button.hidden = true;
		row.append(warning, cancel, confirm);
	};
}

export function entry(
	device: Readonly<Owned>,
	{ self, actions }: { self: Pick<Device, "key">; actions: Directory },
) {
	const row = document.createElement("article");
	const info = document.createElement("div");
	const time = document.createElement("small");
	info.textContent = [device.name, device.id].filter(Boolean).join(" · ");
	time.textContent = `最終認証 ${new Date(device.seen).toLocaleString("ja-JP")}`;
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
