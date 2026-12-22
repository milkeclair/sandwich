import assert from "node:assert/strict";
import { test } from "node:test";
import { bind } from "../bind.mjs";

const name = "desk";
const config = { name };
const deployed = { scripts: [{ id: name }], domains: [] };
const withFiles = {
	...deployed,
	scripts: [{ id: name }, { id: "desk-files" }],
};

test("配布設定がない場合は従来の構成を維持する", () => {
	assert.equal(bind(config, deployed), config);
});

test("指定した内部サービスだけをバインドする", () => {
	assert.deepEqual(
		bind(config, { ...withFiles, service: "desk-files" }).services,
		[{ binding: "UPDATES", service: "desk-files" }],
	);
});

test("仲介先を自身の配布先に指定できない", () => {
	assert.throws(
		() => bind(config, { ...deployed, service: name }),
		/別の Worker/,
	);
});

test("存在しない配布先を拒否する", () => {
	assert.throws(
		() => bind(config, { ...deployed, service: "unknown" }),
		/見つかりません/,
	);
});

test("カスタムドメイン付きの配布先を拒否する", () => {
	const domains = [{ service: "desk-files", hostname: "public.example.org" }];
	assert.throws(
		() => bind(config, { ...withFiles, domains, service: "desk-files" }),
		/カスタムドメイン/,
	);
});
