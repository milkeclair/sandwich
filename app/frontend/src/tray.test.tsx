// @vitest-environment happy-dom

import { fireEvent, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { listening } from "./tests/listener";
import { setup } from "./tests/startup";
import { trustedClick } from "./tests/trustedClick";

describe("デスクトップのトレイ", () => {
	it("受信の開始をトレイに伝える", async () => {
		const {
			log: { modes },
		} = await listening({ token: "test" });
		expect(modes.at(-1)).toBe("listening");
	});

	it("非表示になっても受付を続ける", async () => {
		const {
			log: { sent },
		} = await listening({ platform: "darwin", token: "test" });
		vi.spyOn(document, "hidden", "get").mockReturnValue(true);
		document.dispatchEvent(new Event("visibilitychange"));
		expect(sent).toEqual([]);
	});

	it("トレイから受付を止めると通信を閉じる", async () => {
		const {
			log: { sent },
		} = await listening({ token: "test" });
		window.stopSession?.();
		expect(sent).toEqual(["close"]);
	});
});

describe("受付の再接続", () => {
	it("受付の再開時に画面から端末鍵の署名を要求しない", async () => {
		const host = await listening();
		host.event("retry", "1");
		host.ready();
		expect(host.log.pending).toHaveLength(0);
	});
	it("Androidで本人確認中に画面が隠れていても受付完了を反映する", async () => {
		const host = await listening({ platform: "android" });
		vi.spyOn(document, "hidden", "get").mockReturnValue(true);
		host.event("retry", "1");
		host.event("login");
		host.ready();
		expect(
			screen.getByText("受付中 · まだ画面は送信していません"),
		).toBeTruthy();
	});
});
describe("受信設定", () => {
	it("Android起動時はGoに受付の可否を問い合わせる", () => {
		const { events } = setup("android");
		expect(events.at(-1)).toBe("startup");
	});

	it("受信停止を通信終了より先に通知する", async () => {
		const { events } = setup();
		window.startListening?.();
		await screen.findByText("受付中 · まだ画面は送信していません");
		fireEvent.click(screen.getByRole("button", { name: "受信を停止" }));
		expect(
			events.filter((event) => ["stopListening", "close"].includes(event)),
		).toEqual(["stopListening", "close"]);
	});

	it("手動開始では停止設定の解除をGoに依頼する", () => {
		const { events } = setup();
		const button = screen.getByRole("button", { name: "受信を開始" });
		trustedClick(button);
		expect(events.at(-1)).toBe("enableListening");
	});
});

it("受付の開始時点から受信停止と表示する", () => {
	setup();
	window.startListening?.();
	expect(document.querySelector("#end")?.textContent).toBe("受信を停止");
});
