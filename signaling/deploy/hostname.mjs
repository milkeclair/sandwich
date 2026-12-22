import { z } from "zod";

const minimumLabels = 3;
export function hostname(value) {
	const domain = value?.trim().toLowerCase();

	if (
		!domain ||
		domain.split(".").length < minimumLabels ||
		!z.hostname().safeParse(domain).success ||
		!/^[a-z0-9.-]+$/.test(domain) ||
		domain.endsWith(".")
	) {
		throw Error("SANDWICH_DOMAIN に専用のサブドメインを指定してください");
	}

	return domain;
}
