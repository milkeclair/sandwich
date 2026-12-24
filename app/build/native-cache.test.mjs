import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdtempSync, mkdirSync, readFileSync, rmSync, symlinkSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { test } from "node:test";
import { fileURLToPath } from "node:url";

const script = fileURLToPath(new URL("./native-cache.mjs", import.meta.url));
function fixture(t) {
    const root = mkdtempSync(join(tmpdir(), "sandwich-native-"));
    t.after(() => rmSync(root, { force: true, recursive: true }));
    mkdirSync(join(root, "lib"));
    writeFileSync(join(root, "lib", "example.a"), "static archive");
    return root;
}
function run(operation, ...args) {
    return spawnSync(process.execPath, [script, operation, ...args], { encoding: "utf8" });
}

test("キャッシュの内容を照合して別のパスでも再利用できる", (t) => {
    const root = fixture(t);
    assert.equal(run("seal", root).status, 0);
    const target = fixture(t);
    const stage = join(target, ".build");
    mkdirSync(stage);
    mkdirSync(join(stage, "lib"));
    writeFileSync(join(stage, "lib", "example.a"), "static archive");
    writeFileSync(join(stage, "manifest.json"), readFileSync(join(root, "manifest.json")));
    const dest = join(target, "a".repeat(64));
    assert.equal(run("publish", stage, dest).status, 0);
    assert.equal(run("verify", dest).status, 0);
    assert.equal(readFileSync(join(dest, "lib", "example.a"), "utf8"), "static archive");
});

test("破損したキャッシュを拒否する", (t) => {
    const root = fixture(t);
    assert.equal(run("seal", root).status, 0);
    writeFileSync(join(root, "lib", "example.a"), "broken");
    assert.notEqual(run("verify", root).status, 0);
});

test("必要なファイルがなくなったキャッシュを拒否する", (t) => {
    const root = fixture(t);
    assert.equal(run("seal", root).status, 0);
    rmSync(join(root, "lib", "example.a"));
    assert.notEqual(run("verify", root).status, 0);
});

test("マニフェストにない追加ファイルを拒否する", (t) => {
    const root = fixture(t);
    assert.equal(run("seal", root).status, 0);
    writeFileSync(join(root, "lib", "other.a"), "unexpected archive");
    assert.notEqual(run("verify", root).status, 0);
});

test("シンボリックリンクをキャッシュに登録しない", { skip: process.platform === "win32" }, (t) => {
    const root = fixture(t);
    symlinkSync(join(root, "lib", "example.a"), join(root, "link.a"));
    assert.notEqual(run("seal", root).status, 0);
});
