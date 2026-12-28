import { readFile, writeFile } from "node:fs/promises";
import { fileURLToPath } from "node:url";
import { gzipSync } from "node:zlib";
import { build } from "esbuild";
import { z } from "zod";

const configSchema = z.object({
	main: z.literal("src/index.ts"),
	compatibility_date: z.iso.date(),
	durable_objects: z.object({
		bindings: z.tuple([
			z.object({ name: z.literal("ROOMS"), class_name: z.literal("Room") }),
		]),
	}),
	migrations: z.tuple([
		z.object({
			tag: z.literal("v1"),
			new_sqlite_classes: z.tuple([z.literal("Room")]),
		}),
	]),
	ratelimits: z.tuple([
		z.object({
			name: z.literal("ATTEMPTS"),
			namespace_id: z.string(),
			simple: z.object({
				limit: z.int().positive(),
				period: z.int().positive(),
			}),
		}),
	]),
});

export async function bundleWorker(tag: string) {
	const base = "../../signaling";
	const config = configSchema.parse(
		JSON.parse(await readFile(`${base}/wrangler.json`, "utf8")),
	);
	const manifest = JSON.parse(await readFile(`${base}/package.json`, "utf8"));
	const local = JSON.parse(await readFile("package.json", "utf8"));

	if (manifest.dependencies.zod !== local.dependencies.zod) {
		throw Error("仲介と画面のZodの版をそろえてください");
	}

	const [rate] = config.ratelimits;
	const built = await build({
		entryPoints: [`${base}/${config.main}`],
		alias: { zod: fileURLToPath(import.meta.resolve("zod")) },
		bundle: true,
		define: { SANDWICH_VERSION: JSON.stringify(tag) },
		format: "esm",
		external: ["cloudflare:workers"],
		minify: true,
		write: false,
	});

	const script = built.outputFiles[0].text;
	const notice = await readFile("node_modules/zod/LICENSE", "utf8");
	const license = await readFile("../../LICENSE", "utf8");
	const worker = {
		Build: tag,
		Script: `/*\n${license}\n${notice}\n*/\n${script}`,
		Date: config.compatibility_date,
		Namespace: rate.namespace_id,
		Limit: rate.simple.limit,
		Period: rate.simple.period,
	};
	await writeFile("../ui/worker.gz", gzipSync(JSON.stringify(worker)));
}
