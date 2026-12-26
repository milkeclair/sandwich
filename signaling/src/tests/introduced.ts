import { introduce } from "./introduce";
import { waiting } from "./waiting";

export async function introduced() {
	const host = await waiting();
	const viewer = await waiting();
	const response = await host.room.fetch(host.url, { headers: viewer.headers });
	const ws = response.webSocket;

	if (!ws) {
		throw Error("操作側の接続に失敗");
	}

	try {
		const signature = await introduce(ws, { host, viewer });

		return { host, viewer, ws, signature };
	} catch (error) {
		ws.close();
		host.ws.close();
		viewer.ws.close();
		throw error;
	}
}
