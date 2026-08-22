import type { PayoutDestinationDraft } from "@/lib/preloved/types";
import type { Result } from "@/lib/preloved/result";
import { invalidError, success } from "@/lib/preloved/result";
import { isPayoutDestinationKind, PAYOUT_DESTINATIONS } from "./registry";

export function planPayoutAmount(value: string): Result<number> {
	const amountPkr = Number(value.replaceAll(",", "").trim());
	if (!Number.isSafeInteger(amountPkr) || amountPkr <= 0) {
		return invalidError(
			[{ field: "amount_pkr", code: "invalid", message: "Enter a whole PKR amount greater than zero." }],
			"Enter a whole PKR amount greater than zero.",
		);
	}
	return success(amountPkr * 100);
}

/**
 * Shapes a payout destination form into the request the API accepts.
 *
 * This is not the validation — Go owns that, because a malformed IBAN reaching
 * the operations queue is a failed transfer, and the browser is not where money
 * decisions get to be final. What this does own is the shape: strip the spaces
 * banks print for readability, collapse the whitespace a paste leaves behind,
 * and drop a bank name the seller typed before switching to a wallet, so the
 * server is never asked to reject something the form already knows is wrong.
 *
 * Field names match the API's problem fields exactly, so a server rejection
 * renders under the right input with no mapping table in between.
 */
export function planPayoutDestination(form: FormData): Result<PayoutDestinationDraft> {
	const kind = text(form, "kind");
	if (!isPayoutDestinationKind(kind)) {
		return invalidError(
			[{ field: "kind", code: "required", message: "Choose where to send your money." }],
			"Choose where to send your money.",
		);
	}

	const profile = PAYOUT_DESTINATIONS[kind];
	const accountHolderName = collapse(text(form, "account_holder_name"));
	const accountIdentifier =
		kind === "bank"
			? text(form, "account_identifier").replaceAll(/\s/gu, "").toUpperCase()
			: collapse(text(form, "account_identifier"));

	if (accountHolderName === "") {
		return invalidError(
			[{ field: "account_holder_name", code: "required", message: "Enter the name on the account." }],
			"Enter the name on the account.",
		);
	}
	if (accountIdentifier === "") {
		return invalidError(
			[
				{
					field: "account_identifier",
					code: "required",
					message: `Enter your ${profile.identifierLabel}.`,
				},
			],
			`Enter your ${profile.identifierLabel}.`,
		);
	}

	const draft: PayoutDestinationDraft = {
		kind,
		account_holder_name: accountHolderName,
		account_identifier: accountIdentifier,
	};
	if (!profile.needsBankName) return success(draft);

	const bankName = collapse(text(form, "bank_name"));
	if (bankName === "") {
		return invalidError(
			[{ field: "bank_name", code: "required", message: "Enter the bank that holds the account." }],
			"Enter the bank that holds the account.",
		);
	}
	return success({ ...draft, bank_name: bankName });
}

function text(form: FormData, key: string): string {
	return String(form.get(key) ?? "").trim();
}

function collapse(value: string): string {
	return value.split(/\s+/u).filter(Boolean).join(" ");
}
