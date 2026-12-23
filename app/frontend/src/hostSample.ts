import { hostFields } from "./hostFields";
export function hostSample(raw: unknown) {
	const values: Record<string, number> = {};

	if (raw && typeof raw === "object") {
		for (const [key, value] of Object.entries(raw)) {
			if (
				hostFields.includes(key) &&
				typeof value === "number" &&
				Number.isSafeInteger(value) &&
				value >= 0
			) {
				values[key] = value;
			}
		}
	}

	return values;
}
