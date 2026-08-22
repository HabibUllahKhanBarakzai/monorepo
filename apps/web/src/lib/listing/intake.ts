import type { ListingIntakeSession } from "@/lib/preloved/types";

export interface ListingConversationMessage {
	readonly id: string;
	readonly author: "seller" | "assistant";
	readonly text: string;
}

export const READY_FOR_REVIEW_MESSAGE =
	"Your listing is ready to review. Check the draft and edit anything that does not look right.";

/** Rebuild the visible conversation from seller-owned, persisted turns. */
export function planListingConversation(
	history: ListingIntakeSession["history"],
): readonly ListingConversationMessage[] {
	return history.flatMap((entry) => {
		const seller = entry.seller_text
			? [{ id: entry.message_id, author: "seller" as const, text: entry.seller_text }]
			: [];
		const assistantText =
			entry.next_question?.text ?? (entry.ready_for_review ? READY_FOR_REVIEW_MESSAGE : undefined);
		return assistantText
			? [...seller, { id: `reply-${entry.message_id}`, author: "assistant" as const, text: assistantText }]
			: seller;
	});
}
