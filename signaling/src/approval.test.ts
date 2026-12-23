/// <reference types="@cloudflare/vitest-plugin/types" />

import { expect, it } from "vitest";
import { closed } from "./tests/closed";
import { introduced } from "./tests/introduced";
import { receive } from "./tests/receive";

it("承認画面を使えない場合は操作側に現地での承認を案内する", async () => {
	const { host, viewer, ws } = await introduced();
	try {
		const stopped = closed(ws);
		host.ws.send(
			JSON.stringify({ type: "reject", reason: "approval_required" }),
		);
		expect(await stopped).toBe("approval_required");
	} finally {
		ws.close();
		host.ws.close();
		viewer.ws.close();
	}
});

it("照合後にホストの画面を使えないことを操作側に伝える", async () => {
	const { host, viewer, ws, signature } = await introduced();
	try {
		const checked = receive(host.ws);
		ws.send(JSON.stringify({ type: "checked", signature }));
		await checked;
		const stopped = closed(ws);
		host.ws.send(
			JSON.stringify({ type: "reject", reason: "screen_unavailable" }),
		);
		expect(await stopped).toBe("screen_unavailable");
	} finally {
		ws.close();
		host.ws.close();
		viewer.ws.close();
	}
});
