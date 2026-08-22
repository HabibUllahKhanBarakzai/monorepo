import { describe, expect, it } from "vitest";
import { planManualPaymentDecision } from "./planners";

describe("planManualPaymentDecision", () => {
	it("normalizes a completed transfer", () => {
		expect(planManualPaymentDecision("mark_paid", " RAAST-42 ", " sent  manually ")).toEqual({
			ok: true,
			decision: { action: "mark_paid", manual_reference: "RAAST-42", note: "sent manually" },
		});
	});

	it("requires a reference for paid transfers", () => {
		expect(planManualPaymentDecision("mark_paid", "", "").ok).toBe(false);
	});

	it("requires a reason for failed transfers", () => {
		expect(planManualPaymentDecision("mark_failed", "", "no").ok).toBe(false);
	});
});
