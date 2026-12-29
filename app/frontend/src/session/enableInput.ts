import type { Session } from "../sessionState";

export function enableInput(
	session: Pick<Session, "enabled" | "inputSince" | "moveId" | "fraction">,
) {
	// WebViewの配送待ちの入力と同じ時計で、画面を操作可能にした時点を記録する。
	session.inputSince = new Event("shown").timeStamp;
	session.moveId = undefined;
	session.fraction = undefined;
	session.enabled = true;
}
