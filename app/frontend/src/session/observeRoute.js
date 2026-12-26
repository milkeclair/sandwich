import { record } from "../record";

function label(kind) {
	switch (kind) {
		case "lan":
			return "LAN（推定）";
		case "wan":
			return "WAN（推定）";
		default:
			return "判定不能";
	}
}

export function observeRoute(session, route) {
	if (!Number.isSafeInteger(route?.revision) || route.revision < 1) {
		return;
	}

	const prior = session.route;

	if (prior && prior.revision >= route.revision) {
		return;
	}

	const name = label(route.kind);
	session.route = { name, revision: route.revision };

	if (!prior) {
		record(`接続経路：${name}`, "情報");

		return;
	}

	const changes = route.revision - prior.revision;
	const count = changes > 1 ? `（${changes}回）` : "";
	const change =
		prior.name === name ? `${name}で経路を再選択` : `${prior.name} → ${name}`;
	record(`接続経路が変わりました${count}：${change}`, "情報");
}
