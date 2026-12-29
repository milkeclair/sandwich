// @vitest-environment happy-dom
import { fireEvent, screen } from "@testing-library/react";
import { expect, it, vi } from "vitest";
import { bindFullscreen } from "./session/fullscreen";
import { query } from "./session/query";
import { setup } from "./tests/monitor";
import { trustedClick } from "./tests/trustedClick";

it("全画面はネイティブウィンドウに依頼し、切断で解除する", () => {
	const { video } = setup();
	const postMessage = vi.fn();
	bindFullscreen(video, { postMessage });
	query("#tools").open = true;
	trustedClick(screen.getByRole("button", { name: "全画面切替" }));
	query("#stage").dispatchEvent(new Event("sessionend"));
	expect(postMessage.mock.calls).toEqual([
		["sandwich:fullscreen"],
		["sandwich:windowed"],
	]);
});

it("スクリプトから全画面へ切り替えない", () => {
	const { video } = setup();
	const postMessage = vi.fn();
	bindFullscreen(video, { postMessage });
	fireEvent.click(query("#full"));
	expect(postMessage).not.toHaveBeenCalled();
});
