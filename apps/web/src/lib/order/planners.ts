import type { OrderAction } from "@/lib/preloved/types";

export type OrderActor = "buyer" | "seller";

export type OrderActionPlan =
	| { readonly ok: true; readonly orderId: string; readonly action: OrderAction }
	| { readonly ok: false; readonly message: string };

/** Convert untrusted form fields into the narrow API action union. */
export function planOrderAction(actor: OrderActor, form: FormData): OrderActionPlan {
	const orderId = text(form, "order_id");
	const action = text(form, "action");
	if (!orderId) return { ok: false, message: "The order is missing. Refresh and try again." };

	if (actor === "buyer" && action === "accept_delivery") return { ok: true, orderId, action: { action } };
	if (actor === "buyer" && action === "withdraw_dispute") return { ok: true, orderId, action: { action } };
	if (actor === "buyer" && action === "open_dispute") {
		return {
			ok: true,
			orderId,
			action: {
				action,
				reason: text(form, "reason") as OrderAction["reason"],
				explanation: text(form, "explanation"),
			},
		};
	}
	if (actor === "seller" && action === "dispatch_self_ship") return { ok: true, orderId, action: { action } };
	if (actor === "seller" && action === "plan_fulfilment") {
		return {
			ok: true,
			orderId,
			action: {
				action,
				method: text(form, "method") as OrderAction["method"],
				carrier: text(form, "carrier"),
				tracking_number: text(form, "tracking_number"),
				pickup_window: text(form, "pickup_window"),
			},
		};
	}
	return { ok: false, message: "That action is not available for this order." };
}

function text(form: FormData, key: string): string {
	return String(form.get(key) ?? "").trim();
}
