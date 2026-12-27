// @vitest-environment happy-dom

import { fireEvent, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { device } from "./tests/device";
import { listening } from "./tests/listener";
import { setup } from "./tests/startup";
import { trustedClick } from "./tests/trustedClick";

describe("共有の準備", () => {
	it("Androidでは接続要求がなくても準備できる", () => {
		const { events } = setup("android");
		trustedClick(screen.getByText("共有の準備"));
		expect(events).toContain("setup");
	});
	it("スクリプトのクリックでは設定を開かない", () => {
		const { events } = setup("android");
		fireEvent.click(screen.getByText("共有の準備"));
		expect(events).not.toContain("setup");
	});
	it("デスクトップには表示しない", async () => {
		await listening();
		expect(screen.queryByRole("button", { name: "共有の準備" })).toBeNull();
	});
});

async function androidHost() {
	const host = await listening({ platform: "android", automatic: true });
	const bridge = window.sandwichAndroid;

	if (!bridge) {
		throw Error();
	}

	const post = vi.spyOn(bridge, "postMessage");
	host.event(
		"message",
		JSON.stringify({ type: "request", device, nonce: crypto.randomUUID() }),
	);
	await screen.findByText("Androidの共有許可を待っています…");

	return { host, post };
}

it("許可待ちで切断すると同じ接続の許可を取り消す", async () => {
	const { host, post } = await androidHost();
	fireEvent.click(screen.getByRole("button", { name: "切断" }));
	expect(post).toHaveBeenCalledWith(
		`sandwich:${JSON.stringify({ kind: "stop", id: host.log.permissions[0] })}`,
	);
});

it("自動再接続中の一時停止を利用者の切断と区別する", async () => {
	const { host, post } = await androidHost();
	host.native("active");
	host.native("lost");
	expect(post).toHaveBeenCalledWith(
		`sandwich:${JSON.stringify({ kind: "retry", id: host.log.permissions[0] })}`,
	);
	fireEvent.click(screen.getByRole("button", { name: "再接続を取り消す" }));
	expect(post).toHaveBeenCalledWith("sandwich:finishRetry");
});
