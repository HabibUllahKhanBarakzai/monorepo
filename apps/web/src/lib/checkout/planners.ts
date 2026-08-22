import type { DeliveryMethod, OrderDraft, PaymentMethod } from "@/lib/preloved/types";
import { BUYER_PROTECTION_FLAT_PAISA, BUYER_PROTECTION_RATE_BPS, DELIVERY_OPTIONS } from "./registry";

export interface CheckoutTotals {
	readonly itemPaisa: number;
	readonly deliveryPaisa: number;
	readonly protectionPaisa: number;
	readonly totalPaisa: number;
}

export function calculateCheckoutTotals(
	itemPricePKR: number,
	deliveryMethod: DeliveryMethod,
): CheckoutTotals {
	const itemPaisa = itemPricePKR * 100;
	const protectionPaisa =
		Math.trunc((itemPaisa * BUYER_PROTECTION_RATE_BPS) / 10_000) + BUYER_PROTECTION_FLAT_PAISA;
	const deliveryPaisa = DELIVERY_OPTIONS[deliveryMethod].feePaisa;
	return {
		itemPaisa,
		deliveryPaisa,
		protectionPaisa,
		totalPaisa: itemPaisa + deliveryPaisa + protectionPaisa,
	};
}

export function formatPaisa(paisa: number): string {
	return new Intl.NumberFormat("en-PK", {
		style: "currency",
		currency: "PKR",
		minimumFractionDigits: 0,
		maximumFractionDigits: 0,
	}).format(paisa / 100);
}

export type CheckoutDraftPlan =
	| { action: "submit"; draft: OrderDraft }
	| { action: "refuse"; reason: "unknown_delivery" | "unknown_payment" };

export function planCheckoutDraft(input: {
	readonly listingId: string;
	readonly idempotencyKey: string;
	readonly paymentMethod: string;
	readonly deliveryMethod: string;
	readonly firstName: string;
	readonly lastName: string;
	readonly addressLine: string;
	readonly city: string;
	readonly landmark: string;
	readonly phone: string;
	readonly acceptedOfferId?: string;
}): CheckoutDraftPlan {
	if (!isDeliveryMethod(input.deliveryMethod)) return { action: "refuse", reason: "unknown_delivery" };
	if (!isPaymentMethod(input.paymentMethod)) return { action: "refuse", reason: "unknown_payment" };

	return {
		action: "submit",
		draft: {
			listing_id: input.listingId,
			idempotency_key: input.idempotencyKey,
			...(input.acceptedOfferId ? { accepted_offer_id: input.acceptedOfferId } : {}),
			payment_method: input.paymentMethod,
			delivery_method: input.deliveryMethod,
			address: {
				first_name: input.firstName,
				last_name: input.lastName,
				line: input.addressLine,
				city: input.city,
				landmark: input.landmark,
				phone: input.phone,
			},
		},
	};
}

export type HostedRedirectPlan =
	| { action: "redirect"; url: string }
	| { action: "refuse"; reason: "missing_url" | "invalid_url" | "unsafe_protocol" };

/** Fail closed before following a provider-authored URL. Local HTTP is allowed only for the development stand-in. */
export function planHostedRedirect(raw: string | undefined, allowLocalHttp: boolean): HostedRedirectPlan {
	if (!raw) return { action: "refuse", reason: "missing_url" };
	let url: URL;
	try {
		url = new URL(raw);
	} catch {
		return { action: "refuse", reason: "invalid_url" };
	}
	if (url.username || url.password) return { action: "refuse", reason: "invalid_url" };
	if (url.protocol === "https:") return { action: "redirect", url: url.toString() };
	const local = url.hostname === "localhost" || url.hostname === "127.0.0.1" || url.hostname === "::1";
	if (allowLocalHttp && url.protocol === "http:" && local) return { action: "redirect", url: url.toString() };
	return { action: "refuse", reason: "unsafe_protocol" };
}

function isDeliveryMethod(value: string): value is DeliveryMethod {
	return value === "home_delivery" || value === "pickup_point";
}

function isPaymentMethod(value: string): value is PaymentMethod {
	return value === "card" || value === "wallet" || value === "cod";
}
