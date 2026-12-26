import type { Session } from "../sessionState";

import { query } from "./query";

export function showPartner(session: Pick<Session, "device" | "email">) {
	query("#remote").textContent = [
		session.email,
		session.device?.id,
		"画面共有・遠隔操作",
	]
		.filter(Boolean)
		.join(" · ");
	query("#partner").hidden = false;
}
