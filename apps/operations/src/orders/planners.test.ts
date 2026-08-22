import { describe, expect, it } from "vitest";
import {
	planCODCollection,
	planCODReturn,
	planCourierAction,
	planDisputeResolution,
	planOrderFilter,
} from "./planners";

describe("order operation planners", () => {
	it("maps only a planned handover to in transit", () => {
		expect(planCourierAction({ status: "fulfilment_planned", payment_method: "card", cod: null })).toEqual({
			ok: true,
			action: { action: "mark_in_transit" },
		});
		expect(planCourierAction({ status: "delivered", payment_method: "card", cod: null }).ok).toBe(false);
	});

	it("requires COD collection before delivery and normalizes manual records", () => {
		expect(
			planCourierAction({
				status: "in_transit",
				payment_method: "cod",
				cod: { status: "confirmed" } as never,
			}).ok,
		).toBe(false);
		expect(planCODCollection("  COD  9271 ")).toEqual({
			ok: true,
			action: { action: "record_cod_collection", collection_reference: "COD 9271" },
		});
		expect(planCODReturn("  Buyer was unavailable after three attempts. ").ok).toBe(true);
	});

	it("normalizes a recorded dispute decision", () => {
		expect(planDisputeResolution("refund_buyer", "  Photos confirm   undisclosed damage. ")).toEqual({
			ok: true,
			action: {
				action: "resolve_dispute",
				resolution: "refund_buyer",
				note: "Photos confirm undisclosed damage.",
			},
		});
	});

	it("fails closed on an unknown queue filter", () => {
		expect(planOrderFilter("something-new")).toBeUndefined();
	});
});
