export function bind(config, { service, scripts, domains }) {
	if (service === undefined) {
		return config;
	}

	if (!/^[a-z0-9][a-z0-9_-]+$/.test(service) || service === config.name) {
		throw Error("配布用には別の Worker を指定してください");
	}

	if (!scripts.some((item) => item.id === service)) {
		throw Error("配布用 Worker が見つかりません");
	}

	if (domains.some((item) => item.service === service)) {
		throw Error("配布用 Worker にカスタムドメインが設定されています");
	}

	return { ...config, services: [{ binding: "UPDATES", service }] };
}
