import { describe, expect, it } from "vitest";
import { allowed } from "./access";

describe("Accessで確認したメールアドレス", () => {
	it("従来の1件だけの指定も使える", () => {
		expect(allowed("first@example.org", "first@example.org")).toBe(true);
	});

	it("2件目の利用者を許可する", () => {
		expect(
			allowed("first@example.org, second@example.org", "second@example.org"),
		).toBe(true);
	});

	it("アドレスの一部が一致するだけでは許可しない", () => {
		expect(
			allowed("first@example.org,second@example.org", "irst@example.org"),
		).toBe(false);
	});

	it("許可リストの未設定時は拒否する", () => {
		expect(allowed(undefined, "first@example.org")).toBe(false);
	});

	it("本人情報がなければ拒否する", () => {
		expect(allowed("first@example.org", undefined)).toBe(false);
	});
});
