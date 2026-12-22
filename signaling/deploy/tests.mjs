import assert from "node:assert/strict";
import { test } from "node:test";
import {
	application,
	bind,
	inspect,
	settings,
	verifyPolicy,
} from "./settings.mjs";
import { verify } from "./verify.mjs";

const env = {
	SANDWICH_DOMAIN: "desk.example.org",
	SANDWICH_EMAILS: "a@example.org, b@example.org",
};
const config = settings(env);
const { name, domain } = config;
const app = application(config);
const empty = { records: [], domains: [], scripts: [], apps: [] };

const deployed = {
	records: [{}],
	domains: [{ hostname: domain, service: name, environment: "production" }],
	scripts: [{ id: name }],
	apps: [app],
};

test("新規のサブドメインには専用の Access アプリを作る", () => {
	assert.equal(inspect(config, empty), undefined);
});
test("同じ配備先と Worker は再利用する", () => {
	assert.equal(inspect(config, deployed), app);
});
test("許可するメールを Access に個別に指定する", () => {
	assert.deepEqual(app.policies[0].include, [
		{ email: { email: "a@example.org" } },
		{ email: { email: "b@example.org" } },
	]);
});
test("空の許可リストを拒否する", () => {
	assert.throws(() => settings({ SANDWICH_DOMAIN: domain }), /SANDWICH_EMAILS/);
});
test("URL をホスト名として扱わない", () => {
	assert.throws(
		() => settings({ ...env, SANDWICH_DOMAIN: "https://example.org/" }),
		/SANDWICH_DOMAIN/,
	);
});
test("既存 DNS を上書きしない", () => {
	assert.throws(() => inspect(config, { ...empty, records: [{}] }), /DNS/);
});
test("同名の未確認 Worker を上書きしない", () => {
	assert.throws(
		() => inspect(config, { ...empty, scripts: [{ id: name }] }),
		/同名/,
	);
});
test("別の Worker に紐づくホストを拒否する", () => {
	assert.throws(
		() =>
			inspect(config, {
				...empty,
				domains: [{ hostname: domain, service: "other" }],
			}),
		/別の Worker/,
	);
});
test("ワイルドカードの保護範囲に重なると停止する", () => {
	assert.throws(
		() => inspect(config, { ...empty, apps: [{ domain: "*.example.org" }] }),
		/重複/,
	);
});
test("ホストの下の個別パスを検出する", () => {
	assert.throws(
		() => inspect(config, { ...empty, apps: [{ domain: domain + "/admin" }] }),
		/重複/,
	);
});
test("既存の許可メールは順序によらず照合する", () => {
	verifyPolicy(app.policies, {
		...config,
		emails: [...config.emails].reverse(),
	});
});
test("別の許可リストを自動上書きしない", () => {
	assert.throws(
		() =>
			verifyPolicy(app.policies, { ...config, emails: ["other@example.org"] }),
		/許可条件/,
	);
});
test("追加のバイパスポリシーがある場合は停止する", () => {
	assert.throws(
		() => verifyPolicy([...app.policies, { decision: "bypass" }], config),
		/許可条件/,
	);
});
test("サブドメインの末尾にワイルドカードがある個別パスを検出する", () => {
	const apps = [{ domain: "de*.example.org/admin" }];
	assert.throws(() => inspect(config, { ...empty, apps }), /重複/);
});
test("先頭のワイルドカードは空文字にも一致する", () => {
	const apps = [{ self_hosted_domains: ["*desk.example.org"] }];
	assert.throws(() => inspect(config, { ...empty, apps }), /重複/);
});
test("公開先のサブドメインの途中にあるワイルドカードを検出する", () => {
	const apps = [{ destinations: [{ uri: "d*k.example.org" }] }];
	assert.throws(() => inspect(config, { ...empty, apps }), /重複/);
});
test("ワイルドカードを複数の階層にまたがって適用しない", () => {
	const nested = settings({ ...env, SANDWICH_DOMAIN: "desk.dev.example.org" });
	const apps = [{ domain: "*.example.org" }];
	assert.equal(inspect(nested, { ...empty, apps }), undefined);
});
test("ワイルドカード前後の固定文字列は重ねて照合しない", () => {
	const apps = [{ domain: "des*sk.example.org" }];
	assert.equal(inspect(config, { ...empty, apps }), undefined);
});

const existing = {
	...env,
	SANDWICH_WORKER: "desk-production",
	SANDWICH_POLICY: "Desktop users",
};
const legacy = settings(existing);
const previous = {
	...deployed,
	scripts: [{ id: existing.SANDWICH_WORKER }],
	domains: [
		{
			hostname: domain,
			service: existing.SANDWICH_WORKER,
			environment: "production",
		},
	],
	apps: [{ ...app, name: existing.SANDWICH_WORKER }],
};

test("既存の Worker と同名の Access アプリを照合する", () => {
	assert.equal(inspect(legacy, previous), previous.apps[0]);
});
test("Worker と名前の異なる許可ポリシーを照合する", () => {
	verifyPolicy(
		[{ ...app.policies[0], name: existing.SANDWICH_POLICY }],
		legacy,
	);
});
test("既存のポリシー名が異なる場合は停止する", () => {
	assert.throws(() => verifyPolicy(app.policies, legacy), /許可条件/);
});
test("既存構成を指定した場合は未使用ドメインに新規配備しない", () => {
	assert.throws(() => inspect(legacy, empty), /既存の配備先/);
});
test("既存の Worker 名だけでは配備しない", () => {
	assert.throws(
		() => settings({ ...env, SANDWICH_WORKER: "desk" }),
		/SANDWICH_POLICY/,
	);
});
test("既存のポリシー名だけでは配備しない", () => {
	assert.throws(
		() => settings({ ...env, SANDWICH_POLICY: "Desktop users" }),
		/SANDWICH_WORKER/,
	);
});
test("オプションとして解釈される Worker 名は拒否する", () => {
	assert.throws(
		() => settings({ ...existing, SANDWICH_WORKER: "--help" }),
		/SANDWICH_WORKER/,
	);
});
test("空白だけのポリシー名は拒否する", () => {
	assert.throws(
		() => settings({ ...existing, SANDWICH_POLICY: " " }),
		/SANDWICH_POLICY/,
	);
});

const withFiles = {
	...deployed,
	scripts: [{ id: name }, { id: "desk-files" }],
};

test("配布設定がない場合は従来の構成を維持する", () => {
	assert.equal(bind(config, undefined, deployed), config);
});

test("指定した内部サービスだけをバインドする", () => {
	assert.deepEqual(bind(config, "desk-files", withFiles).services, [
		{ binding: "UPDATES", service: "desk-files" },
	]);
});

test("仲介先を自身の配布先に指定できない", () => {
	assert.throws(() => bind(config, name, deployed), /別の Worker/);
});

test("存在しない配布先を拒否する", () => {
	assert.throws(() => bind(config, "unknown", deployed), /見つかりません/);
});

test("カスタムドメイン付きの配布先を拒否する", () => {
	const domains = [{ service: "desk-files", hostname: "public.example.org" }];
	assert.throws(
		() => bind(config, "desk-files", { ...withFiles, domains }),
		/カスタムドメイン/,
	);
});

const resume = () =>
	new Response(null, { status: 400, headers: { "Sandwich-Resume": "v1" } });

const login = () =>
	Response.redirect(
		"https://team.cloudflareaccess.com/cdn-cgi/access/login/" + domain,
	);

test("受信再開の到達性検査はCookieを付けず転送を追わない", async () => {
	const paths = [];
	await verify(domain, async (url, options) => {
		assert.equal(options.method, "GET");
		assert.equal(options.credentials, "omit");
		assert.equal(options.redirect, "manual");
		const path = new URL(url).pathname;
		paths.push(path);

		return path === "/v2/resume" ? resume() : login();
	});
	assert.ok(paths.includes("/v2/resume/"));
});

test("本人確認が受信再開の経路にも適用されていれば停止する", async () => {
	await assert.rejects(verify(domain, login), /受信再開/);
});

test("受信再開の応答はHTTPステータスだけでは判定しない", async () => {
	await assert.rejects(
		verify(domain, () => new Response(null, { status: 400 })),
		/受信再開/,
	);
});

test("所有端末一覧がAccessで保護されていなければ停止する", async () => {
	await assert.rejects(
		verify(domain, (url) => {
			if (url.endsWith("/v2/devices")) {
				return new Response(null, { status: 403 });
			}

			return url.endsWith("/v2/resume") ? resume() : login();
		}),
		/devices/,
	);
});

test("更新情報が別のホストに転送されても本人確認成功としない", async () => {
	await assert.rejects(
		verify(domain, (url) => {
			if (url.includes("/updates/")) {
				return Response.redirect("https://other.example.org/");
			}

			return url.endsWith("/v2/resume") ? resume() : login();
		}),
		/updates/,
	);
});
