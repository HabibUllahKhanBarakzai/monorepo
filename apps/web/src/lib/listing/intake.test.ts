import { describe, expect, it } from "vitest";
import { planListingConversation, READY_FOR_REVIEW_MESSAGE } from "./intake";

describe("planListingConversation", () => {
	it("restores seller messages and the questions that followed them", () => {
		expect(
			planListingConversation([
				{
					message_id: "0d52cdf0-566d-4b85-bcbc-259d412373ed",
					seller_text: "A yellow unstitched shirt",
					next_question: { field: "condition", text: "What condition is the item in?" },
					ready_for_review: false,
				},
			]),
		).toEqual([
			{ id: "0d52cdf0-566d-4b85-bcbc-259d412373ed", author: "seller", text: "A yellow unstitched shirt" },
			{
				id: "reply-0d52cdf0-566d-4b85-bcbc-259d412373ed",
				author: "assistant",
				text: "What condition is the item in?",
			},
		]);
	});

	it("restores the review reply for a completed conversation", () => {
		const [message] = planListingConversation([
			{
				message_id: "628a5446-1892-452a-bb0f-8e59353fe782",
				seller_text: null,
				next_question: null,
				ready_for_review: true,
			},
		]);
		expect(message?.text).toBe(READY_FOR_REVIEW_MESSAGE);
	});
});
