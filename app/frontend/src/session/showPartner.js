import { query } from "./query";

export function showPartner(session) {
	query("#remote").textContent = [
		session.email,
		session.device.id,
		"画面共有・遠隔操作",
	]
		.filter(Boolean)
		.join(" · ");
	query("#partner").hidden = false;
}
