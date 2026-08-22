import type {
	Negotiation,
	NegotiationAction,
	NegotiationProposal,
	NegotiationStart,
} from "@/lib/preloved/types";

export type NegotiationActor = "buyer" | "seller";

export type StartNegotiationPlan =
	| { readonly action: "submit"; readonly input: NegotiationStart }
	| { readonly action: "refuse"; readonly reason: "invalid_amount" | "not_below_list_price" };

export function planNegotiationStart(input: {
	readonly listingId: string;
	readonly amount: string;
	readonly listPricePKR: number;
}): StartNegotiationPlan {
	const amount = parsePKR(input.amount);
	if (amount === null || amount < 100) return { action: "refuse", reason: "invalid_amount" };
	if (amount >= input.listPricePKR) return { action: "refuse", reason: "not_below_list_price" };
	return { action: "submit", input: { listing_id: input.listingId, amount_pkr: amount } };
}

export type NegotiationActionPlan =
	| { readonly action: "submit"; readonly input: NegotiationAction }
	| {
			readonly action: "refuse";
			readonly reason: "unknown_action" | "missing_offer" | "invalid_amount" | "not_below_list_price";
	  };

export function planNegotiationAction(input: {
	readonly action: string;
	readonly expectedOfferId: string;
	readonly amount: string;
	readonly listPricePKR: number;
}): NegotiationActionPlan {
	if (!input.expectedOfferId) return { action: "refuse", reason: "missing_offer" };
	if (input.action === "accept" || input.action === "reject" || input.action === "withdraw") {
		return {
			action: "submit",
			input: { action: input.action, expected_offer_id: input.expectedOfferId },
		};
	}
	if (input.action !== "counter") return { action: "refuse", reason: "unknown_action" };
	const amount = parsePKR(input.amount);
	if (amount === null || amount < 100) return { action: "refuse", reason: "invalid_amount" };
	if (amount >= input.listPricePKR) return { action: "refuse", reason: "not_below_list_price" };
	return {
		action: "submit",
		input: { action: "counter", expected_offer_id: input.expectedOfferId, amount_pkr: amount },
	};
}

export interface NegotiationActions {
	readonly current: NegotiationProposal | null;
	readonly canAccept: boolean;
	readonly canReject: boolean;
	readonly canCounter: boolean;
	readonly canWithdraw: boolean;
	readonly canCheckout: boolean;
}

export type AcceptedCheckoutPlan =
	| { readonly action: "use"; readonly acceptedOfferId: string; readonly amountPKR: number }
	| {
			readonly action: "refuse";
			readonly reason: "wrong_listing" | "not_accepted" | "missing_offer" | "listing_unavailable";
	  };

/** Select display data only; the API re-resolves and locks this offer before it prices an order. */
export function planAcceptedCheckout(thread: Negotiation, listingId: string): AcceptedCheckoutPlan {
	if (thread.listing_id !== listingId) return { action: "refuse", reason: "wrong_listing" };
	if (thread.status !== "accepted") return { action: "refuse", reason: "not_accepted" };
	if (!thread.listing_available) return { action: "refuse", reason: "listing_unavailable" };
	if (!thread.accepted_offer_id) return { action: "refuse", reason: "missing_offer" };
	const accepted = thread.proposals.find((proposal) => proposal.id === thread.accepted_offer_id);
	if (!accepted || accepted.status !== "accepted") return { action: "refuse", reason: "missing_offer" };
	return { action: "use", acceptedOfferId: accepted.id, amountPKR: accepted.amount_pkr };
}

/** Resolve actor controls from canonical thread state; components only render this plan. */
export function resolveNegotiationActions(thread: Negotiation, actor: NegotiationActor): NegotiationActions {
	const current = thread.proposals.at(-1) ?? null;
	const pending = thread.status === "active" && thread.listing_available && current?.status === "pending";
	const own = current?.proposed_by === actor;
	return {
		current,
		canAccept: pending && !own,
		canReject: pending && !own,
		canCounter: pending && !own,
		canWithdraw: pending && own,
		canCheckout:
			actor === "buyer" &&
			thread.status === "accepted" &&
			thread.listing_available &&
			Boolean(thread.accepted_offer_id),
	};
}

export function formatOfferExpiry(value: string, now = new Date()): string {
	const expires = new Date(value);
	const milliseconds = expires.getTime() - now.getTime();
	if (milliseconds <= 0) return "Expired";
	const hours = Math.ceil(milliseconds / 3_600_000);
	if (hours < 24) return `${hours}h remaining`;
	const days = Math.ceil(hours / 24);
	return `${days}d remaining`;
}

function parsePKR(raw: string): number | null {
	const normalized = raw.trim().replaceAll(",", "");
	if (!/^\d+$/.test(normalized)) return null;
	const amount = Number(normalized);
	return Number.isSafeInteger(amount) ? amount : null;
}
