import { record } from "../Diagnostics";
import { query } from "./query";

export function statusText(text, level) {
	record(text, level);
	query("#status").textContent = text;
}
