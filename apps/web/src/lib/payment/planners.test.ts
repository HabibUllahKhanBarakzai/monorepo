import { describe, expect, it } from "vitest";
import { planPayoutAmount, planPayoutDestination } from "./planners";

function form(values: Record<string, string>): FormData {
	const data = new FormData();
	for (const [key, value] of Object.entries(values)) data.set(key, value);
	return data;
}

describe("planPayoutAmount", () => {
	it("converts whole PKR text to paisa", () => {
		expect(planPayoutAmount("12,500")).toEqual({ ok: true, data: 1_250_000 });
	});

	it.each(["", "0", "-5", "12.50", "words"])("rejects %j", (value) => {
		expect(planPayoutAmount(value).ok).toBe(false);
	});
});

describe("planPayoutDestination", () => {
	it("strips the spaces a bank prints in an IBAN and upper-cases it", () => {
		expect(
			planPayoutDestination(
				form({
					kind: "bank",
					account_holder_name: "  Sana   Riaz ",
					account_identifier: "pk36 scbl 0000 0011 2345 6702",
					bank_name: " Standard  Chartered ",
				}),
			),
		).toEqual({
			ok: true,
			data: {
				kind: "bank",
				account_holder_name: "Sana Riaz",
				account_identifier: "PK36SCBL0000001123456702",
				bank_name: "Standard Chartered",
			},
		});
	});

	it("drops a bank name left behind after switching to a wallet", () => {
		expect(
			planPayoutDestination(
				form({
					kind: "jazzcash",
					account_holder_name: "Sana Riaz",
					account_identifier: "0300 1234567",
					bank_name: "Standard Chartered",
				}),
			),
		).toEqual({
			ok: true,
			data: { kind: "jazzcash", account_holder_name: "Sana Riaz", account_identifier: "0300 1234567" },
		});
	});

	it("keeps a wallet number readable rather than stripping its spaces", () => {
		const plan = planPayoutDestination(
			form({ kind: "easypaisa", account_holder_name: "Sana Riaz", account_identifier: "0345  123 4567" }),
		);
		expect(plan.ok && plan.data.account_identifier).toBe("0345 123 4567");
	});

	it("requires a bank name for a bank transfer", () => {
		const plan = planPayoutDestination(
			form({
				kind: "bank",
				account_holder_name: "Sana Riaz",
				account_identifier: "PK36SCBL0000001123456702",
			}),
		);
		expect(plan.ok).toBe(false);
		expect(!plan.ok && plan.error.problems?.[0]?.field).toBe("bank_name");
	});

	it.each([
		["kind", { kind: "", account_holder_name: "Sana Riaz", account_identifier: "0300 1234567" }],
		[
			"account_holder_name",
			{ kind: "jazzcash", account_holder_name: "   ", account_identifier: "0300 1234567" },
		],
		["account_identifier", { kind: "jazzcash", account_holder_name: "Sana Riaz", account_identifier: "" }],
	])("reports a %s problem against the field the API names", (field, values) => {
		const plan = planPayoutDestination(form(values));
		expect(plan.ok).toBe(false);
		expect(!plan.ok && plan.error.problems?.[0]?.field).toBe(field);
	});

	it("refuses a destination kind the contract does not have", () => {
		const plan = planPayoutDestination(
			form({ kind: "paypal", account_holder_name: "Sana Riaz", account_identifier: "sana@example.test" }),
		);
		expect(plan.ok).toBe(false);
	});
});
