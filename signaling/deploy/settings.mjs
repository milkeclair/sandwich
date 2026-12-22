import { createHash } from "node:crypto";
import { z } from "zod";

const minimumLabels = 3;
const suffixLength = 16;

export function hostname(value) {
	const domain = value?.trim().toLowerCase();

	if (
		!domain ||
		domain.split(".").length < minimumLabels ||
		!z.hostname().safeParse(domain).success ||
		!/^[a-z0-9.-]+$/.test(domain) ||
		domain.endsWith(".")
	) {
		throw Error("SANDWICH_DOMAIN に専用のサブドメインを指定してください");
	}

	return domain;
}

export function settings(env) {
	const domain = hostname(env.SANDWICH_DOMAIN);
	const emails = (env.SANDWICH_EMAILS ?? "")
		.split(",")
		.map((value) => value.trim());

	if (
		!emails.every((email) => z.email().safeParse(email).success) ||
		new Set(emails).size !== emails.length
	) {
		throw Error(
			"SANDWICH_EMAILS に重複のないメールをカンマ区切りで指定してください",
		);
	}

	const name = env.SANDWICH_WORKER;
	const policyName = env.SANDWICH_POLICY;

	if (name !== undefined || policyName !== undefined) {
		if (!name || !/^[a-z0-9][a-z0-9_-]*$/.test(name)) {
			throw Error("SANDWICH_WORKER に既存の Worker 名を指定してください");
		}

		if (!policyName?.trim() || policyName !== policyName.trim()) {
			throw Error("SANDWICH_POLICY に既存の許可ポリシー名を指定してください");
		}

		return { domain, emails, name, policyName };
	}

	const suffix = createHash("sha256")
		.update(domain)
		.digest("hex")
		.slice(0, suffixLength);

	return { domain, emails, name: "sandwich-" + suffix };
}

export function application({ domain, name, emails }) {
	return {
		type: "self_hosted",
		name,
		domain,
		session_duration: "24h",
		policies: [
			{
				name,
				decision: "allow",
				precedence: 1,
				include: emails.map((email) => ({ email: { email } })),
			},
		],
	};
}

export function verifyPolicy(policies, { emails, name, policyName = name }) {
	const policy = policies[0];
	const allowed = policy?.include?.map((rule) => rule.email?.email) ?? [];

	if (
		policies.length !== 1 ||
		policy.name !== policyName ||
		policy.decision !== "allow" ||
		allowed.length !== emails.length ||
		!emails.every((email) => allowed.includes(email)) ||
		policy.exclude?.length ||
		policy.require?.length
	) {
		throw Error(
			"Access の許可条件が一致しません。Access と SANDWICH_EMAILS を確認してください",
		);
	}
}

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

export function inspect(
	{ domain, name, policyName },
	{ records, domains, scripts, apps },
) {
	const route = domains.find((item) => item.hostname === domain);
	const worker = scripts.find((item) => item.id === name);
	const app = apps.find((item) => item.domain === domain);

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

	if (app && (app.name !== name || app.type !== "self_hosted")) {
		throw Error("既存の Access アプリがあります");
	}

	if (route && (!app || !worker)) {
		throw Error("配備済みの構成が一致しません");
	}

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

	return app;
}

export function bind(config, service, state) {
	if (service === undefined) {
		return config;
	}

	if (!/^[a-z0-9][a-z0-9_-]+$/.test(service) || service === config.name) {
		throw Error("配布用には別の Worker を指定してください");
	}

	if (!state.scripts.some((item) => item.id === service)) {
		throw Error("配布用 Worker が見つかりません");
	}

	if (state.domains.some((item) => item.service === service)) {
		throw Error("配布用 Worker にカスタムドメインが設定されています");
	}

	return { ...config, services: [{ binding: "UPDATES", service }] };
}
