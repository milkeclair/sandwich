import { strict as assert } from "node:assert";
import { test } from "vitest";
import { keyCode } from "./keyboard";

test("WebView2で物理コードが空のaを送る", () => {
	assert.equal(keyCode({ code: "", key: "a" }), "KeyA");
});

test("大文字も同じキーに対応する", () => {
	assert.equal(keyCode({ code: "", key: "A" }), "KeyA");
});

test("物理コードが空の数字を送る", () => {
	assert.equal(keyCode({ code: "", key: "5" }), "Digit5");
});

test("文字と物理配置が異なるときは物理コードを使う", () => {
	assert.equal(keyCode({ code: "KeyQ", key: "a" }), "KeyQ");
});

test("変換中の文字からキーを推定しない", () => {
	assert.equal(keyCode({ code: "", key: "a", isComposing: true }), "");
});

test("IME処理中のProcessを変換しない", () => {
	assert.equal(keyCode({ code: "", key: "Process" }), "");
});

test("物理コードが空でも確定した記号を使う", () => {
	assert.equal(keyCode({ code: "", key: "!" }), "Symbol:!");
});

test("全角文字を変換しない", () => {
	assert.equal(keyCode({ code: "", key: "５" }), "");
});

test("Altを押したままShiftを離したときも解放を伝える", () => {
	assert.equal(
		keyCode({ type: "keyup", code: "ShiftLeft", altKey: true }),
		"ShiftLeft",
	);
});

test("Metaを押したままControlを離したときも解放を伝える", () => {
	assert.equal(
		keyCode({ type: "keyup", code: "ControlLeft", metaKey: true }),
		"ControlLeft",
	);
});

test("Altと同時に押したキーの押下は送らない", () => {
	assert.equal(keyCode({ type: "keydown", code: "KeyA", altKey: true }), "");
});

test("Metaとのショートカットは英数字への変換前に除外する", () => {
	assert.equal(
		keyCode({ type: "keydown", code: "", key: "s", metaKey: true }),
		"",
	);
});

test("JIS配列の@を文字として送る", () => {
	assert.equal(keyCode({ code: "BracketLeft", key: "@" }), "At");
});

test("Shift+2の@も同じキーになる", () => {
	assert.equal(keyCode({ code: "Digit2", key: "@" }), "At");
});

test("物理コードなしの@を送る", () => {
	assert.equal(keyCode({ code: "", key: "@" }), "At");
});

test("JISのShift+2は二重引用符", () => {
	assert.equal(keyCode({ code: "Digit2", key: '"' }), 'Symbol:"');
});

test("JISからUSに切り替えた直後の同じ物理キーを再判定する", () => {
	assert.equal(keyCode({ code: "BracketLeft", key: "@" }), "At");
	assert.equal(keyCode({ code: "BracketLeft", key: "[" }), "Symbol:[");
});

test("JISの円記号を区別する", () => {
	assert.equal(keyCode({ code: "IntlYen", key: "¥" }), "Symbol:¥");
});

test("Ctrl付きの記号は物理コードを維持する", () => {
	assert.equal(
		keyCode({ code: "BracketLeft", key: "@", ctrlKey: true }),
		"BracketLeft",
	);
});

test("変換キーは操作先のIMEをオンにする", () => {
	assert.equal(keyCode({ code: "Convert", key: "Process" }), "IMEOn");
});
test("無変換キーは操作先のIMEをオフにする", () => {
	assert.equal(keyCode({ code: "NonConvert" }), "IMEOff");
});
test("かなキーで操作先のIMEをオンにする", () => {
	assert.equal(keyCode({ code: "Lang1" }), "IMEOn");
});
test("英数キーで操作先のIMEをオフにする", () => {
	assert.equal(keyCode({ code: "Lang2" }), "IMEOff");
});
test("物理番号が空でも無変換を識別する", () => {
	assert.equal(keyCode({ code: "", key: "NonConvert" }), "IMEOff");
});
test("IMEの変換過程で生成された入力は送らない", () => {
	assert.equal(keyCode({ code: "", key: "Convert", isComposing: true }), "");
});
