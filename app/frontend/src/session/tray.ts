import type { Bridge } from "../sessionTypes";

import { query } from "./query";
export function bindTray(bridge?: Bridge) {
	return (mode: string) => {
		const end = query("#end");

		if (mode === "starting" || mode === "listening" || mode === "offline") {
			end.textContent = "受信を停止";
		} else if (mode === "resuming") {
			end.textContent = "再接続を取り消す";
		} else {
			end.textContent = "切断";
		}

		bridge?.postMessage(`sandwich:tray:${mode}`);
	};
}
