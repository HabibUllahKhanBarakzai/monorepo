import type { ReviewDraft } from "@/lib/preloved/types";

export type ReviewPlan =
	| { readonly action: "submit"; readonly draft: ReviewDraft }
	| {
			readonly action: "error";
			readonly reason: "rating_invalid" | "comment_length";
			readonly message: string;
	  };

export function planReviewSubmission(input: {
	readonly rating: string;
	readonly comment: string;
	readonly showHandle: boolean;
}): ReviewPlan {
	const rating = Number(input.rating);
	const comment = input.comment.trim().replace(/\s+/g, " ");
	if (!Number.isInteger(rating) || rating < 1 || rating > 5)
		return { action: "error", reason: "rating_invalid", message: "Choose a rating from 1 to 5 stars." };
	if (comment.length > 0 && (comment.length < 10 || comment.length > 1000))
		return {
			action: "error",
			reason: "comment_length",
			message: "Write at least 10 characters, or leave the comment empty.",
		};
	return { action: "submit", draft: { rating, comment, anonymous: !input.showHandle } };
}
