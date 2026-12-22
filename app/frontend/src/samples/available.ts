import { history } from "./history";

export function available() {
	return history.rows.length > 0;
}
