import { describe, expect, it } from "vitest";
import { planPayoutAmount } from "./planners";

describe("planPayoutAmount", () => {
	it("converts whole PKR text to paisa", () => {
		expect(planPayoutAmount("12,500")).toEqual({ ok: true, data: 1_250_000 });
	});

	it.each(["", "0", "-5", "12.50", "words"])("rejects %j", (value) => {
		expect(planPayoutAmount(value).ok).toBe(false);
	});
});
