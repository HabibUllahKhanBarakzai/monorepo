import { request } from "@/api/client";
import type { Review, ReviewModerationDecision } from "@/api/types";

export async function listReviews() {
	const result = await request<{ reviews: readonly Review[] }>({
		method: "GET",
		path: "/v1/maintenance/reviews",
		retryable: true,
	});
	return result.ok ? { ok: true as const, data: result.data.reviews } : result;
}
export function moderateReview(id: string, decision: ReviewModerationDecision) {
	return request<Review>({
		method: "POST",
		path: `/v1/maintenance/reviews/${encodeURIComponent(id)}`,
		body: decision,
	});
}
