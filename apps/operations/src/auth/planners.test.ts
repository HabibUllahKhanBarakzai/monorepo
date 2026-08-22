import { describe, expect, it } from "vitest";
import { planCode, planPhone } from "./planners";

describe("staff authentication planners", () => {
	it("normalizes the staff phone before the API boundary", () => {
		expect(planPhone(" 0300 1234567 ")).toEqual({ ok: true, phone: "0300 1234567" });
	});

	it("rejects an incomplete one-time code", () => {
		expect(planCode("123 45")).toEqual({ ok: false, message: "Enter all six digits." });
	});
});
