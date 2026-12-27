import type { Session } from "../sessionState";
import type { Preview } from "../sessionTypes";

import { maxAgeMs } from "./previewAge";
export function isCurrent(
	session: Pick<Session, "generation" | "preview">,
	{ item, screen }: { item: Preview | undefined; screen: number | undefined },
) {
	return (
		item &&
		session.preview === item &&
		item.screen === screen &&
		item.generation === session.generation &&
		performance.now() - item.started < maxAgeMs
	);
}
