import { createHash, generateKeyPairSync } from "node:crypto";
import { formatId } from "./device-id.ts";
export function device() {
	const { publicKey, privateKey } = generateKeyPairSync("ed25519");
	const key = publicKey.export({ format: "jwk" }).x;

	if (!key) {
		throw Error("公開鍵がありません");
	}

	const digest = createHash("sha256")
		.update(Buffer.from(key, "base64url"))
		.digest();

	return { key, privateKey, id: formatId(digest) };
}
