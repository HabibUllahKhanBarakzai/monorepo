import type { NegotiationStatus } from "@/lib/preloved/types";

export const NEGOTIATION_STATUS = {
	active: { label: "In negotiation", tone: "caution" },
	accepted: { label: "Accepted", tone: "positive" },
	rejected: { label: "Declined", tone: "critical" },
	withdrawn: { label: "Withdrawn", tone: "neutral" },
	expired: { label: "Expired", tone: "neutral" },
	purchased: { label: "Purchased", tone: "positive" },
	unavailable: { label: "Item sold", tone: "neutral" },
} as const satisfies Record<NegotiationStatus, { readonly label: string; readonly tone: string }>;

export const OFFER_WINDOW_HOURS = 48;
export const ACCEPTED_CHECKOUT_WINDOW_HOURS = 24;
