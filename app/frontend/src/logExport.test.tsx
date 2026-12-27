// @vitest-environment happy-dom

import { act, fireEvent, screen } from "@testing-library/react";
import { expect, it, vi } from "vitest";
import { logExport } from "./logExport";

import { record } from "./record";
import { replies } from "./replies";
import { append as addSample } from "./samples/append";
import { text as samples } from "./samples/text";

import { diagnostics } from "./tests/diagnostics";

const log = diagnostics();

it("保存先を選ぶ間に届いた行を含めず、絞り込み結果だけを渡す", () => {
	const postMessage = vi.fn();
	logExport({ postMessage });
	act(() => {
		record("受付中");
		record("接続失敗");
	});
	fireEvent.change(screen.getByRole("combobox"), {
		target: { value: "エラー" },
	});
	const displayed = log();
	fireEvent.click(screen.getByRole("button", { name: "保存" }));
	act(() => record("接続失敗"));
	expect(postMessage).toHaveBeenCalledWith(`sandwich:save:${displayed}`);
	expect(document.querySelector("small")?.textContent).toBe("");
	act(() => replies.saveReply?.("saved"));
	expect(screen.getByText("保存しました")).toBeDefined();
});
it("保存を取り消すと成功を表示せずに再試行できる", () => {
	const postMessage = vi.fn();
	logExport({ postMessage });
	act(() => record("接続中"));
	const save = screen.getByRole("button", { name: "保存" });
	fireEvent.click(save);
	fireEvent.click(save);
	expect(postMessage).toHaveBeenCalledTimes(1);
	act(() => replies.saveReply?.("cancelled"));
	expect(document.querySelector("small")?.textContent).toBe("");
	fireEvent.click(save);
	expect(postMessage).toHaveBeenCalledTimes(2);
	act(() => replies.saveReply?.("cancelled"));
});
it("書き込めなかった場合はコピーの通知を保存失敗に変える", async () => {
	vi.stubGlobal("navigator", {
		clipboard: { writeText: vi.fn().mockResolvedValue(undefined) },
	});
	logExport({ postMessage: vi.fn() });
	act(() => record("接続中"));
	fireEvent.click(screen.getByRole("button", { name: "コピー" }));
	await screen.findByText("コピーしました");
	fireEvent.click(screen.getByRole("button", { name: "保存" }));
	act(() => replies.saveReply?.("failed"));
	expect(document.querySelector("small")?.textContent).toBe("保存できません");
});
it("Androidから操作中は保存先を開かず、切断後に同じログを渡す", () => {
	const postMessage = vi.fn();
	const session = { isViewing: true };
	logExport({ postMessage }, () => session.isViewing);
	act(() => record("接続中"));
	const text = log();
	const save = screen.getByRole("button", { name: "保存" });
	fireEvent.click(save);
	expect(postMessage).not.toHaveBeenCalled();
	session.isViewing = false;
	fireEvent.click(save);
	expect(postMessage).toHaveBeenCalledWith(`sandwich:save:${text}`);
	act(() => replies.saveReply?.("cancelled"));
});
it("保存ボタンを押すと表示内容だけをファイルにする", async () => {
	vi.useFakeTimers();
	const create = vi.fn().mockReturnValue("blob:test");
	vi.spyOn(URL, "createObjectURL").mockImplementation(create);
	vi.spyOn(URL, "revokeObjectURL").mockImplementation(vi.fn());
	vi.spyOn(HTMLAnchorElement.prototype, "click").mockImplementation(() => {});
	act(() => {
		record("受付中");
		record("接続失敗");
	});
	fireEvent.change(screen.getByRole("combobox"), {
		target: { value: "エラー" },
	});
	fireEvent.click(screen.getByRole("button", { name: "保存" }));
	vi.runAllTimers();
	expect(await create.mock.calls[0][0].text()).toBe(log());
});

it("性能ログの保存では状態履歴を含めず数値だけを渡す", () => {
	const postMessage = vi.fn();
	logExport({ postMessage });
	act(() => {
		record("受付中");
		addSample({ fps: 30 });
	});
	fireEvent.click(screen.getByRole("button", { name: "性能ログを保存" }));
	expect(postMessage).toHaveBeenCalledWith(`sandwich:metrics:${samples()}`);
	act(() => replies.saveReply?.("saved"));
});

it("クリアすると性能ログも破棄する", () => {
	act(() => addSample({ fps: 60 }));
	fireEvent.click(screen.getByRole("button", { name: "クリア" }));
	expect(samples()).toBe("");
});
