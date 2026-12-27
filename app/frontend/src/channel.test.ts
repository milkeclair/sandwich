// @vitest-environment happy-dom
import { afterEach, expect, it, vi } from "vitest";
import { testChannel } from "./tests/channel";

const { frame, image, incoming, message, metadata, resetChannel } = testChannel;

afterEach(resetChannel);

it("再接続の最初の映像が届く前に操作経路が切れても再試行の可否を問い合わせる", () => {
	const { wire, retry } = incoming({ isResuming: true });
	wire.onclose();
	expect(retry).toHaveBeenCalledOnce();
});

it("初回の映像が届く前に操作経路が切れた場合は自動で再送しない", () => {
	const { wire, retry } = incoming();
	wire.onclose();
	expect(retry).not.toHaveBeenCalled();
});

it("相手の切断通知で再接続を続けない", () => {
	const { wire, retry, finish } = incoming({ isResuming: true });
	wire.onmessage(message({ stop: true }));
	wire.onclose();
	expect(finish).toHaveBeenCalledOnce();
	expect(retry).not.toHaveBeenCalled();
});

it("再接続で画面表示前に終了を通知されたら接続先の確認を案内する", () => {
	const { wire, finish } = incoming({ isResuming: true });
	wire.onmessage(message({ stop: true }));
	expect(finish).toHaveBeenCalledWith(
		"画面が表示される前に接続が終了しました。接続先で画面共有の権限とロック状態を確認してください。",
	);
});

it("最小化でタイマーが動かなくても映像の通知に応答する", () => {
	document.body.innerHTML = '<span id="rate"></span><span id="quality"></span>';
	const { wire } = incoming();
	wire.onmessage(message(metadata));
	expect(wire.send).toHaveBeenCalledWith('{"kind":"alive"}');
});

it("古い世代の映像通知では再生を始めない", () => {
	const {
		wire,
		view: { play },
	} = incoming();
	wire.onmessage(message({ ...metadata, generation: 0 }));
	expect(play).not.toHaveBeenCalled();
});

it("画面数が不正な通知を受け取ると受信を停止する", () => {
	const { wire, finish } = incoming();
	wire.onmessage(message({ ...metadata, count: 0 }));
	expect(finish).toHaveBeenCalledWith("画面の受信に失敗しました。");
});

it("分割画像は全バイトが届くまで復号しない", () => {
	const decode = vi.fn();
	vi.stubGlobal("createImageBitmap", decode);
	const { wire } = incoming();
	wire.onmessage(message(frame));
	wire.onmessage(message(new ArrayBuffer(1)));
	expect(decode).not.toHaveBeenCalled();
});

it("後から復号された古い画像は再描画せず解放する", async () => {
	const first = image();
	const latest = image();
	const {
		wire,
		view: { activate },
	} = incoming();
	const pending = new Promise<typeof first>((resolve) =>
		setTimeout(() => resolve(first), 1),
	);
	vi.stubGlobal(
		"createImageBitmap",
		vi.fn().mockReturnValueOnce(pending).mockResolvedValueOnce(latest),
	);
	wire.onmessage(message(frame));
	const previous = wire.onmessage(message(new ArrayBuffer(frame.size)));
	wire.onmessage(message(frame));
	await wire.onmessage(message(new ArrayBuffer(frame.size)));
	await vi.advanceTimersByTimeAsync(1);
	await previous;
	expect(activate).toHaveBeenCalledOnce();
	expect(first.close).toHaveBeenCalledOnce();
});

it("映像通知の到着中に描画が止まると、接続を切らず復旧を要求する", () => {
	document.body.innerHTML = '<span id="rate"></span><span id="quality"></span>';
	vi.spyOn(document, "hasFocus").mockReturnValue(true);
	vi.spyOn(document, "visibilityState", "get").mockReturnValue("visible");
	const isResuming = false;
	const freezeMs = 2000;
	const { wire, finish } = incoming({
		isResuming,
		viewer: {
			enabled: true,
			players: new Map([[0, {}]]),
			lastDrawn: 0,
		},
	});
	vi.advanceTimersByTime(freezeMs);
	wire.onmessage(message({ ...metadata, codec: "VP9" }));

	expect(wire.send).toHaveBeenCalledWith(
		'{"kind":"refresh","screen":0,"generation":1}',
	);
	expect(finish).not.toHaveBeenCalled();
});

it("表示対象の映像でだけ経路を更新する", () => {
	document.body.innerHTML = '<span id="rate"></span><span id="quality"></span>';
	const {
		wire,
		view: { play },
	} = incoming();
	wire.onmessage(message({ ...metadata, route: { kind: "wan", revision: 1 } }));
	wire.onmessage(
		message({
			...metadata,
			generation: 0,
			route: { kind: "lan", revision: 2 },
		}),
	);
	expect(play.mock.calls[0]?.[0]).toMatchObject({
		route: { name: "WAN（推定）", revision: 1 },
	});
});
