import { option } from "../option";
import type { Services } from "../sessionActions";
import type { Connection } from "../sessionState";
import type { Change, Device } from "../sessionTypes";

import { administrativeButton } from "./administrative";
import { administrativePermission } from "./administrativePermission";
import { peerNames } from "./peerNames";
import { query } from "./query";
import { statusText } from "./status";

type EntryOptions = {
	name?: string;
	change: Change;
	connect: Services["connect"];
	available: () => boolean | undefined;
	list: () => void;
};
type BindRegisteredOptions = {
	clear: () => () => boolean;
	request: Services["request"];
	connect: Services["connect"];
	change: Change;
};

function permission(
	device: Device,
	{
		available,
		change,
	}: { available: () => boolean | undefined; change: Change },
) {
	const mode = document.createElement("select");
	mode.setAttribute("size", "2");
	mode.setAttribute("aria-label", `${device.id} からの遠隔操作`);
	mode.add(option("毎回確認", "confirm"));
	mode.add(option("自動許可", "auto"));
	mode.disabled = !device.binding;

	if (!device.binding) {
		mode.title = "次の接続で9桁のコードを照合してください。";
	}

	mode.value = device.automatic ? "auto" : "confirm";
	mode.onchange = async (event) => {
		if (!event.isTrusted || !available()) {
			return;
		}

		mode.disabled = true;

		try {
			if (mode.value !== "auto" && mode.value !== "confirm") {
				throw Error();
			}

			await change(mode.value, device);
			device.automatic = mode.value === "auto";
			statusText("承認設定を保存しました。");
		} catch {
			mode.value = device.automatic ? "auto" : "confirm";
			statusText("承認設定を変更できません。");
		} finally {
			mode.disabled = false;
		}
	};

	return mode;
}

function entry(
	device: Device,
	{ name, change, connect, available, list }: EntryOptions,
) {
	const row = document.createElement("article");
	const join = document.createElement("button");
	join.textContent = device.id;
	join.onclick = () => connect("viewer", { id: device.id });
	const label = document.createElement("small");
	label.textContent = name || "名前未設定";
	const remove = document.createElement("button");
	remove.textContent = "登録解除";
	remove.onclick = async () => {
		if (!available()) {
			return;
		}

		try {
			await change("revoke", device);
			await list();
		} catch {
			statusText("登録を解除できません。");
		}
	};

	row.append(join, label, permission(device, { change, available }), remove);

	return { row, device, label };
}

export function bindRegistered(
	connection: Pick<
		Connection,
		"current" | "deferredCheck" | "opening" | "administrative"
	>,
	{ clear, request, connect, change }: BindRegisteredOptions,
) {
	const available = () => !connection.current || connection.current.waiting;

	async function list() {
		const isCurrent = clear();
		const { self, devices } = await request("list");

		if (!available() || !isCurrent()) {
			return;
		}

		query("#self").textContent = `この端末 ${self.id}`;
		const peers = query("#peers");

		if (!devices.length) {
			peers.textContent = "登録済みの端末はありません。";

			return;
		}

		const rows = devices.map((device) => {
			const item = entry(device, {
				name: device.name,
				change,
				connect,
				available,
				list,
			});

			if (connection.administrative && device.binding) {
				item.row.insertBefore(
					administrativePermission(device, { change, available, list }),
					item.row.lastChild,
				);
				item.row.insertBefore(
					administrativeButton(device, { change, available }),
					item.row.lastChild,
				);
			}

			return item;
		});
		peers.append(...rows.map(({ row }) => row));
		void peerNames(request, rows);
	}
	query("#devices").onclick = async () => {
		try {
			await list();
			connection.deferredCheck?.();

			if (!connection.current && !connection.opening) {
				statusText("登録情報を読み込みました。");
			}
		} catch {
			if (!connection.current && !connection.opening) {
				statusText("端末鍵か登録情報を読み込めません。");
			}
		}
	};
}
