import { exports } from "cloudflare:workers";
import { device } from "./device";
import { enroll } from "./enroll";

const owner = "first@example.com";
export async function setup() {
	const registry = exports.Room.getByName(crypto.randomUUID());
	const admin = await device();
	const lost = await device();
	await enroll(registry, { email: owner, client: admin });
	await enroll(registry, { email: owner, client: lost });
	await registry.attach(
		owner,
		admin.entry,
		admin.entry.id,
		crypto.randomUUID(),
	);
	const nonce = crypto.randomUUID();
	const registration = await registry.attach(
		owner,
		lost.entry,
		lost.entry.id,
		nonce,
	);

	if (typeof registration === "string") {
		throw Error();
	}

	const proof = async (target: string) =>
		admin.sign(
			target === lost.entry.key
				? target + "." + registration.generation
				: target,
			await registry.challenge(owner, admin.entry.key),
		);

	return { registry, admin, lost, proof, nonce };
}
