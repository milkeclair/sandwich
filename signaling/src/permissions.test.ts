/// <reference types="@cloudflare/vitest-plugin/types" />
import { runInDurableObject } from "cloudflare:test";
import { expect, it } from "vitest";
import { advance } from "./negotiation";
import { closed } from "./tests/closed";
import { introduced } from "./tests/introduced";
import { receive } from "./tests/receive";

const wait = { type: "permissions" };
const maxWait = 120000;
const margin = 5000;
const signatureLength = 86;

it("両端の照合前には権限待ちに入れない", () => {
	expect(() => advance({ role: "host", stage: "comparing" }, wait)).toThrow();
});

it("操作側から権限待ちを延長できない", () => {
	expect(() => advance({ role: "viewer", stage: "pending" }, wait)).toThrow();
});

it("権限待ちの延長は一度だけ", () => {
	const [stage] = advance({ role: "host", stage: "pending" }, wait);
	expect(() => advance({ role: "host", stage }, wait)).toThrow();
});

it("権限待ちを経ても通常の接続情報を交換できる", () => {
	const [stage] = advance({ role: "host", stage: "pending" }, wait);
	const offer = {
		type: "offer",
		sdp: "test",
		signature: "a".repeat(signatureLength),
	};
	expect(advance({ role: "host", stage }, offer)).toEqual(["offered", offer]);
});

it("権限待ちでは両端とアラームの期限をそろえ、取り消せる", async () => {
	const { host, viewer, ws, signature } = await introduced();
	try {
		const checked = receive(host.ws);
		ws.send(JSON.stringify({ type: "checked", signature }));
		await checked;
		host.ws.send(JSON.stringify(wait));

		await expect
			.poll(() => runInDurableObject(host.room, scheduled))
			.toBe(true);
		const stop = closed(ws);
		host.ws.send(JSON.stringify({ type: "reject" }));
		expect(await stop).toBe("rejected");
	} finally {
		host.ws.close();
		ws.close();
		viewer.ws.close();
	}
});

async function scheduled(_room: unknown, ctx: DurableObjectState) {
	const alarm = await ctx.storage.getAlarm();
	const sockets = ctx.getWebSockets();

	return (
		alarm !== null &&
		Math.abs(alarm - Date.now() - maxWait) < margin &&
		sockets.length === 2 &&
		sockets.every((socket) => {
			const phase = socket.deserializeAttachment();

			return phase.stage === "permissions" && phase.expires === alarm;
		})
	);
}
