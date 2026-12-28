import { execFileSync } from "node:child_process";
import { copyFile, mkdir, readFile, writeFile } from "node:fs/promises";
import { basename } from "node:path";
import { build } from "esbuild";
import { bundleWorker } from "./worker.ts";

const tag = process.env.RELEASE_TAG || "v0.0.0";
const { outputFiles } = await build({
	entryPoints: ["src/main.tsx"],
	bundle: true,
	minify: true,
	write: false,
	outfile: "screen.js",
	globalName: "sandwichUI",
	format: "iife",
	define: {
		SANDWICH_VERSION: JSON.stringify(tag),
		"process.env.NODE_ENV": '"production"',
	},
});
await mkdir("../ui", { recursive: true });
await bundleWorker(tag);
const wizard = await build({
	entryPoints: ["src/cloud.ts"],
	globalName: "sandwichSetup",
	footer: { js: "sandwichSetup.bindCloud();" },
	bundle: true,
	minify: true,
	write: false,
	format: "iife",
});
const dialog = await readFile("cloud.html", "utf8");
await writeFile(
	"../ui/cloud.html",
	dialog.replace("CLOUD_SCRIPT", () => wizard.outputFiles[0].text),
);

for (const file of outputFiles) {
	await writeFile(`../ui/${basename(file.path)}`, file.contents);
}

// go list が go:embed の入力を確認するため、先に両画面を配置する。
const pages = ["screen.html", "setup.html"];

for (const page of pages) {
	await copyFile(page, `../ui/${page}`);
}

execFileSync(
	"go",
	["run", "-p", "1", "./build", "notices", "ui/THIRD_PARTY_NOTICES.txt"],
	{ cwd: "..", stdio: "inherit" },
);
const text = await readFile("../ui/THIRD_PARTY_NOTICES.txt", "utf8");
const escaped = text
	.replaceAll("&", "&amp;")
	.replaceAll("<", "&lt;")
	.replaceAll(">", "&gt;");
const licenses = `<details style="max-width:800px;margin:1rem auto;padding:0 3%">
<summary style="cursor:pointer">ライセンス</summary>
<pre tabindex="0" style="max-height:55vh;overflow:auto;white-space:pre-wrap;overflow-wrap:anywhere">${escaped}</pre>
</details>`;

for (const page of pages) {
	const template = await readFile(page, "utf8");
	await writeFile(
		`../ui/${page}`,
		template.replace("</html>", () => `${licenses}</html>`),
	);
}
