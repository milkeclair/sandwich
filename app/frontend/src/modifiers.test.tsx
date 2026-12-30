// @vitest-environment happy-dom
import { fireEvent } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { setup } from "./tests/monitor";
import { resetMac } from "./tests/resetMac";

afterEach(resetMac);

function desktop() {
	const view = setup({ postMessage: vi.fn() });
	Object.assign(view.current.header, { keyPlatform: "windows" });
	vi.spyOn(document, "hasFocus").mockReturnValue(true);
	view.video.focus();
	view.events.length = 0;

	return view;
}

it("Optionを押したままの文字もWindowsへ送る", () => {
	const { video, events } = desktop();
	fireEvent.keyDown(video, { code: "AltLeft", altKey: true });
	fireEvent.keyDown(video, { code: "KeyA", altKey: true, key: "å" });
	fireEvent.keyUp(video, { code: "KeyA", altKey: true });
	fireEvent.keyUp(video, { code: "AltLeft" });
	expect(events.map((raw) => JSON.parse(raw).code)).toEqual([
		"AltLeft",
		"KeyA",
		"KeyA",
		"AltLeft",
	]);
});

it("Commandの解放でWebKitから届かなかった文字の解放も補う", () => {
	const { video, events } = desktop();
	fireEvent.keyDown(video, { code: "MetaLeft", metaKey: true });
	fireEvent.keyDown(video, { code: "KeyC", metaKey: true });
	fireEvent.keyUp(video, { code: "MetaLeft" });
	fireEvent.keyUp(video, { code: "KeyC" });
	expect(events.map((raw) => JSON.parse(raw))).toMatchObject([
		{ code: "ControlLeft", down: true },
		{ code: "KeyC", down: true },
		{ code: "KeyC", down: false },
		{ code: "ControlLeft", down: false },
	]);
});

it("右Controlを右Windowsキーとして押して離す", () => {
	const { video, events } = desktop();
	fireEvent.keyDown(video, { code: "ControlRight", ctrlKey: true });
	fireEvent.keyUp(video, { code: "ControlRight" });
	expect(events.map((raw) => JSON.parse(raw).code)).toEqual([
		"MetaRight",
		"MetaRight",
	]);
});

it("Windows以外の接続ではControlを維持する", () => {
	const { current, video, events } = desktop();
	Object.assign(current.header, { keyPlatform: "darwin" });
	fireEvent.keyDown(video, { code: "ControlLeft", ctrlKey: true });
	expect(JSON.parse(events[0]).code).toBe("ControlLeft");
});

function fromWindows() {
	const view = setup(undefined, "windows");
	Object.assign(view.current.header, { keyPlatform: "darwin" });
	vi.spyOn(document, "hasFocus").mockReturnValue(true);
	view.video.focus();
	view.events.length = 0;

	return view;
}

it("WindowsのCtrlをMacのCommandとして送る", () => {
	const { video, events } = fromWindows();
	fireEvent.keyDown(video, { code: "ControlLeft", ctrlKey: true });
	fireEvent.keyUp(video, { code: "ControlLeft" });
	expect(events.map((raw) => JSON.parse(raw).code)).toEqual([
		"MetaLeft",
		"MetaLeft",
	]);
});

it("右WindowsキーをMacの右Controlとして送る", () => {
	const { video, events } = fromWindows();
	fireEvent.keyDown(video, { code: "MetaRight", metaKey: true });
	expect(JSON.parse(events[0]).code).toBe("ControlRight");
});

it("WebView2で物理コードのない右Altも右Optionとして扱う", () => {
	const { video, events } = fromWindows();
	fireEvent.keyDown(video, { code: "", key: "Alt", location: 2, altKey: true });
	expect(events.map((raw) => JSON.parse(raw).code)).toEqual(["AltRight"]);
});
