import { describe, expect, it } from "vitest";
import { planModerationDecision } from "./planners";

describe("listing moderation planner", () => {
	it("approves without carrying stale rejection copy", () => {
		expect(planModerationDecision("approve", "old note")).toEqual({
			ok: true,
			decision: { decision: "approve", note: "" },
		});
	});

	it("requires actionable rejection feedback", () => {
		expect(planModerationDecision("reject", "too short").ok).toBe(false);
	});
});
