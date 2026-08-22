import type { ReviewModerationDecision } from "@/api/types";

export function planReviewModeration(
	action: string,
	note: string,
):
	| { readonly ok: true; readonly decision: ReviewModerationDecision }
	| { readonly ok: false; readonly message: string } {
	const normalized = note.trim().replace(/\s+/g, " ");
	if (action !== "hide" && action !== "restore") return { ok: false, message: "Choose hide or restore." };
	if (normalized.length < 5 || normalized.length > 500)
		return { ok: false, message: "Record a moderation reason in 5 to 500 characters." };
	return { ok: true, decision: { action, note: normalized } };
}
