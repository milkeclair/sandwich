import { maxAgeMs } from "./previewAge";
export function isCurrent(session, { item, screen }) {
	return (
		item &&
		session.preview === item &&
		item.screen === screen &&
		item.generation === session.generation &&
		performance.now() - item.started < maxAgeMs
	);
}
