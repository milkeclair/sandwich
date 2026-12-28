// @vitest-environment happy-dom
import { fireEvent, screen } from "@testing-library/react";
import { expect, it } from "vitest";
import { setup } from "./tests/startup";
import { updates } from "./tests/updates";

it("手動確認は配信情報だけを問い合わせる", () => {
	const { events } = setup();
	updates.scheduleUpdate?.(true);
	fireEvent.click(screen.getByRole("button", { name: /更新を確認/ }));
	expect(events.at(-1)).toBe("inspect");
});

function inspect() {
	fireEvent.click(screen.getByRole("button", { name: /更新を確認/ }));
}

function newer() {
	updates.updateReply?.({
		outcome: "available",
		current: "v0.0.47",
		latest: "v0.0.48",
	});
}

it("最新のときは現在の版を表示する", () => {
	setup();
	inspect();
	updates.updateReply?.({ outcome: "current", current: "v0.0.47" });
	expect(screen.getByText("v0.0.47 は最新です。")).toBeTruthy();
});

it("配信先のない版では配布ページを開く", () => {
	const { events } = setup();
	inspect();
	updates.updateReply?.({ outcome: "releases" });
	expect(events.at(-1)).toBe("releases");
});

it("取得に失敗した場合は最新版と表示しない", () => {
	setup();
	inspect();
	updates.updateReply?.({ outcome: "failed", current: "v0.0.47" });
	expect(screen.getByText(/更新情報を取得できません/)).toBeTruthy();
});

it("新しい版を確認しても適用ボタンを押すまで取得しない", () => {
	const { events } = setup();
	updates.scheduleUpdate?.(true);
	inspect();
	newer();
	expect(screen.getByText(/現在 v0.0.47.*v0.0.48/)).toBeTruthy();
	expect(events).not.toContain("check");
});

it("更新を選ぶと既存の検証付き取得を一度だけ開始する", () => {
	const { events } = setup();
	updates.scheduleUpdate?.(true);
	inspect();
	newer();
	const button = screen.getByRole("button", { name: "更新する" });
	fireEvent.click(button);
	fireEvent.click(button);
	expect(events.filter((event) => event === "check")).toHaveLength(1);
});

it("受信中の版確認は受付状態を上書きしない", async () => {
	setup();
	updates.scheduleUpdate?.(true);
	window.startListening?.();
	const ready = await screen.findByText(/受付中 ·/);
	inspect();
	newer();
	expect(ready.textContent).toContain("受付中");
});

it("取得中に接続要求が届いた場合は適用しない", async () => {
	const { events, request } = setup();
	updates.scheduleUpdate?.(true);
	window.startListening?.();
	await screen.findByText(/受付中 ·/);
	inspect();
	newer();
	fireEvent.click(screen.getByRole("button", { name: "更新する" }));
	request();
	updates.prepareUpdate?.();
	expect(events.at(-1)).toBe("later");
});

it("Androidの受付中に確認できてもインストールは保留する", async () => {
	const { events } = setup("android");
	updates.scheduleUpdate?.(true);
	window.startListening?.();
	await screen.findByText(/受付中 ·/);
	inspect();
	newer();
	fireEvent.click(screen.getByRole("button", { name: "更新する" }));
	expect(events).not.toContain("check");
});

it("自動更新中に手動確認したら処理後に一度だけ実行する", () => {
	const { events } = setup();
	updates.scheduleUpdate?.(false);
	inspect();
	inspect();
	expect(events.at(-1)).toBe("check");
	updates.finishUpdate?.();
	expect(events.filter((event) => event === "inspect")).toHaveLength(1);
});

it("更新の取得時に通信が途切れたら再確認できる", () => {
	const { events } = setup();
	updates.scheduleUpdate?.(true);
	inspect();
	newer();
	fireEvent.click(screen.getByRole("button", { name: "更新する" }));
	updates.finishUpdate?.("failed");
	expect(screen.getByText(/更新情報を取得できません/)).toBeTruthy();
	inspect();
	expect(events.at(-1)).toBe("inspect");
});
