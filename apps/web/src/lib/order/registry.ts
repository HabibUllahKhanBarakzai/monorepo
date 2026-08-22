import type { OrderStatus } from "@/lib/preloved/types";

export const ORDER_STATUS = {
	pending_payment: { label: "Awaiting payment", tone: "caution" },
	paid: { label: "Ready to fulfil", tone: "caution" },
	cod_confirmed: { label: "COD confirmed", tone: "caution" },
	fulfilment_planned: { label: "Handover planned", tone: "accent" },
	in_transit: { label: "In transit", tone: "accent" },
	delivered: { label: "Inspection window", tone: "positive" },
	completed: { label: "Complete", tone: "positive" },
	disputed: { label: "Disputed", tone: "critical" },
	refund_pending: { label: "Refund pending", tone: "caution" },
	refunded: { label: "Refunded", tone: "muted" },
	returned: { label: "Returned to seller", tone: "muted" },
	payment_failed: { label: "Payment failed", tone: "critical" },
	cancelled: { label: "Cancelled", tone: "muted" },
} as const satisfies Record<OrderStatus, { readonly label: string; readonly tone: string }>;

export function orderNumber(id: string): string {
	return `PL-${id.slice(0, 8).toUpperCase()}`;
}

export function orderStatusClass(status: OrderStatus): string {
	const tone = ORDER_STATUS[status].tone;
	if (tone === "positive") return "bg-positive-quiet text-positive";
	if (tone === "critical") return "bg-critical-quiet text-critical";
	if (tone === "caution") return "bg-caution-quiet text-caution";
	if (tone === "accent") return "bg-accent-quiet text-accent";
	return "bg-sunken text-ink-muted";
}
