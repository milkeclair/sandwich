import { version } from "../../../../signaling/src/release";
import type { Signal } from "../sessionTypes";

export function handshake(
	msg: Pick<Signal, "type" | "version">,
	updates: HTMLElement,
) {
	if (msg.type === "challenge" || msg.type === "ready") {
		updates.textContent =
			typeof msg.version === "string" && msg.version !== version
				? "仲介先とバージョンが異なります · 更新を確認"
				: `${version} · 更新を確認`;
	}
}
