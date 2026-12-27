// @vitest-environment happy-dom
import { afterEach, expect, it, vi } from "vitest";
import { consentKey } from "./sessionTypes";
import { testChannel } from "./tests/channel";

const { frame, image, incoming, message, metadata, resetChannel } = testChannel;

afterEach(resetChannel);

const pulseMs = 900;

const consentId = "12345678-1234-1234-1234-123456789012";
const consentFrame = {
	consent: 1,
	[consentKey]: consentId,
	consentFrame: 1,
	width: 1,
	height: 1,
	size: 2,
};

function consentControls() {
	document.body.innerHTML = [
		'<p id="status"></p>',
		'<p id="monitor"></p>',
		'<p id="size"></p>',
		'<select id="fps"></select>',
		'<select id="resolution"></select>',
	].join("");
}

it("通常画面が有効なときだけUAC画像の対応を一度通知する", async () => {
	vi.stubGlobal("createImageBitmap", vi.fn());
	const { wire, current } = incoming();
	await vi.advanceTimersByTimeAsync(pulseMs);
	expect(wire.send).not.toHaveBeenCalledWith('{"kind":"consent-ready"}');

	Object.assign(current, { active: true });
	await vi.advanceTimersByTimeAsync(pulseMs * 2);
	const ready = wire.send.mock.calls.filter(
		([raw]) => raw === '{"kind":"consent-ready"}',
	);
	expect(ready).toHaveLength(1);
});

it("確認画像の受信時に通常入力と描画を停止し、確認画像だけを描画する", async () => {
	consentControls();
	const first = image();
	const secure = image();
	const pending = new Promise<typeof first>((resolve) =>
		setTimeout(() => resolve(first), 1),
	);
	vi.stubGlobal(
		"createImageBitmap",
		vi.fn().mockReturnValueOnce(pending).mockResolvedValueOnce(secure),
	);
	const { wire, current, view } = incoming({
		viewer: { active: true, enabled: true },
	});
	wire.onmessage(message(frame));
	const normal = wire.onmessage(message(new ArrayBuffer(frame.size)));
	wire.onmessage(message(consentFrame));
	wire.onmessage(message(metadata));
	await wire.onmessage(message(new ArrayBuffer(consentFrame.size)));
	await vi.advanceTimersByTimeAsync(1);
	await normal;

	expect(current).toMatchObject({ consent: true, enabled: false });
	expect(view.drawImage).toHaveBeenCalledExactlyOnceWith(secure, 0, 0);
	expect(first.close).toHaveBeenCalledOnce();
	expect(view.play).not.toHaveBeenCalled();
	expect(view.activate).not.toHaveBeenCalled();
});

it("UACの画像寸法が通知と異なる場合は表示せず接続を止める", async () => {
	consentControls();
	const secure = image();
	vi.stubGlobal("createImageBitmap", vi.fn().mockResolvedValue(secure));
	const { wire, view, finish } = incoming({ viewer: { active: true } });
	wire.onmessage(message({ ...consentFrame, width: 2 }));
	await wire.onmessage(message(new ArrayBuffer(consentFrame.size)));
	expect(view.drawImage).not.toHaveBeenCalled();
	expect(secure.close).toHaveBeenCalledOnce();
	expect(finish).toHaveBeenCalledWith("画面の受信に失敗しました。");
});

it("描画前はUAC操作を送らず、描画を通知したフレームにだけ入力を送る", async () => {
	consentControls();
	vi.stubGlobal("createImageBitmap", vi.fn().mockResolvedValue(image()));
	const { wire, view } = incoming({ viewer: { active: true, enabled: true } });
	const { video } = view;
	video.tabIndex = 0;
	document.body.append(video);
	video.focus();
	const press = () =>
		video.dispatchEvent(new KeyboardEvent("keydown", { key: "Tab" }));

	wire.onmessage(message(consentFrame));
	press();
	expect(wire.send).not.toHaveBeenCalled();

	await wire.onmessage(message(new ArrayBuffer(consentFrame.size)));
	press();
	expect(wire.send.mock.calls.map(([raw]) => JSON.parse(raw))).toEqual([
		{ kind: "consent-shown", [consentKey]: consentId, consentFrame: 1 },
		{
			kind: "consent-input",
			[consentKey]: consentId,
			consentFrame: 1,
			consentAction: { kind: "key", code: "Tab" },
		},
	]);
});

it("通常画面の再描画が済むまで復帰を通知せずUAC操作も停止する", async () => {
	consentControls();
	const normal = image();
	const pending = new Promise<typeof normal>((resolve) =>
		setTimeout(() => resolve(normal), 1),
	);
	vi.stubGlobal(
		"createImageBitmap",
		vi.fn().mockResolvedValueOnce(image()).mockReturnValueOnce(pending),
	);
	const { wire, current, view } = incoming({
		viewer: { active: true, enabled: true },
	});
	view.video.tabIndex = 0;
	document.body.append(view.video);
	wire.onmessage(message(consentFrame));
	await wire.onmessage(message(new ArrayBuffer(consentFrame.size)));
	wire.send.mockClear();

	const restoring = wire.onmessage(
		message({
			consentResume: 1,
			generation: 2,
			screen: 0,
			image: "/9j/2Q==",
		}),
	);
	view.video.dispatchEvent(new KeyboardEvent("keydown", { key: "Enter" }));
	expect(wire.send).not.toHaveBeenCalled();

	await vi.advanceTimersByTimeAsync(1);
	await restoring;
	expect(view.drawImage).toHaveBeenLastCalledWith(normal, 0, 0);
	expect(wire.send).toHaveBeenCalledExactlyOnceWith(
		'{"kind":"consent-resumed","screen":0,"generation":2}',
	);
	expect(current).toMatchObject({
		generation: 2,
		consent: false,
		enabled: false,
	});
});
