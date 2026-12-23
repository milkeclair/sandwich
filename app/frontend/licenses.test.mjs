import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { test } from "node:test";
import { JSDOM } from "jsdom";

function openLicenses(page) {
	const { document } = new JSDOM(readFileSync(`../ui/${page}`, "utf8")).window;
	const summary = document.querySelector("details summary");
	assert.equal(summary?.textContent, "ライセンス");
	summary.click();

	return document.querySelector("details[open] pre")?.textContent;
}

test("初回設定で接続先を入力する前に全文を開ける", () => {
	assert.equal(
		openLicenses("setup.html"),
		readFileSync("../ui/THIRD_PARTY_NOTICES.txt", "utf8").replaceAll(
			"\r\n",
			"\n",
		),
	);
});

test("接続画面から同梱された全文を開ける", () => {
	assert.equal(
		openLicenses("screen.html"),
		readFileSync("../ui/THIRD_PARTY_NOTICES.txt", "utf8").replaceAll(
			"\r\n",
			"\n",
		),
	);
});

test("Macの復旧用ライブラリの通知を両画面から読める", () => {
	const notice = readFileSync("../build/licenses/rdp.txt", "utf8").replaceAll(
		"\r\n",
		"\n",
	);
	assert.ok(openLicenses("setup.html").includes(notice));
	assert.ok(openLicenses("screen.html").includes(notice));
});
