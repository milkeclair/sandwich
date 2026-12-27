// @vitest-environment happy-dom

import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, it } from "vitest";
import { bindRecovery } from "./bindRecovery";
import { devices } from "./devices";
import { Recovery } from "./Recovery";
import { replies } from "./replies";
import { trustedClick } from "./tests/trustedClick";

const self = { id: "HOST", key: "host-key" };
const peer = { id: "VIEWER", key: "viewer-key", binding: "registration" };

afterEach(() => {
	cleanup();
	delete replies.deviceReply;
});

type Reply = { notice?: string; isAllowed?: boolean; hasFailed?: boolean };
function setup(platform: "windows" | "linux" = "windows") {
	const sent: string[] = [];
	const { container } = render(<Recovery />);
	const dialog = container.querySelector("dialog");

	if (!dialog) {
		throw Error();
	}

	dialog.showModal = () => {
		dialog.open = true;
	};
	dialog.close = () => {
		dialog.open = false;
	};
	bindRecovery(
		devices({
			postMessage(raw) {
				sent.push(raw);
			},
		}),
		platform,
	);
	function click(text: string) {
		const button = screen.getByText(text);

		return trustedClick(button);
	}

	function reply(
		seq: number,
		{ notice, isAllowed = false, hasFailed = false }: Reply = {},
	) {
		replies.deviceReply?.({
			seq,
			notice,
			failed: hasFailed,
			self,
			known: false,
			automatic: false,
			signature: "",
			devices: [{ ...peer, automatic: true, recovery: isAllowed }],
		});
	}

	async function open(options: Reply = {}) {
		const opening = click("復旧の許可");
		reply(1, options);
		await opening;
	}

	return { sent, click, reply, open };
}

it("選択した登録と受信端末を復旧専用の窓口に送る", async () => {
	const { open, click, sent, reply } = setup();
	await open();
	fireEvent.click(screen.getByLabelText(peer.id));
	const save = click("保存");
	await Promise.resolve();
	reply(2);
	await save;
	expect(sent[1]).toBe(
		"sandwich:recovery:" +
			JSON.stringify({
				action: "recovery-save",
				seq: 2,
				device: { self, selected: [peer] },
			}),
	);
});

it("許可済みの端末を再表示し、最後の選択も解除できる", async () => {
	const { open, click, sent, reply } = setup();
	await open({ isAllowed: true });
	fireEvent.click(screen.getByLabelText(peer.id));
	const save = click("保存");
	await Promise.resolve();
	reply(2);
	await save;
	expect(sent[1]).toContain('"selected":[]');
});

it("キャンセル後に届いた古い一覧は表示しない", async () => {
	const { click, reply } = setup();
	const first = click("復旧の許可");
	fireEvent.click(screen.getByText("キャンセル"));
	const second = click("復旧の許可");
	reply(1, { isAllowed: true });
	await first;
	await Promise.resolve();
	reply(2, { hasFailed: true });
	await second;
	expect(screen.queryByLabelText(peer.id)).toBeNull();
});

it("スクリプトからのクリックでは保存しない", async () => {
	const { open, sent } = setup();
	await open();
	fireEvent.click(screen.getByText("保存"));
	await Promise.resolve();
	expect(sent).toHaveLength(1);
});

it("LinuxでWayVNCの復旧許可をすべて解除できる", async () => {
	const { open, click, sent, reply } = setup("linux");
	await open({ isAllowed: true });
	fireEvent.click(screen.getByLabelText(peer.id));
	const save = click("保存");
	await Promise.resolve();
	reply(2);
	await save;
	expect(sent[1]).toContain('"selected":[]');
});

it("受付を始められない理由があっても復旧の許可を解除できる", async () => {
	const { open, sent, click, reply } = setup();
	const notice = "Windowsのリモートデスクトップが無効です。";
	await open({ notice, isAllowed: true });
	expect(screen.getByText(notice)).toBeTruthy();
	fireEvent.click(screen.getByLabelText(peer.id));
	const saving = click("保存");
	await Promise.resolve();
	reply(2);
	await saving;
	expect(sent[1]).toContain('"selected":[]');
});

it("設定を開き直したら前回のWindowsの判定を残さない", async () => {
	const { open, click, reply } = setup();
	const notice = "リモートデスクトップサービスが停止しています。";
	await open({ notice });
	expect(screen.getByText(notice)).toBeTruthy();
	fireEvent.click(screen.getByText("キャンセル"));
	const again = click("復旧の許可");
	await Promise.resolve();
	reply(2);
	await again;
	expect(screen.queryByText(notice)).toBeNull();
});

it("許可画面は設定の取得を待たず操作直後に開く", () => {
	const { reply } = setup();
	const dialog = document.querySelector("dialog");

	if (!dialog) {
		throw Error();
	}

	dialog.showModal = () => {
		throw Error("unavailable");
	};
	fireEvent.click(screen.getByText("復旧の許可"));
	expect(dialog.open).toBe(true);
	reply(1);
});
