import { expect, it } from "vitest";
import { lowDelay } from "./lowDelay";

it("映像の待ち時間をゼロに設定する", () => {
	const receiver = { jitterBufferTarget: 100 };
	lowDelay(receiver);
	expect(receiver.jitterBufferTarget).toBe(0);
});

it("未対応の受信機に設定を追加しない", () => {
	const receiver = {};
	lowDelay(receiver);
	expect(receiver).not.toHaveProperty("jitterBufferTarget");
});

it("読み取り専用でも表示処理を止めない", () => {
	const receiver = Object.freeze({ jitterBufferTarget: 100 });
	expect(() => lowDelay(receiver)).not.toThrow();
});
