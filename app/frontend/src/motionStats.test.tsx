// @vitest-environment happy-dom
import { fireEvent } from "@testing-library/react";
import { expect, it, vi } from "vitest";
import { createMetrics } from "./performance";
import { append } from "./samples/append";
import { clear } from "./samples/clear";
import { text } from "./samples/text";
import { setup } from "./tests/monitor";

const peer = { getStats: async () => new Map() };

it("移動の検出と送信を分けて記録する", async () => {
	const { current, video, move } = setup();
	const metrics = createMetrics("VP9");
	Object.assign(current, { metrics });
	vi.spyOn(document, "hasFocus").mockReturnValue(true);
	video.focus();
	const interior = 80;
	move(interior);
	await Promise.resolve();
	await metrics.read(peer);
	expect(metrics.sample).toMatchObject({
		moveWindow: 1,
		moveSeen: 1,
		moveSent: 1,
	});
});

it("映像外の移動を送信成功に含めない", async () => {
	const { current, video } = setup();
	const metrics = createMetrics("VP9");
	Object.assign(current, { metrics });
	vi.spyOn(document, "hasFocus").mockReturnValue(true);
	video.focus();
	fireEvent.pointerMove(video, {
		pointerType: "mouse",
		clientX: -10,
		clientY: 50,
	});
	await Promise.resolve();
	await metrics.read(peer);
	expect(metrics.sample).toMatchObject({
		moveSeen: 1,
		moveOutside: 1,
		moveSent: 0,
	});
});

it("ホストの結果だけを取り込み座標や文字列を保存しない", async () => {
	clear();
	const metrics = createMetrics("VP9");
	metrics.source.host = {
		moveReceived: 4,
		moveMatched: 2,
		moveFailed: 1,
		moveMismatch: 1,
		x: 1234,
		y: 5678,
		moveSeen: 90,
		moveRelay: "sensitive",
	};
	await metrics.read(peer);
	append(metrics.sample ?? {});
	const record = JSON.parse(text());
	clear();
	expect(record).toMatchObject({
		moveSeen: 0,
		moveReceived: 4,
		moveMatched: 2,
		moveFailed: 1,
		moveMismatch: 1,
	});
	expect(Object.keys(record)).not.toContain("x");
	expect(Object.keys(record)).not.toContain("y");
	expect(Object.keys(record)).not.toContain("moveRelay");
});
