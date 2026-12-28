// @vitest-environment happy-dom
import { readFileSync } from "node:fs";
import { afterEach, expect, it, vi } from "vitest";
import { bindCloud } from "./cloud";
import { trustedClick } from "./tests/trustedClick";

const markup = readFileSync("cloud.html", "utf8");

afterEach(() => {
	document.body.replaceChildren();
	delete window.cloudReply;
	delete window.workerReply;

	vi.unstubAllGlobals();
});

function mount() {
	const postMessage = vi.fn();
	vi.stubGlobal("webkit", { messageHandlers: { external: { postMessage } } });
	const root = document.createElement("div");
	const setup = new DOMParser().parseFromString(markup, "text/html");
	const dialog = setup.querySelector("dialog");
	const endpoint = document.createElement("input");
	endpoint.id = "endpoint";

	if (!dialog) {
		throw Error();
	}

	root.append(endpoint, dialog);
	document.body.append(root);
	bindCloud();

	return { postMessage, endpoint };
}

function button(id: string) {
	const target = document.querySelector<HTMLButtonElement>(id);

	if (!target) {
		throw Error();
	}

	return target;
}

it("検査結果が失敗なら仲介先を書き換えない", () => {
	const { endpoint } = mount();
	endpoint.value = "https://before.example.org/";
	window.cloudReply?.({ message: "失敗", pending: false });
	trustedClick(button("#useCloud"));
	expect(endpoint.value).toBe("https://before.example.org/");
});

it("検査したURLを選んだときだけ仲介先に入力する", () => {
	const { endpoint } = mount();
	window.cloudReply?.({
		message: "完了",
		pending: false,
		url: "https://desk.example.org/",
	});
	trustedClick(button("#useCloud"));
	expect(endpoint.value).toBe("https://desk.example.org/");
});

it("検査では管理用のClient IDやメールを送らない", () => {
	const { postMessage } = mount();
	const domain = document.querySelector<HTMLInputElement>("#cloudDomain");

	if (!domain) {
		throw Error();
	}

	domain.value = "desk.example.org";
	trustedClick(button("#verifyCloud"));
	expect(postMessage).toHaveBeenCalledWith(
		'sandwich:CLOUD_NONCE:cloud:{"action":"verify","domain":"desk.example.org"}',
	);
});

it("スクリプトからの送信では配備できない", () => {
	const { postMessage } = mount();
	document.querySelector("#cloudForm")?.dispatchEvent(new Event("submit"));
	expect(postMessage).not.toHaveBeenCalled();
});

it("初回は登録手順とClient ID欄を表示する", () => {
	mount();
	window.cloudReply?.({ message: "", pending: false, client: "" });
	expect(document.querySelector("#cloudRegistration")).toMatchObject({
		hidden: false,
	});
	expect(button("#editClient").hidden).toBe(true);
});

it("保存済みなら登録欄を隠し、検査後も表示を維持する", () => {
	mount();
	window.cloudReply?.({ message: "", pending: false, client: "saved-client" });
	window.cloudReply?.({ message: "確認中", pending: true });
	window.cloudReply?.({
		message: "完了",
		pending: false,
		url: "https://desk.example.org/",
	});
	expect(document.querySelector("#cloudRegistration")).toMatchObject({
		hidden: true,
	});
	expect(button("#editClient").hidden).toBe(false);
});

it("変更時だけ保存したIDを表示し再登録後に閉じる", () => {
	mount();
	window.cloudReply?.({ message: "", pending: false, client: "saved-client" });
	trustedClick(button("#editClient"));
	const registration = document.querySelector("#cloudRegistration");
	expect(registration).toMatchObject({ hidden: false });
	expect(document.querySelector("#cloudClient")).toMatchObject({
		value: "saved-client",
	});
	window.cloudReply?.({
		message: "完了",
		pending: false,
		client: "changed-client",
	});
	expect(registration).toMatchObject({ hidden: true });
});

it("版の確認は管理者の認可を開始しない", () => {
	vi.useFakeTimers();
	try {
		const { postMessage } = mount();
		const notice = document.createElement("button");
		notice.id = "workerUpdate";
		document.body.append(notice);
		window.dispatchEvent(new Event("load"));
		const sixHoursMs = 21_600_000;
		vi.advanceTimersByTime(sixHoursMs);
		expect(postMessage.mock.calls).toEqual([
			['sandwich:CLOUD_NONCE:cloud:{"action":"revision"}'],
		]);
	} finally {
		vi.useRealTimers();
	}
});

it("通知からは編集中のURLではなく検査した仲介先を開く", () => {
	const { endpoint } = mount();
	endpoint.value = "https://other.example.org/";
	const notice = document.createElement("button");
	notice.id = "workerUpdate";
	document.body.append(notice);
	window.workerReply?.({
		origin: "https://desk.example.org/",
		current: "v0.1.0",
		next: "v0.2.0",
		joint: false,
	});
	trustedClick(notice);
	expect(document.querySelector<HTMLInputElement>("#cloudDomain")?.value).toBe(
		"desk.example.org",
	);
});

it("更新後の案内は認可操作を待ち、放置した場合は閉じる", () => {
	vi.useFakeTimers();
	try {
		const { postMessage } = mount();
		const notice = document.createElement("button");
		notice.id = "workerUpdate";
		document.body.append(notice);
		window.workerReply?.({
			origin: "https://desk.example.org/",
			current: "v0.9.0",
			next: "v0.10.0",
			joint: true,
		});

		expect(document.querySelector("#cloudTitle")?.textContent).toContain(
			"v0.9.0 → v0.10.0",
		);
		expect(postMessage.mock.calls).toEqual([
			['sandwich:CLOUD_NONCE:cloud:{"action":"load"}'],
		]);
		const minuteMs = 60_000;
		vi.advanceTimersByTime(minuteMs);
		expect(document.querySelector<HTMLDialogElement>("#cloud")?.open).toBe(
			false,
		);
	} finally {
		vi.useRealTimers();
	}
});
