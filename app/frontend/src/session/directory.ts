import type { Services } from "../sessionActions";
import type { Connection } from "../sessionState";
import type { Device, Directory, Owned } from "../sessionTypes";
import { entry } from "./entry";
import { query } from "./query";

function show(
	peers: HTMLElement,
	{
		self,
		owned,
		actions,
	}: { self: Device; owned: Owned[] | undefined; actions: Directory },
) {
	query("#verifyHost").hidden = true;
	const heading = document.createElement("h3");
	heading.textContent = "自分の端末";
	peers.append(heading);

	for (const device of owned ?? []) {
		peers.append(entry(device, { self, actions }));
	}
}

export function bindDirectory(
	connection: Pick<Connection, "current" | "opening">,
	{
		home,
		request,
		clear,
	}: {
		home: HTMLElement;
		request: Services["request"];
		clear: () => () => boolean;
	},
) {
	const peers = query("#peers");

	function available() {
		return (
			!connection.opening && (!connection.current || connection.current.waiting)
		);
	}

	async function load() {
		if (!available() || home.inert) {
			return;
		}

		const isCurrent = clear();
		const valid = () => isCurrent() && !!available();
		home.inert = true;

		try {
			const { self, owned } = await request("owned");

			if (valid()) {
				show(peers, {
					self,
					owned,
					actions: { home, request, valid, reload: load },
				});
			}
		} catch {
			if (valid()) {
				peers.textContent =
					"一覧を取得できません。本人確認後にもう一度お試しください。";
				query("#verifyHost").hidden = false;
			}
		} finally {
			home.inert = false;
		}
	}

	query("#owned").onclick = load;
}
