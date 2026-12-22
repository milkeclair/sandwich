import { execFileSync } from "node:child_process";
import { randomUUID } from "node:crypto";
import { readFileSync, rmSync, writeFileSync } from "node:fs";
import { application } from "./application.mjs";
import { bind } from "./bind.mjs";
import { inspect } from "./inspect.mjs";
import { settings } from "./settings.mjs";
import { verifyPolicy } from "./verifyPolicy.mjs";

const config = settings(process.env);
const { domain, emails, name } = config;
const mode = process.argv[2];

if (!["check", "deploy"].includes(mode)) {
	throw Error("check または deploy を指定してください");
}

const token = process.env.CLOUDFLARE_API_TOKEN;

if (!token) {
	throw Error("CLOUDFLARE_API_TOKEN を設定してください");
}

async function api(path, { body, method = "GET" } = {}) {
	const response = await fetch("https://api.cloudflare.com/client/v4" + path, {
		method,
		redirect: "error",
		headers: {
			Authorization: "Bearer " + token,
			"Content-Type": "application/json",
		},
		body: JSON.stringify(body),
	});
	const responseBody = await response.json();

	if (!response.ok || !responseBody.success) {
		const codes = responseBody.errors?.map((error) => error.code).join(", ");
		throw Error(
			`Cloudflare ${method} ${path.split("?")[0]} HTTP ${response.status} (${codes})`,
		);
	}

	if (responseBody.result_info?.total_pages > 1) {
		throw Error("複数ページのため既存設定を照合できません");
	}

	return responseBody.result;
}

async function findZone() {
	const labels = domain.split(".");

	while (labels.length > 2) {
		labels.shift();
		const zones = await api("/zones?name=" + labels.join("."));

		if (zones.length === 0) {
			continue;
		}

		if (zones.length !== 1 || zones[0].status !== "active") {
			throw Error("ゾーンを確認してください");
		}

		return zones[0];
	}

	throw Error(
		"対象のゾーンが見つかりません。ドメインとトークンの範囲を確認してください",
	);
}

const zone = await findZone();
const account = "/accounts/" + zone.account.id;
const apps = account + "/access/apps";
const domains = account + "/workers/domains";
const dns = "/zones/" + zone.id + "/dns_records?name=" + domain;

const inventory = {
	records: await api(dns),
	domains: await api(domains),
	scripts: await api(account + "/workers/scripts"),
	apps: await api(apps + "?per_page=100"),
};
const existing = inspect(config, inventory);
const template = JSON.parse(readFileSync("wrangler.json", "utf8"));
const worker = bind(
	{ ...template, name },
	{
		service: process.env.SANDWICH_UPDATES,
		scripts: inventory.scripts,
		domains: inventory.domains,
	},
);
const bound = inventory.domains.some((item) => item.hostname === domain);

const target =
	existing ??
	(mode === "deploy"
		? await api(apps, { method: "POST", body: application(config) })
		: null);

if (target) {
	verifyPolicy(await api(apps + "/" + target.id + "/policies"), config);
}

console.log("配備先の照合に成功しました。Worker 名は " + name + " です。");

if (mode === "check") {
	console.log(
		bound ? "既存の Worker を更新できます。" : "初回配備が可能です。",
	);
	process.exit(0);
}

// Wrangler は設定ファイルの位置を基準に src を解決する。
const filename = ".worker-" + randomUUID() + ".json";
writeFileSync(filename, JSON.stringify(worker), { flag: "wx", mode: 0o600 });
try {
	execFileSync(
		"./node_modules/.bin/wrangler",
		["deploy", "--config", filename, "--var", "EMAIL:" + emails.join(",")],
		{
			stdio: "inherit",
			env: { ...process.env, CLOUDFLARE_ACCOUNT_ID: zone.account.id },
		},
	);
} catch {
	// execFileSync の例外には引数のメール一覧が含まれる。
	throw Error("Worker の配備に失敗しました。Wrangler の出力を確認してください");
} finally {
	rmSync(filename);
}

if (!bound) {
	if (
		(await api(dns)).length ||
		(await api(domains)).some((item) => item.hostname === domain)
	) {
		throw Error("配備中にホスト名の状態が変わりました。設定を確認してください");
	}

	await api(domains, {
		method: "PUT",
		body: {
			hostname: domain,
			service: name,
			environment: "production",
			zone_id: zone.id,
		},
	});
}

console.log("配備先 https://" + domain + "/");
