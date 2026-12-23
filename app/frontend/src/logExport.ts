import { journal } from "./journal";
export function logExport(
	bridge?: typeof journal.output,
	active = () => false,
) {
	journal.viewing = active;
	journal.output = bridge;
}
