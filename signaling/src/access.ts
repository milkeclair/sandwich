export function allowed(list: string | undefined, email: string | undefined) {
	if (!email || !list) {
		return false;
	}

	return list.split(",").some((entry) => entry.trim() === email);
}
