import type { Order, OrderAction, OrderStatus } from "@/api/types";
import { isOrderStatus } from "./registry";

export type OrderActionPlan =
	| { readonly ok: true; readonly action: OrderAction }
	| { readonly ok: false; readonly message: string };

export function planOrderFilter(rawStatus: string | null): OrderStatus | undefined {
	return rawStatus && isOrderStatus(rawStatus) ? rawStatus : undefined;
}

export function planCourierAction(order: Pick<Order, "status" | "payment_method" | "cod">): OrderActionPlan {
	if (order.status === "fulfilment_planned") return { ok: true, action: { action: "mark_in_transit" } };
	if (order.status === "in_transit" && (order.payment_method !== "cod" || order.cod?.status === "collected"))
		return { ok: true, action: { action: "mark_delivered" } };
	return { ok: false, message: "No courier transition is available at this stage." };
}

export function planCODCollection(rawReference: string): OrderActionPlan {
	const collectionReference = rawReference.trim().replace(/\s+/g, " ");
	if (collectionReference.length < 3 || collectionReference.length > 120)
		return { ok: false, message: "Enter the courier collection reference." };
	return { ok: true, action: { action: "record_cod_collection", collection_reference: collectionReference } };
}

export function planCODReturn(rawReason: string): OrderActionPlan {
	const returnReason = rawReason.trim().replace(/\s+/g, " ");
	if (returnReason.length < 10 || returnReason.length > 500)
		return { ok: false, message: "Record the return reason in 10 to 500 characters." };
	return { ok: true, action: { action: "mark_returned", return_reason: returnReason } };
}

export function planDisputeResolution(rawResolution: string, rawNote: string): OrderActionPlan {
	const note = rawNote.trim().replace(/\s+/g, " ");
	if (rawResolution !== "refund_buyer" && rawResolution !== "release_seller") {
		return { ok: false, message: "Choose a dispute decision." };
	}
	if (note.length < 10 || note.length > 1000) {
		return { ok: false, message: "Record the decision in 10 to 1,000 characters." };
	}
	return { ok: true, action: { action: "resolve_dispute", resolution: rawResolution, note } };
}
