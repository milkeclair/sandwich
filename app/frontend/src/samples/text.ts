import { history } from "./history";

export function text() {
	return history.rows.map((row) => row.line).join("\n");
}
