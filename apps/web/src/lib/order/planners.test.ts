import { describe, expect, it } from "vitest";
import { planOrderAction } from "./planners";

function form(values: Record<string, string>): FormData {
	const data = new FormData();
	for (const [key, value] of Object.entries(values)) data.set(key, value);
	return data;
}

describe("planOrderAction", () => {
	it("builds a buyer dispute without carrying unrelated fields", () => {
		expect(
			planOrderAction(
				"buyer",
				form({
					order_id: "o-1",
					action: "open_dispute",
					reason: "damaged",
					explanation: "  Sleeve was torn  ",
				}),
			),
		).toEqual({
			ok: true,
			orderId: "o-1",
			action: { action: "open_dispute", reason: "damaged", explanation: "Sleeve was torn" },
		});
	});

	it("builds a seller fulfilment plan", () => {
		const plan = planOrderAction(
			"seller",
			form({
				order_id: "o-2",
				action: "plan_fulfilment",
				method: "self_ship",
				carrier: "TCS",
				tracking_number: "TCS123",
			}),
		);
		expect(plan).toMatchObject({
			ok: true,
			action: { action: "plan_fulfilment", method: "self_ship", tracking_number: "TCS123" },
		});
	});

	it("does not let a buyer submit an operations action", () => {
		expect(planOrderAction("buyer", form({ order_id: "o-3", action: "mark_delivered" }))).toEqual({
			ok: false,
			message: "That action is not available for this order.",
		});
	});

	it("requires an order id", () => {
		expect(planOrderAction("seller", form({ action: "dispatch_self_ship" }))).toEqual({
			ok: false,
			message: "The order is missing. Refresh and try again.",
		});
	});
});
