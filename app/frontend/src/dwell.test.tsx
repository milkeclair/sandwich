// @vitest-environment happy-dom
import { fireEvent, screen } from "@testing-library/react";
import { expect, it, vi } from "vitest";
import { arrive } from "./monitor/arrive";
import { setup } from "./tests/monitor";

const dwellMs = 2_000;
const cooldownMs = 300;
const middle = 120;
const right = 319;

const inset = 12;
const unlock = 24;

it("端を離れると滞在時間を持ち越さない", () => {
	const { move, current } = setup();
	move(middle);
	move(right);
	vi.advanceTimersByTime(dwellMs - 1);
	move(middle);
	move(right);
	vi.advanceTimersByTime(1);
	expect(current.screen).toBe(1);
});

it("同じ辺をなぞると最後の座標で2秒後に移動する", () => {
	const { move, current, video } = setup();
	move(middle);
	move(right);
	vi.advanceTimersByTime(dwellMs - 1);
	fireEvent.pointerMove(video, {
		pointerType: "mouse",
		clientX: right,
		clientY: 0,
	});
	vi.advanceTimersByTime(1);
	expect(current).toMatchObject({ landing: { screen: 0, y: 0 } });
});

it("サイドバーに移動して映像から外れると切り替えない", () => {
	const { move, current, video } = setup();
	move(middle);
	move(right);
	fireEvent.pointerLeave(video, {
		pointerType: "mouse",
		clientX: 321,
		clientY: middle,
	});
	vi.advanceTimersByTime(dwellMs);
	expect(current.screen).toBe(1);
});

it("画面端でクリックしたら移動を取り消す", () => {
	const { move, current, video } = setup();
	video.setPointerCapture = vi.fn();
	move(middle);
	move(right);
	fireEvent.pointerDown(video, {
		pointerType: "mouse",
		clientX: right,
		clientY: middle,
		buttons: 1,
		pointerId: 1,
	});
	fireEvent.pointerUp(video, {
		pointerType: "mouse",
		clientX: right,
		clientY: middle,
		buttons: 0,
		pointerId: 1,
	});
	vi.advanceTimersByTime(dwellMs);
	expect(current.screen).toBe(1);
});

it("タブの選択は待機中でも一度ですぐに反映する", () => {
	const { move, events } = setup();
	move(middle);
	move(right);
	fireEvent.click(screen.getByRole("tab", { name: "モニター 1" }));
	const selected = () =>
		events.filter((raw) => JSON.parse(raw).kind === "select");
	expect(selected()).toHaveLength(1);
	vi.advanceTimersByTime(dwellMs);
	expect(selected()).toHaveLength(1);
});

function landed() {
	const fixture = setup();
	const { current, video } = fixture;
	Object.assign(current, {
		landing: { screen: 1, x: 1, y: 0.5, side: "left" },
	});
	arrive(current, { video, bridge: undefined });

	return fixture;
}

it("カーソルを端から12px内側に移す", () => {
	const { events } = landed();
	const width = 320;
	const maximum = 65535;
	expect(JSON.parse(events.at(-1) ?? "null").x).toBe(
		Math.round((1 - inset / width) * maximum),
	);
});

it("外へ出て戻っても24px未満なら逆戻りしない", () => {
	const { video, current, move } = landed();
	vi.advanceTimersByTime(cooldownMs);
	fireEvent.pointerLeave(video, { pointerType: "mouse" });
	move(right - inset);
	move(right);
	vi.advanceTimersByTime(dwellMs);
	expect(current.screen).toBe(1);
});

it("内側に入っても300ms以内に戻った場合は切り替えない", () => {
	const { current, move } = landed();
	move(middle);
	move(right);
	vi.advanceTimersByTime(dwellMs);
	expect(current.screen).toBe(1);
});

it("300ms経過と24pxの移動後は逆側へ戻れる", () => {
	const { current, move } = landed();
	const width = 320;
	vi.advanceTimersByTime(cooldownMs);
	move(width - unlock);
	move(right);
	vi.advanceTimersByTime(dwellMs);
	expect(current.screen).toBe(0);
});

it("左端16pxで静止したまま隣へ移る", () => {
	const { move, current } = setup();
	Object.assign(current, {
		edges: [{ side: "left", screen: 0, span: 1080, offset: -9, length: 1080 }],
	});
	const edge = 16;
	move(middle);
	move(edge);
	vi.advanceTimersByTime(dwellMs);
	expect(current.screen).toBe(0);
});

it("映像からフォーカスが外れると待機を取り消す", () => {
	const { move, current, video } = setup();
	move(middle);
	move(right);
	video.blur();
	video.focus();
	vi.advanceTimersByTime(dwellMs);
	expect(current.screen).toBe(1);
});
