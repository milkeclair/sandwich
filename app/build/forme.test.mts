import assert from "node:assert/strict";
import { test } from "node:test";
import { accepted } from "./forme.mts";

const version = "0.5.0";
const nonce = "internal/security/keystore/tickets.go:76:17: G407: Use of hardcoded IV/nonce for encryption by passing hardcoded constant (gosec)";
const handler = "internal\\application\\signinagent\\service_windows.go:43:127  error  functions/parameterObject\r\n  3引数以上にはオブジェクト引数を使ってください。";
const result = { status: 1, stdout: "", stderr: nonce + "\n" };

test("この版で指摘がなければ通す", () => {
	assert.ok(accepted(version, { ...result, status: 0, stderr: "" }));
});
test("新版では指摘ゼロでも例外の撤去を要求する", () => {
	assert.equal(accepted("0.6.0", { ...result, status: 0, stderr: "" }), false);
});
test("旧版への変更も止める", () => {
	assert.equal(accepted("0.4.1", result), false);
});
test("標準の自動nonce生成だけを受け付ける", () => {
	assert.ok(accepted(version, result));
});
test("Windowsの2件をCRLFで受け付ける", () => {
	assert.ok(accepted(version, { ...result, stderr: nonce.replaceAll("/", "\\") + "\r\n" + handler + "\r\n" }));
});
test("他の行のG407を拒否する", () => {
	assert.equal(accepted(version, { ...result, stderr: nonce.replace(":76:", ":77:") }), false);
});
test("別の引数違反を拒否する", () => {
	assert.equal(accepted(version, { ...result, stderr: handler.replace(":43:", ":44:") }), false);
});
test("別の診断が混じれば拒否する", () => {
	assert.equal(accepted(version, { ...result, stderr: result.stderr + "other error" }), false);
});
test("同じ診断が二度出ても拒否する", () => {
	assert.equal(accepted(version, { ...result, stderr: result.stderr.repeat(2) }), false);
});
test("出力のない失敗を拒否する", () => {
	assert.equal(accepted(version, { ...result, stderr: "" }), false);
});
test("検査器の異常終了を拒否する", () => {
	assert.equal(accepted(version, { ...result, status: 2 }), false);
});
test("シグナルによる停止を拒否する", () => {
	assert.equal(accepted(version, { ...result, status: null }), false);
});
test("標準出力の追加メッセージも拒否する", () => {
	assert.equal(accepted(version, { ...result, stdout: "unexpected" }), false);
});
