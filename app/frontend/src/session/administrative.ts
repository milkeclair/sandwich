import type { Change, Device } from "../sessionTypes";
import { statusText } from "./status";

type Controls = {
	change: Change;
	available: () => boolean | undefined;
};

export function administrativeButton(
	device: Device,
	{ change, available }: Controls,
) {
	const button = document.createElement("button");
	button.textContent = "管理操作を準備（UAC を含む）";
	button.setAttribute(
		"aria-label",
		`${device.id} の管理操作を準備（UAC を含む）`,
	);
	button.title =
		"受信を停止し、この端末の次の接続に管理操作と Windows の UAC 確認画面の操作を許可します。";
	button.onclick = async (event) => {
		if (!event.isTrusted || !available() || button.disabled) {
			return;
		}

		button.disabled = true;

		try {
			const { notice } = await change("administrative-prepare", device);

			if (available()) {
				statusText(notice ?? "管理操作の準備結果を確認できません。");
			}
		} catch {
			if (available()) {
				statusText("管理操作を準備できません。");
			}
		} finally {
			button.disabled = false;
		}
	};

	return button;
}
