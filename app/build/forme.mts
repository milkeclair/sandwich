import { spawnSync } from "node:child_process";
import { createHash } from "node:crypto";
import { readFileSync, realpathSync } from "node:fs";
import { join } from "node:path";

// #960。対象ファイルが変わったら、同じ行の同じ診断でも再評価する。
const tickets = "internal/security/keystore/tickets.go";
const service = "internal/application/signinagent/service_windows.go";
const nonce = ":76:17: G407: Use of hardcoded IV/nonce for encryption by passing hardcoded constant (gosec)";
const handler = ":43:127  error  functions/parameterObject\n  3引数以上にはオブジェクト引数を使ってください。";

function matches(file: string, hash: string) {
	return createHash("sha256").update(readFileSync(file)).digest("hex") === hash;
}

function known(stderr: string) {
	const output = stderr.replaceAll("\r\n", "\n").replaceAll("\\", "/").replace(/\n$/, "");
	const first = output.split("\n", 1)[0];
	const lines = [];

	// macOSの一時展開では /private/var と /var が同じファイルを指す。
	if (first.endsWith(nonce)) {
		const file = first.slice(0, -nonce.length);
		if (realpathSync(file) !== realpathSync(tickets) ||
			!matches(tickets, "d10f66eec0e1d91ab2fd777881f244ad4f61df0497377f0849901368698a66d5")) {
			return false;
		}
		lines.push(first);
	}

	if (output.endsWith(service + handler) &&
		matches(service, "7a6670f4516dfd212ef65fe19f42a383e55483094412767df3b01b3f69cd02a0")) {
		lines.push(service + handler);
	}

	return lines.length > 0 && lines.join("\n") === output;
}

export function accepted(version: string, result: {
	status: number | null;
	stdout: string;
	stderr: string;
	error?: Error;
}) {
	if (version !== "0.5.0" || result.error || result.status === null) {
		return false;
	}
	return result.status === 0 ||
		(result.status === 1 && !result.stdout && known(result.stderr));
}

if (import.meta.main === undefined) throw Error("Node.js 24 LTS 以降が必要です");
if (import.meta.main) {
	const dir = "frontend/node_modules/@milkeclair/forme";
	const { version } = JSON.parse(readFileSync(join(dir, "package.json"), "utf8"));
	if (version !== "0.5.0") {
		console.error("forme の版が変わりました。build/forme.mts の例外を削除し、frontend/node_modules/.bin/forme check go で再検査してください（#960）。");
		process.exit(1);
	}
	const result = spawnSync(process.execPath, [join(dir, "dist/forme.js"), "check", "go"], {
		encoding: "utf8",
	});
	process.stdout.write(result.stdout ?? "");
	process.stderr.write(result.stderr ?? "");
	if (result.error) throw result.error;
	if (!accepted(version, result)) {
		process.exitCode = 1;
	} else if (result.status === 1) {
		console.error("forme 0.5.0 の確認済み指摘のみを許容しました（#960）。");
	}
}
