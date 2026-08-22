import { describe, expect, it } from "vitest";
import { calculateCheckoutTotals, planCheckoutDraft, planHostedRedirect } from "./planners";

describe("calculateCheckoutTotals", () => {
	it("adds the exact protection formula and selected delivery fee", () => {
		expect(calculateCheckoutTotals(12_500, "home_delivery")).toEqual({
			itemPaisa: 1_250_000,
			deliveryPaisa: 25_000,
			protectionPaisa: 67_500,
			totalPaisa: 1_342_500,
		});
	});
});

describe("planHostedRedirect", () => {
	it("accepts a provider HTTPS URL", () => {
		expect(planHostedRedirect("https://payments.example/checkout/1", false)).toEqual({
			action: "redirect",
			url: "https://payments.example/checkout/1",
		});
	});

	it("allows local HTTP only for development", () => {
		expect(planHostedRedirect("http://localhost:3000/checkout/provider-demo", true).action).toBe("redirect");
		expect(planHostedRedirect("http://localhost:3000/checkout/provider-demo", false)).toEqual({
			action: "refuse",
			reason: "unsafe_protocol",
		});
	});

	it("rejects credential-bearing and unsafe URLs", () => {
		expect(planHostedRedirect("https://user:secret@payments.example", false).action).toBe("refuse");
		expect(planHostedRedirect("javascript:alert(1)", true).action).toBe("refuse");
	});
});

describe("planCheckoutDraft", () => {
	it("passes an opaque accepted-offer identifier without accepting a browser-authored price", () => {
		const plan = planCheckoutDraft({
			listingId: "listing",
			idempotencyKey: "key",
			acceptedOfferId: "offer",
			paymentMethod: "card",
			deliveryMethod: "home_delivery",
			firstName: "Ayesha",
			lastName: "Khan",
			addressLine: "Street 1",
			city: "lahore",
			landmark: "",
			phone: "03001234567",
		});
		expect(plan.action).toBe("submit");
		if (plan.action === "submit") expect(plan.draft.accepted_offer_id).toBe("offer");
	});

	it("refuses payment values outside the contract", () => {
		const plan = planCheckoutDraft({
			listingId: "listing",
			idempotencyKey: "key",
			paymentMethod: "cash",
			deliveryMethod: "home_delivery",
			firstName: "Ayesha",
			lastName: "Khan",
			addressLine: "Street 1",
			city: "lahore",
			landmark: "",
			phone: "03001234567",
		});
		expect(plan).toEqual({ action: "refuse", reason: "unknown_payment" });
	});

	it("passes COD as a backend-validated payment choice", () => {
		const plan = planCheckoutDraft({
			listingId: "listing",
			idempotencyKey: "key",
			paymentMethod: "cod",
			deliveryMethod: "home_delivery",
			firstName: "Ayesha",
			lastName: "Khan",
			addressLine: "Street 1",
			city: "lahore",
			landmark: "",
			phone: "03001234567",
		});
		expect(plan.action).toBe("submit");
		if (plan.action === "submit") expect(plan.draft.payment_method).toBe("cod");
	});
});
