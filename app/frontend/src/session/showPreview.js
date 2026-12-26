import { cancelPreview } from "../monitor/cancelPreview";
import { isCurrent } from "../monitor/isCurrent";
import { previewStats } from "../monitor/previewStats";
import { draw } from "./draw";
export function showPreview(session, { screen, video }) {
	const item = session.preview;
	session.switchStart = performance.now();
	const stats = previewStats(session);
	stats.previewMs = undefined;

	try {
		if (isCurrent(session, { item, screen }) && item.bitmap) {
			const image = item.bitmap;
			draw(video, { image, width: image.width, height: image.height });
			stats.hits++;
			stats.previewMs = performance.now() - session.switchStart;
		}
	} catch {
		// 先読みの描画で通常映像の開始を妨げない。
	} finally {
		cancelPreview(session, { shouldNotify: false });
	}
}
