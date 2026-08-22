"use server";

import { revalidatePath } from "next/cache";
import { redirect } from "next/navigation";
import type { OfferActionState } from "@/lib/negotiation/action-state";
import { planNegotiationAction, planNegotiationStart } from "@/lib/negotiation/planners";
import {
	actOnBuyerNegotiation,
	actOnSellerNegotiation,
	createNegotiation,
} from "@/lib/preloved/client.server";
import { getUserMessage, problemsByField } from "@/lib/preloved/result";
import { readSessionToken } from "@/lib/preloved/session.server";

export async function makeOffer(previous: OfferActionState, form: FormData): Promise<OfferActionState> {
	const listingId = text(form, "listing_id");
	const plan = planNegotiationStart({
		listingId,
		amount: text(form, "amount_pkr"),
		listPricePKR: number(form, "list_price_pkr"),
	});
	if (plan.action === "refuse") {
		return {
			status: "failed",
			attempt: previous.attempt + 1,
			message:
				plan.reason === "not_below_list_price"
					? "Enter an amount below the asking price, or use Buy now."
					: "Enter a valid offer of at least PKR 100.",
		};
	}
	const session = await readSessionToken();
	if (!session) redirect(`/signup?next=${encodeURIComponent(`offer:${listingId}`)}`);
	const result = await createNegotiation(session, plan.input);
	if (!result.ok) {
		return {
			status: "failed",
			attempt: previous.attempt + 1,
			message: getUserMessage(result.error),
			problems: problemsByField(result.error),
		};
	}
	redirect(`/offers/${result.data.id}`);
}

export async function buyerOfferAction(form: FormData): Promise<never> {
	return runOfferAction("buyer", form);
}

export async function sellerOfferAction(form: FormData): Promise<never> {
	return runOfferAction("seller", form);
}

async function runOfferAction(actor: "buyer" | "seller", form: FormData): Promise<never> {
	const negotiationId = text(form, "negotiation_id");
	const base = actor === "buyer" ? "/offers" : "/listings/offers";
	const plan = planNegotiationAction({
		action: text(form, "action"),
		expectedOfferId: text(form, "expected_offer_id"),
		amount: text(form, "amount_pkr"),
		listPricePKR: number(form, "list_price_pkr"),
	});
	if (plan.action === "refuse") {
		redirect(
			`${base}/${encodeURIComponent(negotiationId)}?error=${encodeURIComponent(actionPlanMessage(plan.reason))}`,
		);
	}
	const session = await readSessionToken();
	if (!session) redirect("/signup?next=browse");
	const result =
		actor === "buyer"
			? await actOnBuyerNegotiation(session, negotiationId, plan.input)
			: await actOnSellerNegotiation(session, negotiationId, plan.input);
	if (!result.ok) {
		redirect(
			`${base}/${encodeURIComponent(negotiationId)}?error=${encodeURIComponent(getUserMessage(result.error))}`,
		);
	}
	revalidatePath(base);
	revalidatePath(`${base}/${negotiationId}`);
	redirect(`${base}/${encodeURIComponent(negotiationId)}?saved=1`);
}

function actionPlanMessage(
	reason: "unknown_action" | "missing_offer" | "invalid_amount" | "not_below_list_price",
) {
	if (reason === "not_below_list_price") return "Enter a counter below the asking price.";
	if (reason === "invalid_amount") return "Enter a valid counter offer of at least PKR 100.";
	return "This offer changed. Refresh before responding.";
}

function text(form: FormData, name: string): string {
	return String(form.get(name) ?? "").trim();
}

function number(form: FormData, name: string): number {
	const value = Number(text(form, name));
	return Number.isSafeInteger(value) ? value : 0;
}
