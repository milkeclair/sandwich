// @vitest-environment happy-dom
import { afterEach, expect, it, vi } from "vitest";
import { background } from "./session/background";
import type { Session } from "./sessionState";
import { setup } from "./tests/monitor";

afterEach(() => {
	delete window.sandwichKeep;
	delete window.sandwichPulse;
});

function active() {
	const { current, events } = setup();
	const session: Session = current;
	session.nonce = "connected";
	session.header = { canPause: true };
	const finish = vi.fn();
	const transmit = vi.fn();
	const stop = vi.fn();
	session.stopText = stop;
	vi.stubGlobal("sandwichAndroid", { postMessage: vi.fn() });
	const change = background({ current: session }, { finish, transmit });
	window.sandwichKeep?.("connected", "pulse");
	const hidden = vi.spyOn(document, "hidden", "get").mockReturnValue(true);

	return {
		session,
		events,
		finish,
		hidden,
		update: () => change?.(session),
	};
}

it("移動時は送信を休止してクリップボードを閉じる", () => {
	const { update, session, events } = active();
	const stop = session.stopText;
	update();
	expect(stop).toHaveBeenCalledOnce();
	expect(events.map((raw) => JSON.parse(raw))).toEqual([
		{ kind: "visibility", generation: 2, screen: 1, enabled: false },
	]);
});

it("同じ接続で新しい世代の画像を待つ", () => {
	const { session, update, hidden } = active();
	update();
	hidden.mockReturnValue(false);
	update();
	update();
	expect(session).toMatchObject({
		enabled: false,
		generation: 3,
		suspended: false,
	});
});

it("別の接続の通知から終了しない", () => {
	const { finish } = active();
	window.sandwichKeep?.("old", "stop");
	expect(finish).not.toHaveBeenCalled();
});

it("通知の切断操作で接続を閉じる", () => {
	const { finish } = active();
	window.sandwichKeep?.("connected", "stop");
	expect(finish).toHaveBeenCalledOnce();
});

it("確認画面はバックグラウンドで維持しない", () => {
	const { finish, session, update } = active();
	session.consent = true;
	update();
	expect(finish).toHaveBeenCalledOnce();
});
