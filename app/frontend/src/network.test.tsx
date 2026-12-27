// @vitest-environment happy-dom
import { afterEach, expect, it, vi } from "vitest";
import { journal } from "./journal";
import { observeRoute } from "./session/observeRoute";
import { bindStats } from "./session/stats";

afterEach(() => {
	journal.entries = [];
	journal.isEnabled = false;
	document.body.replaceChildren();
	vi.useRealTimers();
});

it("記録を有効にしたときだけ経路を記録する", () => {
	const session = {};
	observeRoute(session, { kind: "lan", revision: 1 });
	expect(journal.entries).toHaveLength(0);
});

it("同じ経路の定期通知を重複して記録しない", () => {
	journal.isEnabled = true;
	const session = {};
	observeRoute(session, { kind: "lan", revision: 1 });
	observeRoute(session, { kind: "lan", revision: 1 });
	expect(journal.entries).toHaveLength(1);
});

it("LANからWANへの変更を記録する", () => {
	journal.isEnabled = true;
	const session = {};
	observeRoute(session, { kind: "lan", revision: 1 });
	observeRoute(session, { kind: "wan", revision: 2 });
	expect(journal.entries.at(-1)?.text).toContain("LAN（推定） → WAN（推定）");
});

it("経路が同じ区分内で複数回切り替わっても検知する", () => {
	journal.isEnabled = true;
	const session = {};
	observeRoute(session, { kind: "lan", revision: 1 });
	observeRoute(session, { kind: "lan", revision: 3 });
	expect(journal.entries.at(-1)?.text).toContain("（2回）");
});

it("古い経路通知を無視する", () => {
	const session = {};
	observeRoute(session, { kind: "wan", revision: 2 });
	observeRoute(session, { kind: "lan", revision: 1 });
	expect(session).toMatchObject({ route: { name: "WAN（推定）" } });
});

it("未知の種別や任意の候補情報をログに出さない", () => {
	journal.isEnabled = true;
	observeRoute(
		{},
		{ kind: "192.0.2.1:1234", revision: 1, address: "example.local" },
	);
	expect(journal.entries[0]?.text).toMatch(/接続経路：判定不能$/);
});

async function display(session: object) {
	vi.useFakeTimers();
	document.body.innerHTML = '<button id="stats"></button><p id="metrics"></p>';
	const current = Object.assign(session, {
		enabled: true,
		peer: { close: vi.fn(), getStats: async () => new Map() },
	});
	const updateStats = bindStats(
		{ current },
		{ video: document.createElement("canvas"), transmit: vi.fn() },
	);
	updateStats(current);
	const intervalMs = 1000;
	await vi.advanceTimersByTimeAsync(intervalMs);

	return document.querySelector("#metrics")?.textContent;
}

it("性能表示の先頭に経路の推定を出す", async () => {
	const session = {};
	observeRoute(session, { kind: "lan", revision: 1 });
	expect(await display(session)).toContain("経路 LAN（推定）");
});

it("経路を通知しないホストの場合は判定不能とする", async () => {
	expect(await display({})).toContain("経路 判定不能");
});
