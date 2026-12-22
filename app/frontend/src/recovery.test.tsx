// @vitest-environment jsdom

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

type Reply = { isAllowed?: boolean; hasFailed?: boolean };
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
		{ isAllowed = false, hasFailed = false }: Reply = {},
	) {
		replies.deviceReply?.({
			seq,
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
