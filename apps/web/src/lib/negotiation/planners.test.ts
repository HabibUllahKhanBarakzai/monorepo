import { describe, expect, it } from "vitest";
import type { Negotiation } from "@/lib/preloved/types";
import {
	planAcceptedCheckout,
	planNegotiationAction,
	planNegotiationStart,
	resolveNegotiationActions,
} from "./planners";

describe("planNegotiationStart", () => {
	it("normalizes a comma-grouped PKR amount", () => {
		expect(planNegotiationStart({ listingId: "listing-1", amount: "10,500", listPricePKR: 12_500 })).toEqual({
			action: "submit",
			input: { listing_id: "listing-1", amount_pkr: 10_500 },
		});
	});

	it("refuses full-price offers because Buy now already covers them", () => {
		expect(planNegotiationStart({ listingId: "listing-1", amount: "12500", listPricePKR: 12_500 })).toEqual({
			action: "refuse",
			reason: "not_below_list_price",
		});
	});
});

describe("planNegotiationAction", () => {
	it("does not carry a counter amount into an accept action", () => {
		expect(
			planNegotiationAction({
				action: "accept",
				expectedOfferId: "offer-1",
				amount: "9000",
				listPricePKR: 12_500,
			}),
		).toEqual({ action: "submit", input: { action: "accept", expected_offer_id: "offer-1" } });
	});

	it("builds a validated counter proposal", () => {
		expect(
			planNegotiationAction({
				action: "counter",
				expectedOfferId: "offer-1",
				amount: "11,000",
				listPricePKR: 12_500,
			}),
		).toEqual({
			action: "submit",
			input: { action: "counter", expected_offer_id: "offer-1", amount_pkr: 11_000 },
		});
	});
});

describe("resolveNegotiationActions", () => {
	it("lets the seller respond to a buyer proposal but not withdraw it", () => {
		const actions = resolveNegotiationActions(thread("buyer", "active"), "seller");
		expect(actions).toMatchObject({
			canAccept: true,
			canReject: true,
			canCounter: true,
			canWithdraw: false,
			canCheckout: false,
		});
	});

	it("lets only the buyer check out an accepted proposal", () => {
		expect(resolveNegotiationActions(thread("seller", "accepted"), "buyer").canCheckout).toBe(true);
		expect(resolveNegotiationActions(thread("seller", "accepted"), "seller").canCheckout).toBe(false);
	});
});

describe("planAcceptedCheckout", () => {
	it("selects the accepted proposal without accepting a display price from the URL", () => {
		expect(planAcceptedCheckout(thread("seller", "accepted"), "listing-1")).toEqual({
			action: "use",
			acceptedOfferId: "offer-1",
			amountPKR: 11_000,
		});
	});

	it("refuses an accepted conversation for a different listing", () => {
		expect(planAcceptedCheckout(thread("seller", "accepted"), "listing-2")).toEqual({
			action: "refuse",
			reason: "wrong_listing",
		});
	});
});

function thread(proposedBy: "buyer" | "seller", status: Negotiation["status"]): Negotiation {
	return {
		id: "negotiation-1",
		listing_id: "listing-1",
		variant_id: "variant-1",
		title: "Silk formal suit",
		buyer_handle: "buyer",
		seller_handle: "seller",
		list_price_pkr: 12_500,
		current_list_price_pkr: 12_500,
		status,
		accepted_offer_id: status === "accepted" ? "offer-1" : null,
		listing_available: true,
		proposals: [
			{
				id: "offer-1",
				amount_pkr: 11_000,
				proposed_by: proposedBy,
				status: status === "accepted" ? "accepted" : "pending",
				expires_at: "2026-08-24T10:00:00Z",
				accepted_expires_at: status === "accepted" ? "2026-08-23T10:00:00Z" : null,
				created_at: "2026-08-22T10:00:00Z",
			},
		],
		created_at: "2026-08-22T10:00:00Z",
		updated_at: "2026-08-22T10:00:00Z",
	};
}
