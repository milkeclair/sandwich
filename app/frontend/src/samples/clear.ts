import { history } from "./history";

export function clear() {
	history.rows.length = 0;
	history.bytes = 0;

	for (const listener of history.listeners) {
		listener();
	}
}
