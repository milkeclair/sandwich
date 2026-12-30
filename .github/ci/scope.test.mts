import { deepEqual } from "node:assert/strict";
import { test } from "node:test";
import { scope } from "./scope.mts";

const all = {
	desktop: ["ubuntu-24.04", "windows-latest", "macos-15"],
	android: true,
};

test("説明とUIのみなら共通検査だけ実行", () => {
	deepEqual(scope(["README.md", "docs/build.md", "app/frontend/src/App.tsx"]), {
		desktop: [],
		android: false,
	});
});

test("Windowsのテストだけを変更", () => {
	deepEqual(scope(["app/internal/device/input/modifiers_windows_test.go"]), {
		desktop: ["windows-latest"],
		android: false,
	});
});

test("Macの入力とUIを同時に変更", () => {
	deepEqual(
		scope(["app/control_darwin.m", "app/frontend/src/session/bindIme.ts"]),
		{ desktop: ["macos-15"], android: false },
	);
});

test("Linuxの変更はAndroidでも検査", () => {
	deepEqual(scope(["app/tray_linux.go"]), {
		desktop: ["ubuntu-24.04"],
		android: true,
	});
});

test("AndroidのJava変更", () => {
	deepEqual(scope(["app/android/java/com/wails/app/Share.java"]), {
		desktop: [],
		android: true,
	});
});

test("移動元と移動先の両方を検査", () => {
	deepEqual(scope(["app/old_windows.go", "app/new_darwin.go"]), {
		desktop: ["windows-latest", "macos-15"],
		android: false,
	});
});

test("共通処理を含む変更", () => {
	deepEqual(scope(["app/main.go", "app/control_darwin.go"]), all);
});

test("未知の変更は全環境", () => {
	deepEqual(scope([".github/workflows/verify.yml"]), all);
});

test("差分が空でも全環境", () => {
	deepEqual(scope([]), all);
});
