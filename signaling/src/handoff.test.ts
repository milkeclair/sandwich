/// <reference types="@cloudflare/vitest-plugin/types" />

import { runDurableObjectAlarm, runInDurableObject } from "cloudflare:test";
import { exports } from "cloudflare:workers";
import { expect, it } from "vitest";
import { deniedHandoffViewer } from "./tests/deniedHandoffViewer";
import { introduce } from "./tests/introduce";
import { introduced } from "./tests/introduced";
import { receive } from "./tests/receive";
import { waiting } from "./tests/waiting";

type Conversation = {
	host: { ws: WebSocket };
	ws: WebSocket;
	signature: string;
};
type Host = Pick<
	Awaited<ReturnType<typeof waiting>>,
	"id" | "origin" | "headers" | "url" | "ready"
>;
type Viewer = Pick<Awaited<ReturnType<typeof waiting>>, "key" | "answer">;
type Participants = {
	host: Host & { key: string; ws: WebSocket };
	viewer: Viewer & { headers: Host["headers"] };
};
const rdpOffer = "v=0\r\na=sandwich-rdp\r\nm=application 9\r\n";

async function activate({ host, ws, signature }: Conversation, sdp: string) {
	const checked = receive(host.ws);
	ws.send(JSON.stringify({ type: "checked", signature }));
	await checked;

	const offer = receive(ws);
	host.ws.send(JSON.stringify({ type: "offer", sdp, signature }));
	await offer;

	const answer = receive(host.ws);
	ws.send(JSON.stringify({ type: "answer", sdp: "answer", signature }));
	await answer;
}

async function handoffHost({
	id,
	origin,
	headers,
}: Pick<Host, "id" | "origin" | "headers">) {
	const room = exports.Room.getByName(`v2:${id}:handoff`);
	const entry = await room.fetch(`${origin}/v2/host/${id}?handoff=1`, {
		headers,
	});
	expect(entry.headers.get("Sandwich-Handoff")).toBe("v1");

	const receiving = entry.webSocket;

	if (!receiving) {
		throw Error("引き継ぎ用の受付を開けません");
	}

	return { room, receiving };
}

async function companion({ host, viewer }: Participants) {
	const { room, receiving } = await handoffHost(host);
	await host.ready(receiving);

	const connection = await room.fetch(`${host.url}?handoff=1`, {
		headers: viewer.headers,
	});
	const ws = connection.webSocket;

	if (!ws) {
		throw Error("引き継ぎ用の操作側を開けません");
	}

	const receiver = { ...host, ws: receiving };
	const signature = await introduce(ws, { host: receiver, viewer });

	return { host: receiver, ws, signature, room };
}

async function expectRoutes({
	registry,
	viewerKey,
	target,
}: {
	registry: Awaited<ReturnType<typeof waiting>>["registry"];
	viewerKey: string;
	target: string;
}) {
	const routes = await runInDurableObject(registry, (_registry, ctx) =>
		ctx.storage.sql
			.exec<{ room: string }>(
				"SELECT room FROM routes WHERE key=? AND (room=? OR room=?) ORDER BY room",
				viewerKey,
				target,
				`${target}:handoff`,
			)
			.toArray(),
	);

	expect(routes).toEqual([{ room: target }, { room: `${target}:handoff` }]);
}

it("同じ照合済み端末の通常共有を準備しても RDP の確認を継続する", async () => {
	const recovery = await introduced();
	await activate(recovery, rdpOffer);
	const desktop = await companion({
		host: recovery.host,
		viewer: recovery.viewer,
	});

	try {
		await activate(desktop, "desktop");
		const renewal = receive(recovery.ws);
		await runDurableObjectAlarm(recovery.host.room);

		expect(JSON.parse(await renewal).type).toBe("lease");

		await expectRoutes({
			registry: recovery.host.registry,
			viewerKey: recovery.viewer.key,
			target: recovery.host.id,
		});

		recovery.ws.close();
		const desktopRenewal = receive(desktop.ws);
		await runDurableObjectAlarm(desktop.room);

		expect(JSON.parse(await desktopRenewal).type).toBe("lease");
	} finally {
		desktop.ws.close();
		desktop.host.ws.close();
		recovery.ws.close();
		recovery.host.ws.close();
		recovery.viewer.ws.close();
	}
});

it.each([
	["通常共有", "desktop"],
	["物理サインイン", "v=0\r\na=sandwich-signin\r\nm=application 9\r\n"],
])("%s中の端末では RDP の引き継ぎ用の受付を拒否する", async (_label, offer) => {
	const ordinary = await introduced();
	const { host } = ordinary;
	await activate(ordinary, offer);

	try {
		const { receiving } = await handoffHost(host);
		await expect(host.ready(receiving)).rejects.toThrow();
	} finally {
		ordinary.ws.close();
		host.ws.close();
		ordinary.viewer.ws.close();
	}
});

it("RDP で照合していない別の操作端末は引き継ぎに参加できない", async () => {
	const recovery = await introduced();
	const { host } = recovery;
	await activate(recovery, rdpOffer);
	const { room, receiving } = await handoffHost(host);
	await host.ready(receiving);

	const outside = await waiting();

	try {
		const response = await room.fetch(`${host.url}?handoff=1`, {
			headers: outside.headers,
		});
		const ws = response.webSocket;

		if (!ws) {
			throw Error("確認用のWebSocketを開けません");
		}

		await deniedHandoffViewer(ws, { target: host.id, viewer: outside });
	} finally {
		receiving.close();
		outside.ws.close();
		recovery.ws.close();
		host.ws.close();
		recovery.viewer.ws.close();
	}
});
