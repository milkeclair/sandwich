import { isCurrent } from "./isCurrent";
import { previewStats } from "./previewStats";

const maxLength = 16384;
const maxEdge = 640;
export async function receivePreview(session, { header, length }) {
	const item = session.preview;
	previewStats(session).bytes += length;

	if (
		!isCurrent(session, { item, screen: header.screen }) ||
		item.received ||
		item.id !== header.previewId ||
		item.generation !== header.generation ||
		length > maxLength
	) {
		return;
	}

	item.received = true;

	try {
		const bytes = Uint8Array.from(atob(header.image), (value) =>
			value.charCodeAt(0),
		);
		const bitmap = await createImageBitmap(
			new Blob([bytes], { type: "image/jpeg" }),
		);

		if (
			!isCurrent(session, { item, screen: header.screen }) ||
			bitmap.width > maxEdge ||
			bitmap.height > maxEdge
		) {
			bitmap.close();

			return;
		}

		item.bitmap = bitmap;
	} catch {
		// 静止画の復号に失敗しても通常の映像受信は続ける。
	}
}
