import { createHash } from "node:crypto";
import { z } from "zod";

import { hostname } from "./hostname.mjs";

const suffixLength = 16;
export function settings(env) {
	const domain = hostname(env.SANDWICH_DOMAIN);
	const emails = (env.SANDWICH_EMAILS ?? "")
		.split(",")
		.map((value) => value.trim());

	if (
		!emails.every((email) => z.email().safeParse(email).success) ||
		new Set(emails).size !== emails.length
	) {
		throw Error(
			"SANDWICH_EMAILS に重複のないメールをカンマ区切りで指定してください",
		);
	}

	const name = env.SANDWICH_WORKER;
	const policyName = env.SANDWICH_POLICY;

	if (name !== undefined || policyName !== undefined) {
		if (!name || !/^[a-z0-9][a-z0-9_-]*$/.test(name)) {
			throw Error("SANDWICH_WORKER に既存の Worker 名を指定してください");
		}

		if (!policyName?.trim() || policyName !== policyName.trim()) {
			throw Error("SANDWICH_POLICY に既存の許可ポリシー名を指定してください");
		}

		return { domain, emails, name, policyName };
	}

	const suffix = createHash("sha256")
		.update(domain)
		.digest("hex")
		.slice(0, suffixLength);

	return { domain, emails, name: `sandwich-${suffix}` };
}
