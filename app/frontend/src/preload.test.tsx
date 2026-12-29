// @vitest-environment happy-dom
import { fireEvent, screen } from "@testing-library/react";
import { expect, it, vi } from "vitest";
import { receivePreview } from "./monitor/receivePreview";
import { channel } from "./session/channel";
import { setup } from "./tests/monitor";
import { headers } from "./viewerHeader";

const middle = 120;
const right = 319;
const previewDelayMs = 1_800;
const remainingMs = 200;
const expiry = 500;

const packet = { previewId: 1, screen: 0, generation: 2, image: "YQ==" };
const bytes = JSON.stringify(packet).length;

function ready() {
	const { current, events, move } = setup();
	Object.assign(current.header, { preview: true });
	const bitmap = { width: 320, height: 180, close: vi.fn() };
	vi.stubGlobal("createImageBitmap", vi.fn().mockResolvedValue(bitmap));

	return { current, events, move, bitmap };
}

function startPreview(move: (x: number) => void) {
	move(middle);
	move(right);
	vi.advanceTimersByTime(previewDelayMs);
}

function hover() {
	const tab = screen.getByRole("tab", { name: "モニター 1" });
	fireEvent.pointerOver(tab, { pointerType: "mouse" });

	return tab;
}

it("移動を確定するまでは表示も入力先も変えない", async () => {
	const { move, current, events } = ready();
	startPreview(move);
	await receivePreview(current, { header: packet, length: bytes });
	vi.advanceTimersByTime(remainingMs - 1);
	expect(events).not.toContain("draw");
	expect(current).toMatchObject({ screen: 1, enabled: true });
});

it("同じ端では一度だけ先読みし2秒で描画しても通常映像まで入力を止める", async () => {
	const { move, current, events, bitmap } = ready();
	startPreview(move);
	move(right);
	await receivePreview(current, { header: packet, length: bytes });
	vi.advanceTimersByTime(remainingMs);
	expect(
		events.filter((entry) => entry.includes('"kind":"preview"')),
	).toHaveLength(1);
	expect(events).toContain("draw");
	expect(current).toMatchObject({
		screen: 0,
		enabled: false,
		preloads: { requests: 1, hits: 1, bytes },
	});
	expect(bitmap.close).toHaveBeenCalledOnce();
});

it("タブから離れれば画像を解放して次の選択に流用しない", async () => {
	const { current, events, bitmap } = ready();
	const tab = hover();
	await receivePreview(current, { header: packet, length: bytes });
	fireEvent.pointerOut(tab);
	fireEvent.click(tab);
	expect(bitmap.close).toHaveBeenCalledOnce();
	expect(events).not.toContain("draw");
});

it("タブ選択時は2秒を待たず描画する", async () => {
	const { current, events } = ready();
	const tab = hover();
	await receivePreview(current, { header: packet, length: bytes });
	fireEvent.click(tab);
	expect(events).toContain("draw");
});

it("端から離れた後に復号された画像を解放する", async () => {
	const { move, current, bitmap } = ready();
	startPreview(move);
	const decoding = receivePreview(current, { header: packet, length: bytes });
	move(middle);
	await decoding;
	expect(bitmap.close).toHaveBeenCalledOnce();
});

it("古い要求の応答が同じモニターに届いても表示しない", async () => {
	const { current, events } = ready();
	fireEvent.pointerOut(hover());
	const tab = hover();
	await receivePreview(current, { header: packet, length: bytes });
	fireEvent.click(tab);
	expect(events).not.toContain("draw");
});

it("タブ上で期限が切れたら通常の切り替えを行う", async () => {
	const { current, events } = ready();
	const tab = hover();
	await receivePreview(current, { header: packet, length: bytes });
	vi.advanceTimersByTime(expiry);
	fireEvent.click(tab);
	expect(events).not.toContain("draw");
	expect(current.screen).toBe(0);
});

it("送信待ちがある場合は要求を出さない", () => {
	const { current, events } = ready();
	Object.assign(current.channel, { bufferedAmount: 1 });
	hover();
	expect(events).toEqual([]);
});

it("Linuxの先読みは表示中のデコーダーを切り替えない", () => {
	const reset = vi.fn();
	const notify = vi.fn();
	const header = headers({ generation: 2, screen: 1 }, { notify, reset });
	header(JSON.stringify(packet));
	expect(reset).not.toHaveBeenCalled();
	expect(notify).toHaveBeenCalledWith(JSON.stringify(packet));
});

it("先読み未対応ならタブの通過で要求を送らない", () => {
	const { events } = setup();
	hover();
	expect(events).toEqual([]);
});

it("先読みの復号に失敗しても本来の移動要求を送る", async () => {
	const { current, events } = ready();
	const tab = hover();
	vi.stubGlobal("createImageBitmap", vi.fn().mockRejectedValue(Error()));
	await receivePreview(current, { header: packet, length: bytes });
	fireEvent.click(tab);
	expect(events.some((entry) => entry.includes('"kind":"select"'))).toBe(true);
});

it("解像度の変更後は先読み済み画像を破棄する", async () => {
	const { current, bitmap, events } = ready();
	hover();
	await receivePreview(current, { header: packet, length: bytes });
	const resolution = document.querySelector("#resolution");

	if (!resolution) {
		throw Error("解像度の選択欄がありません");
	}

	fireEvent.change(resolution, { target: { value: "720" } });
	expect(bitmap.close).toHaveBeenCalledOnce();
	expect(events).not.toContain("draw");
});

it("通信経路から届く静止画では通常映像のヘッダーを上書きしない", async () => {
	const { current, events } = ready();
	const wire = Object.assign(current.channel, { onmessage: vi.fn() });
	const finish = vi.fn();
	const receive = channel(
		{ current },
		{
			finish,
			platform: "darwin",
			token: "",
			retry: vi.fn(),
			activate: vi.fn(),
			adapt: vi.fn(),
			play: vi.fn(),
			fps: document.createElement("select"),
			video: document.createElement("canvas"),
		},
	);
	receive(current, wire);
	Object.assign(current, { generation: 2, screen: 1 });
	const tab = hover();
	const payload = "data" satisfies keyof MessageEvent;
	await wire.onmessage({ [payload]: JSON.stringify(packet) });
	fireEvent.click(tab);
	expect(events).toContain("draw");
	expect(current.header.screen).toBe(1);
	expect(finish).not.toHaveBeenCalled();
});

it("先読み前に端を離れると要求を送らない", () => {
	const { move, events } = ready();
	move(middle);
	move(right);
	vi.advanceTimersByTime(previewDelayMs - 1);
	move(middle);
	vi.advanceTimersByTime(remainingMs + 1);
	expect(events.some((raw) => raw.includes('"kind":"preview"'))).toBe(false);
});
