"use server";

import { revalidatePath } from "next/cache";
import { planReviewSubmission } from "@/lib/review/planners";
import { submitOrderReview } from "@/lib/preloved/client.server";
import { getUserMessage } from "@/lib/preloved/result";
import { readSessionToken } from "@/lib/preloved/session.server";

export interface ReviewActionState {
	readonly status: "idle" | "error" | "success";
	readonly message: string;
}
export const IDLE_REVIEW_STATE: ReviewActionState = { status: "idle", message: "" };

export async function submitReviewAction(
	_state: ReviewActionState,
	formData: FormData,
): Promise<ReviewActionState> {
	const session = await readSessionToken();
	if (!session) return { status: "error", message: "Sign in again to review this order." };
	const orderId = String(formData.get("order_id") ?? "");
	const plan = planReviewSubmission({
		rating: String(formData.get("rating") ?? ""),
		comment: String(formData.get("comment") ?? ""),
		showHandle: formData.get("show_handle") === "on",
	});
	if (plan.action === "error") return { status: "error", message: plan.message };
	const result = await submitOrderReview(session, orderId, plan.draft);
	if (!result.ok) return { status: "error", message: getUserMessage(result.error) };
	revalidatePath(`/purchases/${orderId}`);
	revalidatePath(`/sellers`);
	return { status: "success", message: "Your verified review is now published." };
}
