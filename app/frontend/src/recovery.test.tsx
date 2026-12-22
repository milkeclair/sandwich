// @vitest-environment jsdom

import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, it } from "vitest";
import { devices } from "./devices";
import { bindRecovery, Recovery } from "./Recovery";
import { replies } from "./replies";
import { trustedClick } from "./tests/trustedClick";

const self = { id: "HOST", key: "host-key" };
const peer = { id: "VIEWER", key: "viewer-key", binding: "registration" };

afterEach(() => {
	cleanup();
	delete replies.deviceReply;
});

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

	function reply(seq: number, recovery = false, failed = false) {
		replies.deviceReply?.({
			seq,
			failed,
			self,
			known: false,
			automatic: false,
			signature: "",
			devices: [{ ...peer, automatic: true, recovery }],
		});
	}

	async function open(selected = false) {
		const opening = click("復旧の許可");
		reply(1, selected);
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
	await open(true);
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
	reply(1, true);
	await first;
	await Promise.resolve();
	reply(2, false, true);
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
	await open(true);
	fireEvent.click(screen.getByLabelText(peer.id));
	const save = click("保存");
	await Promise.resolve();
	reply(2);
	await save;
	expect(sent[1]).toContain('"selected":[]');
});
