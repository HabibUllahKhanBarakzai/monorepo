import { describe, expect, it } from "vitest";
import { planReviewModeration } from "./planners";

describe("planReviewModeration", () => {
	it("normalizes an audited hide decision", () => {
		expect(planReviewModeration("hide", " abusive   language ")).toEqual({
			ok: true,
			decision: { action: "hide", note: "abusive language" },
		});
	});
	it("requires an audit reason", () => {
		expect(planReviewModeration("restore", "no").ok).toBe(false);
	});
});
