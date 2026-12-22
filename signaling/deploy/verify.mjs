import { pathToFileURL } from "node:url";
import { hostname } from "./settings.mjs";

const redirect = 302;
const badRequest = 400;
const timeoutMs = 10_000;

const protectedPaths = [
	"/",
	"/v2/resume/",
	"/v2/host/ABCD-EFGH-JKMN",
	"/v2/viewer/ABCD-EFGH-JKMN",
	"/v2/devices",
	"/v2/devices/challenge",
	"/v2/devices/enrollment",
	"/updates/windows-amd64.txt",
];

function login(response, domain) {
	const location = response.headers.get("Location");

	if (response.status !== redirect || !URL.canParse(location)) {
		return false;
	}

	const url = new URL(location);

	return (
		url.protocol === "https:" &&
		!url.username &&
		!url.password &&
		!url.port &&
		url.hostname.endsWith(".cloudflareaccess.com") &&
		url.pathname === "/cdn-cgi/access/login/" + domain
	);
}

export async function verify(domain, request = fetch) {
	const host = hostname(domain);

	for (const path of ["/v2/resume", ...protectedPaths]) {
		const response = await request("https://" + host + path, {
			method: "GET",
			redirect: "manual",
			credentials: "omit",
			signal: AbortSignal.timeout(timeoutMs),
		});
		await response.body?.cancel();

		if (path === "/v2/resume") {
			if (
				response.status !== badRequest ||
				response.headers.get("Sandwich-Resume") !== "v1"
			) {
				throw Error(
					"受信再開の入口に到達できません。Worker の版と Access の対象パスを確認してください",
				);
			}
		} else if (!login(response, host)) {
			throw Error(path + " で Access のログイン要求を確認できません");
		}
	}
}

if (
	process.argv[1] &&
	import.meta.url === pathToFileURL(process.argv[1]).href
) {
	await verify(process.env.SANDWICH_DOMAIN);
	console.log("受信再開の入口と保護対象のログイン要求を確認しました。");
}
