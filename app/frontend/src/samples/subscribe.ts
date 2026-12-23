import { history } from "./history";

export function subscribe(listener: () => void) {
	history.listeners.add(listener);

	return () => {
		history.listeners.delete(listener);
	};
}
