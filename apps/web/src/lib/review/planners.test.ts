import { describe, expect, it } from "vitest";
import { planReviewSubmission } from "./planners";

describe("planReviewSubmission", () => {
	it("normalizes a public verified review", () => {
		expect(
			planReviewSubmission({ rating: "5", comment: " Lovely   seller and item ", showHandle: true }),
		).toEqual({
			action: "submit",
			draft: { rating: 5, comment: "Lovely seller and item", anonymous: false },
		});
	});
	it("defaults to anonymous attribution", () => {
		const plan = planReviewSubmission({ rating: "4", comment: "", showHandle: false });
		expect(plan.action === "submit" && plan.draft.anonymous).toBe(true);
	});
	it.each(["", "0", "6", "words"])("rejects rating %j", (rating) => {
		expect(planReviewSubmission({ rating, comment: "", showHandle: false }).action).toBe("error");
	});
});
