// @vitest-environment happy-dom

import { act, fireEvent, screen } from "@testing-library/react";
import { expect, it, vi } from "vitest";
import { clipboard } from "./clipboard";

import { record } from "./record";
import { replies } from "./replies";

import { diagnostics } from "./tests/diagnostics";

const log = diagnostics();

const isCopied = true;
const isRejected = false;
const entryLimit = 200;
it("レベルと検索条件の両方に一致する内容を表示する", () => {
	act(() => {
		record("接続を開始");
		record("接続に失敗");
		record("権限がありません");
	});
	fireEvent.change(screen.getByRole("combobox"), {
		target: { value: "エラー" },
	});
	fireEvent.change(screen.getByPlaceholderText("ログを検索"), {
		target: { value: "接続" },
	});
	expect(log()).toMatch(/^エラー .* 接続に失敗$/);
});
it("201件目が届くと最も古い1件を破棄する", () => {
	act(() => {
		record("先頭");

		for (const index of Array.from({ length: entryLimit }).keys()) {
			record(`${index} 操作中`);
		}
	});
	expect(
		log()
			?.split("\n")
			.filter((line) => line.endsWith("操作中")).length,
	).toBe(entryLimit);
	expect(log()).not.toContain("先頭");
});
it("検索欄で隠れた内容もクリアする", () => {
	act(() => record("受付中"));
	const input = screen.getByPlaceholderText("ログを検索");
	fireEvent.change(input, { target: { value: "失敗" } });
	fireEvent.click(screen.getByRole("button", { name: "クリア" }));
	fireEvent.change(input, { target: { value: "" } });
	expect(log()).toBe("");
});
it("クリップボードがない環境でコピーできないことを表示する", () => {
	vi.stubGlobal("navigator", {});
	act(() => record("接続中"));
	fireEvent.click(screen.getByRole("button", { name: "コピー" }));
	expect(screen.getByText("コピーできません")).toBeDefined();
});
it("表示中の内容だけをコピーする", async () => {
	const writeText = vi.fn().mockResolvedValue(undefined);
	vi.stubGlobal("navigator", { clipboard: { writeText } });
	act(() => {
		record("受付中");
		record("接続失敗");
	});
	fireEvent.change(screen.getByRole("combobox"), {
		target: { value: "情報" },
	});
	fireEvent.click(screen.getByRole("button", { name: "コピー" }));
	await screen.findByText("コピーしました");
	expect(writeText).toHaveBeenCalledWith(log());
});
it("デスクトップでは絞り込んだログをOSに渡して成功を待つ", async () => {
	const postMessage = vi.fn();
	clipboard({ postMessage });
	act(() => {
		record("受付中");
		record("接続失敗");
	});
	fireEvent.change(screen.getByRole("combobox"), {
		target: { value: "エラー" },
	});
	fireEvent.click(screen.getByRole("button", { name: "コピー" }));
	const request = JSON.parse(
		postMessage.mock.calls[0][0].slice("sandwich:copy:".length),
	);
	expect(request.text).toBe(log());
	expect(screen.queryByText("コピーしました")).toBeNull();
	replies.copyReply?.(request.seq, isCopied);
	await screen.findByText("コピーしました");
});
it("OSが書き込みを拒否した場合は失敗を表示する", async () => {
	clipboard({
		postMessage(message) {
			const request = JSON.parse(message.slice("sandwich:copy:".length));
			replies.copyReply?.(request.seq, isRejected);
		},
	});
	act(() => record("受付中"));
	fireEvent.click(screen.getByRole("button", { name: "コピー" }));
	await screen.findByText("コピーできません");
});
