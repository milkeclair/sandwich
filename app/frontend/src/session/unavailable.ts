import type { View } from "../sessionActions";
import { bindJoin } from "./bindJoin";
import { statusText } from "./status";
import { bindViewport } from "./viewport";

export function bindUnavailable({ video, zoom }: Pick<View, "video" | "zoom">) {
	bindJoin(() => statusText("アプリとの接続を確認してください。"));
	bindViewport(
		{ current: null },
		{ video, zoom, transmit: () => {}, finish: () => {} },
	);
}
