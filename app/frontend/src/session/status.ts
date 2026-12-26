import { record } from "../record";
import type { FinishOptions } from "../sessionActions";

import { query } from "./query";

export function statusText(text: string, level?: FinishOptions["level"]) {
	record(text, level);
	query("#status").textContent = text;
}
