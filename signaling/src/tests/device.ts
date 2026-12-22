import { credentials } from "./credentials";

const origin = "https://sandwich.example";

export async function device() {
	const { key, id, sign } = await credentials();

	return {
		entry: { id, name: "PC", key, seen: Date.now() },
		async sign(target: string, nonce: string) {
			const signature = await sign(
				["sandwich/devices", origin, target, nonce].join("/"),
			);

			return { key, target, nonce, signature };
		},
	};
}
