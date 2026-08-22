import { request } from "@/api/client";
import type { ModerationDecision, ModerationListingReview, ModerationListingSummary } from "@/api/types";

export async function listReviewQueue() {
	const result = await request<{ listings: readonly ModerationListingSummary[] }>({
		method: "GET",
		path: "/v1/moderation/listings",
		retryable: true,
	});
	return result.ok ? { ok: true as const, data: result.data.listings } : result;
}

export function fetchListingReview(listingId: string) {
	return request<ModerationListingReview>({
		method: "GET",
		path: `/v1/moderation/listings/${encodeURIComponent(listingId)}`,
		retryable: true,
	});
}

export function decideListingReview(listingId: string, decision: ModerationDecision) {
	return request<unknown>({
		method: "POST",
		path: `/v1/moderation/listings/${encodeURIComponent(listingId)}/actions`,
		body: decision,
	});
}
