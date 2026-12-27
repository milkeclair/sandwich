// @vitest-environment happy-dom

import { cleanup, render, screen } from "@testing-library/react";

import { afterEach, describe, expect, it, vi } from "vitest";
import { App } from "./App";
import { replies } from "./replies";
import { startApp } from "./session";
import { trustedClick } from "./tests/trustedClick";

afterEach(cleanup);

describe("仲介先の設定", () => {
	afterEach(() => {
		vi.unstubAllGlobals();
	});

	function settings() {
		const postMessage = vi.fn();
		vi.stubGlobal("webkit", { messageHandlers: { external: { postMessage } } });
		render(<App />);
		startApp("test", "darwin");
		const reply = replies.endpointReply;

		if (!reply) {
			throw Error();
		}

		const field = screen.getByLabelText<HTMLInputElement>("仲介先URL");
		const save = screen.getByText("仲介先を保存");

		return { postMessage, reply, field, save };
	}

	it("現在の仲介先を編集欄に表示する", () => {
		const { reply, field } = settings();
		reply("https://first.example/", null);
		expect(field.value).toBe("https://first.example/");
	});

	it("設定の保存には同梱画面の識別子を付ける", () => {
		const { field, save, postMessage } = settings();
		field.value = "https://next.example/";
		trustedClick(save);
		expect(postMessage).toHaveBeenCalledWith(
			"sandwich:test:endpoint:https://next.example/",
		);
	});

	it("仲介先の変更後は以前の登録一覧を残さない", () => {
		const { save, reply } = settings();
		const peers = document.querySelector("#peers");

		if (!peers) {
			throw Error();
		}

		peers.textContent = "以前の端末";
		trustedClick(save);
		const hasChanged = true;
		reply("https://next.example/", hasChanged);
		expect(peers.textContent).toBe("");
	});
});
