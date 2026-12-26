// @vitest-environment jsdom

import { afterEach, expect, test, vi } from "vitest";
import { prepareHandoff } from "./session/handoff";

const device = { id: "omarchy" };
const handoff = { device, local: "prepared", wait: true };

function controls(isKnown: boolean) {
	return {
		bridge: { postMessage: vi.fn() },
		connect: vi.fn(),
		request: vi.fn().mockResolvedValue({ known: isKnown }),
	};
}

afterEach(() => {
	Reflect.deleteProperty(window, "startSandwichHandoff");
});

test("WayVNC が終了するまでは端末の照合だけを進める", async () => {
	const actions = controls(true);
	await prepareHandoff(handoff, actions);

	expect(actions.request).toHaveBeenCalledWith("known", { device });
	expect(actions.bridge.postMessage).toHaveBeenCalledWith(
		"sandwich:handoff:prepared",
	);
	expect(actions.connect).not.toHaveBeenCalled();

	const start = Reflect.get(window, "startSandwichHandoff");
	start();

	expect(actions.connect).toHaveBeenCalledWith("viewer", {
		id: device.id,
		resume: handoff,
	});
	expect(Reflect.has(window, "startSandwichHandoff")).toBe(false);
});

test("通常共有を準備中に登録が失効したら接続しない", async () => {
	const actions = controls(false);
	await prepareHandoff(handoff, actions);

	expect(actions.bridge.postMessage).toHaveBeenCalledWith(
		"sandwich:handoff:ended",
	);
	expect(actions.connect).not.toHaveBeenCalled();
});

test("RDP からは準備用の接続をすぐに開始する", async () => {
	const actions = controls(true);
	const rdp = { ...handoff, wait: false };
	await prepareHandoff(rdp, actions);

	expect(actions.connect).toHaveBeenCalledWith("viewer", {
		id: device.id,
		resume: rdp,
	});
	expect(actions.request).not.toHaveBeenCalled();
});
