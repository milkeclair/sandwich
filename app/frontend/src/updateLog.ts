import { journal } from "./journal";
export function updateLog(next: typeof journal.entries) {
	journal.entries = next;

	for (const fn of journal.observers) {
		fn();
	}
}
