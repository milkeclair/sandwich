// @vitest-environment happy-dom

import { screen } from "@testing-library/react";
import { expect, it, vi } from "vitest";
import { setup } from "./tests/startup";
import { updates } from "./tests/updates";

it("Goが開始した受付はWebViewがオフラインでもすぐ引き継ぐ", async () => {
	const { events } = setup("linux");
	vi.spyOn(navigator, "onLine", "get").mockReturnValue(false);
	await updates.startListening?.("attach");
	await screen.findByText(/受付中 · まだ画面/);
	window.dispatchEvent(new Event("online"));
	expect(events.filter((event) => event === "connect")).toHaveLength(1);
});

it("本人確認を伴う新規の受信は回線復帰を待つ", async () => {
	const { events } = setup();
	vi.spyOn(navigator, "onLine", "get").mockReturnValue(false);
	await updates.startListening?.("verify");
	expect(events).not.toContain("connect");
	window.dispatchEvent(new Event("online"));
	await screen.findByText(/受付中 · まだ画面/);
});
