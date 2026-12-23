import { pathToFileURL } from "node:url";
import { verify } from "./routes.mjs";

if (
	process.argv[1] &&
	import.meta.url === pathToFileURL(process.argv[1]).href
) {
	await verify(process.env.SANDWICH_DOMAIN);
	console.log("受信再開の入口と保護対象のログイン要求を確認しました。");
}
