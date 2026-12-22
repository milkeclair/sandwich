import type { device } from "./device";

type Registry = Pick<
	ReturnType<typeof import("cloudflare:workers").exports.Room.getByName>,
	"enrollment" | "manage"
>;
const origin = "https://sandwich.example";
export async function enroll(
	registry: Registry,
	{
		email,
		client,
	}: { email: string; client: Awaited<ReturnType<typeof device>> },
) {
	const challenge = await registry.enrollment(email, client.entry.key);
	const proof = await client.sign("enroll", challenge);

	if (!(await registry.manage(email, { origin, input: proof }))) {
		throw Error("端末登録に失敗");
	}
}
