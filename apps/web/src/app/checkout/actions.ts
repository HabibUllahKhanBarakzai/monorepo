"use server";

import { redirect } from "next/navigation";
import { confirmDemoPayment, createOrder } from "@/lib/preloved/client.server";
import { getUserMessage, problemsByField } from "@/lib/preloved/result";
import { readSessionToken } from "@/lib/preloved/session.server";
import type { CheckoutActionState } from "@/lib/checkout/action-state";
import { planCheckoutDraft, planHostedRedirect } from "@/lib/checkout/planners";

export async function startCheckout(
	previous: CheckoutActionState,
	form: FormData,
): Promise<CheckoutActionState> {
	const plan = planCheckoutDraft({
		listingId: text(form, "listing_id"),
		idempotencyKey: text(form, "idempotency_key"),
		paymentMethod: text(form, "payment_method"),
		deliveryMethod: text(form, "delivery_method"),
		firstName: text(form, "first_name"),
		lastName: text(form, "last_name"),
		addressLine: text(form, "address_line"),
		city: text(form, "city"),
		landmark: text(form, "landmark"),
		phone: text(form, "phone"),
		acceptedOfferId: text(form, "accepted_offer_id") || undefined,
	});
	if (plan.action === "refuse") {
		return {
			status: "failed",
			attempt: previous.attempt + 1,
			message: "Choose valid delivery and payment options.",
		};
	}

	const sessionToken = await readSessionToken();
	if (!sessionToken) redirect(`/signup?next=${encodeURIComponent(`checkout:${plan.draft.listing_id}`)}`);

	const result = await createOrder(sessionToken, plan.draft);
	if (!result.ok) {
		return {
			status: "failed",
			attempt: previous.attempt + 1,
			message: getUserMessage(result.error),
			problems: problemsByField(result.error),
		};
	}

	const destination = planHostedRedirect(
		result.data.provider_redirect_url,
		process.env.NODE_ENV !== "production",
	);
	if (destination.action === "refuse") {
		return {
			status: "failed",
			attempt: previous.attempt + 1,
			message: "The payment provider returned an unsafe redirect. Your card was not charged.",
		};
	}
	redirect(destination.url);
}

export async function authorizeDemoPayment(
	previous: CheckoutActionState,
	form: FormData,
): Promise<CheckoutActionState> {
	const attemptId = text(form, "attempt_id");
	const token = text(form, "token");
	if (!attemptId || !token) {
		return {
			status: "failed",
			attempt: previous.attempt + 1,
			message: "This payment session is incomplete.",
		};
	}
	const result = await confirmDemoPayment({ attempt_id: attemptId, token });
	if (!result.ok) {
		return { status: "failed", attempt: previous.attempt + 1, message: getUserMessage(result.error) };
	}
	redirect(`/checkout/return?order=${encodeURIComponent(result.data.id)}`);
}

function text(form: FormData, name: string): string {
	return String(form.get(name) ?? "").trim();
}
