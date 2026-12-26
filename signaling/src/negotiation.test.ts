import { expect, test } from "vitest";
import { advance } from "./negotiation";

test("照合済みの接続で、操作側が提示した標準RDPの対応状況を届ける", () => {
	const viewerComparison = { role: "viewer", stage: "comparing" } as const;
	const signatureLength = 86;
	const checked = { type: "checked", signature: "A".repeat(signatureLength) };

	expect(advance(viewerComparison, { ...checked, rdp: true })).toEqual([
		"pending",
		{ ...checked, rdp: true },
	]);
	expect(advance(viewerComparison, checked)).toEqual(["pending", checked]);
});
