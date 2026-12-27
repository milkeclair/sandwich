import type { Device, Request } from "../sessionTypes";

type Row = { device: Device; label: HTMLElement };

export async function peerNames(request: Request, rows: Row[]) {
	try {
		const { owned } = await request("names");

		for (const { device, label } of rows) {
			const found = owned?.find(
				(entry) => entry.id === device.id && entry.key === device.key,
			);

			if (found?.name?.trim() && label.isConnected) {
				label.textContent = found.name;
			}
		}
	} catch {
		// 台帳がオフラインでも、確認済みの端末IDから接続を開始できる。
		return;
	}
}
