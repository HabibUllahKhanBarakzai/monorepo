import type { OrderStatus } from "@/api/types";

interface StatusDefinition {
	readonly label: string;
	readonly tone: "neutral" | "info" | "positive" | "warning" | "critical";
}

export const ORDER_STATUS = {
	pending_payment: { label: "Awaiting payment", tone: "warning" },
	paid: { label: "Ready to fulfil", tone: "warning" },
	cod_confirmed: { label: "COD confirmed", tone: "warning" },
	fulfilment_planned: { label: "Handover planned", tone: "info" },
	in_transit: { label: "In transit", tone: "info" },
	delivered: { label: "Inspection window", tone: "positive" },
	completed: { label: "Complete", tone: "positive" },
	disputed: { label: "Disputed", tone: "critical" },
	refund_pending: { label: "Refund pending", tone: "warning" },
	refunded: { label: "Refunded", tone: "neutral" },
	returned: { label: "Returned", tone: "neutral" },
	payment_failed: { label: "Payment failed", tone: "critical" },
	cancelled: { label: "Cancelled", tone: "neutral" },
} as const satisfies Record<OrderStatus, StatusDefinition>;

export const ORDER_FILTERS = [
	{ value: "", label: "All" },
	{ value: "paid", label: ORDER_STATUS.paid.label },
	{ value: "cod_confirmed", label: ORDER_STATUS.cod_confirmed.label },
	{ value: "fulfilment_planned", label: ORDER_STATUS.fulfilment_planned.label },
	{ value: "in_transit", label: ORDER_STATUS.in_transit.label },
	{ value: "delivered", label: ORDER_STATUS.delivered.label },
	{ value: "disputed", label: ORDER_STATUS.disputed.label },
	{ value: "refund_pending", label: ORDER_STATUS.refund_pending.label },
	{ value: "returned", label: ORDER_STATUS.returned.label },
] as const satisfies readonly { readonly value: "" | OrderStatus; readonly label: string }[];

export function orderNumber(id: string): string {
	return `PL-${id.slice(0, 8).toUpperCase()}`;
}

export function isOrderStatus(value: string): value is OrderStatus {
	return value in ORDER_STATUS;
}
