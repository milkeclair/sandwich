import { execFileSync } from "node:child_process";

const desktop = ["ubuntu-24.04", "windows-latest", "macos-15"];

// Android でも Go は _linux.go をビルド対象にする。
function targets(path: string) {
	if (
		/^(README\.md|docs\/.*\.md|app\/frontend\/src\/.*\.(tsx?|css))$/.test(path)
	) {
		return [];
	}
	if (path.startsWith("app/android/")) {
		return ["android"];
	}
	const platform =
		/^app\/.+_(windows|darwin|linux|android)(?:_test)?\.(?:go|m|c|cpp)$/.exec(
			path,
		)?.[1];
	switch (platform) {
		case "windows":
			return ["windows-latest"];
		case "darwin":
			return ["macos-15"];
		case "linux":
			return ["ubuntu-24.04", "android"];
		case "android":
			return ["android"];
		default:
			return [...desktop, "android"];
	}
}

export function scope(paths: string[]) {
	const selected = new Set((paths.length ? paths : [""]).flatMap(targets));

	return {
		desktop: desktop.filter((os) => selected.has(os)),
		android: selected.has("android"),
	};
}

if (import.meta.main) {
	// PR の仮マージ結果を第一親と比較。移動元も検査するため削除と追加に分ける。
	const diff = execFileSync(
		"git",
		["diff", "--no-renames", "--name-only", "-z", "HEAD^1", "HEAD", "--"],
		{ encoding: "utf8", maxBuffer: 16 * 1024 * 1024 },
	);
	const plan = scope(diff.split("\0").filter(Boolean));
	console.log("desktop=" + JSON.stringify(plan.desktop));
	console.log("android=" + plan.android);
}
