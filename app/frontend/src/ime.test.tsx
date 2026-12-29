// @vitest-environment happy-dom
import { fireEvent } from "@testing-library/react";
import { expect, it } from "vitest";
import { query } from "./session/query";
import { setup } from "./tests/monitor";
import { trustedClick } from "./tests/trustedClick";

it("変換キーのリピートで操作先のIMEを連打しない", () => {
	const { video, events } = setup();
	fireEvent.keyDown(video, { code: "Convert" });
	fireEvent.keyDown(video, { code: "Convert", repeat: true });
	fireEvent.keyUp(video, { code: "Convert" });
	expect(events.map((raw) => JSON.parse(raw))).toEqual([
		{ kind: "key", generation: 2, code: "IMEOn", down: true },
		{ kind: "key", generation: 2, code: "IMEOn", down: false },
	]);
});

it("無変換キーがOSで消費される端末では操作メニューからオフにできる", () => {
	const { events } = setup();
	trustedClick(query("#imeOff"));
	expect(events.map((raw) => JSON.parse(raw).code)).toEqual([
		"IMEOff",
		"IMEOff",
	]);
});
