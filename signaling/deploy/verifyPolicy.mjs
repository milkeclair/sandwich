export function verifyPolicy(policies, { emails, name, policyName = name }) {
	const policy = policies[0];
	const allowed = policy?.include?.map((rule) => rule.email?.email) ?? [];

	if (
		policies.length !== 1 ||
		policy.name !== policyName ||
		policy.decision !== "allow" ||
		allowed.length !== emails.length ||
		!emails.every((email) => allowed.includes(email)) ||
		policy.exclude?.length ||
		policy.require?.length
	) {
		throw Error(
			"Access の許可条件が一致しません。Access と SANDWICH_EMAILS を確認してください",
		);
	}
}
