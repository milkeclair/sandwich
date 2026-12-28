import type { Change, Device } from "../sessionTypes";
import { statusText } from "./status";

type Registered = Pick<Device, "id" | "key" | "binding"> & {
	administrative?: boolean;
};

type Controls = {
	change: Change;
	available: () => boolean | undefined;
	list: () => Promise<void>;
};

export function administrativePermission(
	device: Registered,
	{ change, available, list }: Controls,
) {
	const button = document.createElement("button");
	const action = device.administrative
		? "管理操作の許可を取り消す"
		: "管理操作を許可（UAC を含む）";
	button.textContent = action;
	button.setAttribute("aria-label", `${device.id} の${action}`);

	button.onclick = async (event) => {
		if (!event.isTrusted || !available() || button.disabled) {
			return;
		}

		button.disabled = true;
		try {
			const { notice } = await change(
				device.administrative
					? "administrative-revoke"
					: "administrative-allow",
				device,
			);
			await list();

			if (available() && notice) {
				statusText(notice);
			}
		} catch {
			if (available()) {
				statusText("管理操作の許可を更新できません。");
			}
		} finally {
			button.disabled = false;
		}
	};

	return button;
}
