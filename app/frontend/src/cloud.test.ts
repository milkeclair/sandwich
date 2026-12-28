// @vitest-environment happy-dom
import { readFileSync } from "node:fs";
import { afterEach, expect, it, vi } from "vitest";
import { bindCloud } from "./cloud";
import { trustedClick } from "./tests/trustedClick";

const markup = readFileSync("cloud.html", "utf8");

afterEach(() => {
	document.body.replaceChildren();
	delete window.cloudReply;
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
