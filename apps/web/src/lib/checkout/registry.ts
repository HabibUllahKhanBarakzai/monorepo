import type { DeliveryMethod, PaymentMethod } from "@/lib/preloved/types";

export interface DeliveryOption {
	readonly value: DeliveryMethod;
	readonly label: string;
	readonly detail: string;
	readonly feePaisa: number;
}

export const DELIVERY_OPTIONS = {
	home_delivery: {
		value: "home_delivery",
		label: "Home delivery",
		detail: "Tracked · estimated 3–5 working days",
		feePaisa: 25_000,
	},
	pickup_point: {
		value: "pickup_point",
		label: "Courier pickup point",
		detail: "Choose the nearest point after payment · 3–6 days",
		feePaisa: 18_000,
	},
} as const satisfies Record<DeliveryMethod, DeliveryOption>;

export const DELIVERY_ORDER = ["home_delivery", "pickup_point"] as const satisfies readonly DeliveryMethod[];

export const PAYMENT_OPTIONS = {
	card: { value: "card", label: "Debit or credit card", detail: "Visa · Mastercard" },
	wallet: { value: "wallet", label: "Mobile wallet", detail: "JazzCash · Easypaisa" },
	cod: { value: "cod", label: "Cash on delivery", detail: "Pay shipping now · balance at your door" },
} as const satisfies Record<PaymentMethod, { value: PaymentMethod; label: string; detail: string }>;

export const PAYMENT_ORDER = ["card", "wallet", "cod"] as const satisfies readonly PaymentMethod[];

export const BUYER_PROTECTION_RATE_BPS = 500;
export const BUYER_PROTECTION_FLAT_PAISA = 5_000;
