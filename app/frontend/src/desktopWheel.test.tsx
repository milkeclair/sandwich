// @vitest-environment happy-dom
import { expect, it } from "vitest";
import { open } from "./tests/panel";

const id = "11111111-2222-4333-8444-555555555555";

it("MacからWindowsの復旧画面へ1段未満の移動量を送る", async () => {
	const {
		receive,
		show,
		events,
		inputs: { video },
	} = open(id, "darwin");
	receive({ id, kind: "start", protocol: "rdp" });
	await show(2);
	video.dispatchEvent(
		new WheelEvent("wheel", { clientX: 50, clientY: 50, deltaY: 1 }),
	);
	expect(events.at(-1)).toMatchObject({
		kind: "wheel",
		generation: 2,
		y: -1,
		code: "pixel",
	});
});

it("MacからWayVNCに1段未満の移動量を送らない", async () => {
	const {
		receive,
		show,
		events,
		inputs: { video },
	} = open(id, "darwin");
	receive({ id, kind: "start", protocol: "vnc" });
	await show(2);
	video.dispatchEvent(
		new WheelEvent("wheel", { clientX: 50, clientY: 50, deltaY: 1 }),
	);
	expect(events.at(-1)).toMatchObject({ kind: "move" });
});

it("WayVNC の終了から通常共有に切り替わるまでは入力を送らない", async () => {
	const {
		receive,
		show,
		events,
		inputs: { video },
	} = open(id, "darwin");
	receive({ id, kind: "start", protocol: "vnc" });
	await show(2);
	receive({ id, kind: "end", reason: "switching" });

	const sent = events.length;
	video.dispatchEvent(
		new WheelEvent("wheel", { clientX: 50, clientY: 50, deltaY: 100 }),
	);
	expect(events).toHaveLength(sent);
	expect(video.hidden).toBe(true);
	expect(document.querySelector("#status")?.textContent).toContain(
		"切り替えています",
	);
});
