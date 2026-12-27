// @vitest-environment happy-dom
import { expect, it } from "vitest";
import { peerNames } from "./peerNames";

const device = { id: "PC", key: "peer" };
function directory(key: string) {
	return async () => ({
		seq: 1,
		failed: false,
		devices: [],
		self: { id: "local", key: "self" },
		owned: [{ id: "PC", key, name: "寝室", seen: 1 }],
	});
}

it("同じIDと鍵を持つ端末の名前を表示する", async () => {
	const label = document.createElement("small");
	document.body.append(label);
	await peerNames(directory("peer"), [{ device, label }]);
	expect(label.textContent).toBe("寝室");
	label.remove();
});

it("IDだけが等しい端末の名前を表示しない", async () => {
	const label = document.createElement("small");
	document.body.append(label);
	await peerNames(directory("other"), [{ device, label }]);
	expect(label.textContent).toBe("");
	label.remove();
});
