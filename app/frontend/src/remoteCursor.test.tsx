// @vitest-environment happy-dom
import { fireEvent, screen } from "@testing-library/react";
import { expect, it } from "vitest";
import { movement } from "./session/movement";
import { query } from "./session/query";
import { remoteCursor } from "./session/remoteCursor";
import { setup } from "./tests/monitor";
import { headers } from "./viewerHeader";

const packet = { cursor: true, screen: 1, generation: 2, x: 65535, y: 0 };
function cursorView() {
	const { current, video } = setup();
	const session = Object.assign(current, { cursorSync: true });

	return { session, video, cursor: query("#hostCursor") };
}

it("映像の上端の余白を含めて相手側の位置を表示する", () => {
	const { session, video, cursor } = cursorView();
	const size = 320;
	video.getBoundingClientRect = () => new DOMRect(0, 0, size, size);
	remoteCursor(session, { video, packet });
	expect(cursor.style.transform).toBe("translate3d(320px,40px,0)");
	expect(video.style.cursor).toBe("none");
});

it("前のモニターの座標を無視する", () => {
	const { session, video, cursor } = cursorView();
	remoteCursor(session, { video, packet: { ...packet, generation: 1 } });
	expect(cursor.hidden).toBe(true);
});

it("タブを切り替えると元の矢印を消す", () => {
	const { session, video, cursor } = cursorView();
	remoteCursor(session, { video, packet });
	fireEvent.click(screen.getByRole("tab", { name: "モニター 1" }));
	expect(cursor.hidden).toBe(true);
	expect(video.style.cursor).toBe("");
});

it("Linuxの映像デコーダーを変えずに座標を渡す", () => {
	const received: string[] = [];
	const read = headers(
		{ screen: 1, generation: 2 },
		{
			notify: (raw) => received.push(raw),
			reset: () => {
				throw Error();
			},
		},
	);
	read(JSON.stringify(packet));
	expect(received).toEqual([JSON.stringify(packet)]);
});

function prediction() {
	const view = cursorView();
	const { video, session } = view;
	remoteCursor(session, { video, packet });
	const move = movement({ current: session }, { video, transmit: () => {} });
	move(new MouseEvent("pointermove", { clientX: 0, clientY: 0 }));

	return view;
}

it("移動の返信を受け取る前に手元の位置を表示する", () => {
	const { cursor } = prediction();
	expect(cursor.style.transform).toBe("translate3d(0px,0px,0)");
});

it("移動前の通知でカーソルを巻き戻さない", () => {
	const { cursor, session, video } = prediction();
	remoteCursor(session, { video, packet: { ...packet, ack: 0 } });
	expect(cursor.style.transform).toBe("translate3d(0px,0px,0)");
});

it("最新の移動を反映した相手の座標で補正する", () => {
	const { cursor, session, video } = prediction();
	remoteCursor(session, { video, packet: { ...packet, ack: 1 } });
	expect(cursor.style.transform).toBe("translate3d(320px,0px,0)");
});

it("操作先で非表示の矢印を手元の移動で再表示しない", () => {
	const { cursor, session, video } = cursorView();
	remoteCursor(session, { video, packet: { ...packet, cursor: false } });
	const move = movement({ current: session }, { video, transmit: () => {} });
	move(new MouseEvent("pointermove", { clientX: 0, clientY: 0 }));
	expect(cursor.hidden).toBe(true);
});

it("操作画面を離れたら手元の矢印だけを残す", () => {
	const { session, video, cursor } = cursorView();
	remoteCursor(session, { video, packet });
	fireEvent.blur(window);
	expect(cursor.style.visibility).toBe("hidden");
	expect(video.style.cursor).toBe("");
});

it("別のアプリへ移った後に座標が届いても相手の矢印を重ねない", () => {
	const { session, video, cursor } = cursorView();
	video.blur();
	remoteCursor(session, { video, packet });
	expect(cursor.style.visibility).toBe("hidden");
});

it("映像の拡大を解除するとスクロール範囲も戻る", () => {
	const { video } = setup();
	const zoom = query("#zoom");
	fireEvent.change(zoom, { target: { value: "150" } });
	expect(video.parentElement?.hasAttribute("data-scroll")).toBe(true);
	fireEvent.change(zoom, { target: { value: "100" } });
	expect(video.parentElement?.hasAttribute("data-scroll")).toBe(false);
});

it("相手の位置を受け取ったらタッチ用の矢印を重ねない", () => {
	const { session, video } = cursorView();
	const local = query("#touchCursor");
	local.hidden = false;
	remoteCursor(session, { video, packet });
	expect(local.hidden).toBe(true);
});

it("移動前の非表示通知で現在のカーソルを点滅させない", () => {
	const { cursor, session, video } = prediction();
	const hidden = { ...packet, cursor: false, ack: 0 };

	remoteCursor(session, { video, packet: hidden });
	expect(cursor.hidden).toBe(false);

	remoteCursor(session, { video, packet: { ...hidden, ack: 1 } });
	expect(cursor.hidden).toBe(true);
});
