import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { Window } from "happy-dom";
import { test } from "vitest";

function openLicenses(page: string) {
	const view = new Window();
	const document = new view.DOMParser().parseFromString(
		readFileSync(`../ui/${page}`, "utf8"),
		"text/html",
	);
	const summary = document.querySelector("details summary");
	assert.ok(summary instanceof view.HTMLElement);
	assert.equal(summary.textContent, "ライセンス");
	summary.click();

	const text = document.querySelector("details[open] pre")?.textContent;
	assert.ok(text);

	view.close();

	return text;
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
