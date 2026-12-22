import assert from "node:assert/strict";
import { test } from "node:test";
import { verify } from "../routes.mjs";

const domain = "desk.example.org";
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
