function matchesHost(domain, host) {
	const labels = domain.split(".");
	const pattern = host.split("/")[0].toLowerCase().split(".");

	if (labels.length !== pattern.length) {
		return false;
	}

	return pattern.every((part, index) => {
		const label = labels[index];
		const [prefix, suffix] = part.split("*");

		if (suffix === undefined) {
			return label === part;
		}

		return (
			label.length >= prefix.length + suffix.length &&
			label.startsWith(prefix) &&
			label.endsWith(suffix)
		);
	});
}

function checkOverlap(apps, { app, domain }) {
	for (const item of apps) {
		const hosts = [
			item.domain,
			...(item.self_hosted_domains ?? []),
			...(item.destinations ?? []).map((dest) => dest.uri),
		];

		for (const host of hosts) {
			if (!host) {
				continue;
			}

			if (host === domain && item === app) {
				continue;
			}

			if (matchesHost(domain, host)) {
				throw Error("既存の Access 設定とホスト名が重複します");
			}
		}
	}
}

function checkRoute(
	{ name, domain, policyName },
	{ route, worker, records, domains },
) {
	if (policyName && !route) {
		throw Error("既存の配備先が見つかりません");
	}

	if (route && (route.service !== name || route.environment !== "production")) {
		throw Error("別の Worker がこのホスト名を使用しています");
	}

	if (!route && records.length) {
		throw Error("既存の DNS レコードがあります");
	}

	if (worker && !route) {
		throw Error("同名の Worker があります。配備先を照合してください");
	}

	if (
		domains.some((item) => item.service === name && item.hostname !== domain)
	) {
		throw Error("この Worker には別のドメインも設定されています");
	}
}

export function inspect(
	{ domain, name, policyName },
	{ records, domains, scripts, apps },
) {
	const route = domains.find((item) => item.hostname === domain);
	const worker = scripts.find((item) => item.id === name);
	const app = apps.find((item) => item.domain === domain);

	checkRoute({ name, domain, policyName }, { route, worker, records, domains });

	if (app && (app.name !== name || app.type !== "self_hosted")) {
		throw Error("既存の Access アプリがあります");
	}

	if (route && (!app || !worker)) {
		throw Error("配備済みの構成が一致しません");
	}

	checkOverlap(apps, { app, domain });

	return app;
}
