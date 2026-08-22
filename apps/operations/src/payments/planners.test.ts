import { describe, expect, it } from "vitest";
import { planManualPaymentDecision, planPayoutTransfer } from "./planners";

describe("planManualPaymentDecision", () => {
	it("normalizes a completed transfer", () => {
		expect(planManualPaymentDecision("mark_paid", " RAAST-42 ", " sent  manually ")).toEqual({
			ok: true,
			decision: { action: "mark_paid", manual_reference: "RAAST-42", note: "sent manually" },
		});
	});

	it("requires a reference for paid transfers", () => {
		expect(planManualPaymentDecision("mark_paid", "", "").ok).toBe(false);
	});

	it("requires a reason for failed transfers", () => {
		expect(planManualPaymentDecision("mark_failed", "", "no").ok).toBe(false);
	});
});

describe("planPayoutTransfer", () => {
	const base = {
		id: "p1",
		seller_user_id: "s1",
		amount_paisa: 1_250_000,
		status: "requested",
		requested_at: "2026-08-22T10:00:00Z",
		processed_at: null,
	} as const;

	it("reads a bank snapshot into a transfer instruction", () => {
		expect(
			planPayoutTransfer({
				...base,
				destination_kind: "bank",
				destination_masked_identifier: "PK36 •••• 6702",
				destination_bank_name: "Standard Chartered",
				destination_account_holder: "Sana Riaz",
				destination_account_identifier: "PK36SCBL0000001123456702",
			}),
		).toEqual({
			methodLabel: "Bank / IBFT",
			identifierLabel: "IBAN",
			identifier: "PK36SCBL0000001123456702",
			accountHolder: "Sana Riaz",
			bankName: "Standard Chartered",
			legacy: false,
		});
	});

	it("reads a wallet snapshot with no bank name", () => {
		const instruction = planPayoutTransfer({
			...base,
			destination_kind: "jazzcash",
			destination_masked_identifier: "+92 300 ••• ••67",
			destination_account_holder: "Sana Riaz",
			destination_account_identifier: "+923001234567",
		});
		expect(instruction.bankName).toBeNull();
		expect(instruction.methodLabel).toBe("JazzCash");
		expect(instruction.identifierLabel).toBe("Wallet number");
	});

	it("flags a backfilled legacy row instead of presenting it as an account", () => {
		const instruction = planPayoutTransfer({
			...base,
			destination_kind: "bank",
			destination_masked_identifier: "Legacy record",
			destination_bank_name: "Legacy manual transfer",
			destination_account_holder: "Legacy payout destination",
			destination_account_identifier: "legacy-2f1c",
		});
		expect(instruction.legacy).toBe(true);
	});
});
