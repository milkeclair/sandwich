import { expect, it } from "vitest";
import { createMetrics } from "./performance";

function report(counts: Record<string, number>) {
	const entry = {
		id: "stream",
		trackIdentifier: "screen",
		type: "inbound-rtp",
		...counts,
	};

	return { getStats: async () => new Map([[entry.id, entry]]) };
}

it("受信済みでも復号できなかった区間と再送を区別する", async () => {
	const metrics = createMetrics("AV1");
	metrics.source.track = "screen";
	await metrics.read(
		report({
			bytesReceived: 2000,
			framesReceived: 4,
			framesDecoded: 4,
			nackCount: 3,
			pliCount: 1,
			retransmittedPacketsReceived: 4,
			keyFramesDecoded: 1,
		}),
	);
	const text = await metrics.read(
		report({
			bytesReceived: 5000,
			framesReceived: 6,
			framesDecoded: 4,
			nackCount: 5,
			pliCount: 2,
			retransmittedPacketsReceived: 8,
			keyFramesDecoded: 1,
		}),
	);
	expect(metrics.sample).toMatchObject({
		videoBytes: 3000,
		framesReceived: 2,
		decoded: 0,
		drawn: 0,
		nackCount: 2,
		pliCount: 1,
		retransmitted: 4,
		keyFramesDecoded: 0,
	});
	expect(text).toContain("受信/復号/描画 2/0/0");
});

it("未対応の再送統計と巻き戻った累計を0件と表示しない", async () => {
	const metrics = createMetrics("AV1");
	metrics.source.track = "screen";
	await metrics.read(report({ nackCount: 3 }));
	const text = await metrics.read(report({ nackCount: 1 }));
	expect(text).toContain("NACK/PLI/FIR —/—/—");
});
