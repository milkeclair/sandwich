export function application({ domain, name, emails }) {
	return {
		type: "self_hosted",
		name,
		domain,
		session_duration: "24h",
		policies: [
			{
				name,
				decision: "allow",
				precedence: 1,
				include: emails.map((email) => ({ email: { email } })),
			},
		],
	};
}
