import { expect } from "vitest";
import { closed } from "./closed";
import { receive } from "./receive";
import type { waiting } from "./waiting";

export async function deniedHandoffViewer(
	ws: WebSocket,
	{
		target,
		viewer,
	}: {
		target: string;
		viewer: Pick<Awaited<ReturnType<typeof waiting>>, "key" | "answer">;
	},
) {
	const challenge = receive(ws);
	ws.accept();
	const { nonce } = JSON.parse(await challenge);
	const signature = await viewer.answer(target, nonce);
	const ended = closed(ws);
	ws.send(
		JSON.stringify({
			type: "proof",
			key: viewer.key,
			nonce: crypto.randomUUID(),
			signature,
			commitment: viewer.key,
		}),
	);

	expect(await ended).toBe("denied");
}
