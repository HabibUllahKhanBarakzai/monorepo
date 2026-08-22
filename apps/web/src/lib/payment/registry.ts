import type { PayoutDestinationKind } from "@/lib/preloved/types";

interface PayoutDestinationProfile {
	/** What the seller calls this, not what the database calls it. */
	readonly label: string;
	/** The label on the identifier input, which differs per kind. */
	readonly identifierLabel: string;
	readonly identifierHint: string;
	readonly identifierPlaceholder: string;
	/** Only a bank transfer needs a bank named. */
	readonly needsBankName: boolean;
}

/**
 * The single source of truth for the three destinations Preloved can pay to.
 *
 * `satisfies Record<PayoutDestinationKind, …>` is doing real work: when the API
 * contract adds a fourth kind, this stops compiling instead of quietly
 * rendering a form with no copy for it.
 */
export const PAYOUT_DESTINATIONS = {
	bank: {
		label: "Bank account (IBFT)",
		identifierLabel: "IBAN",
		identifierHint: "Copy the 24-character IBAN from your bank app, like PK36SCBL0000001123456702.",
		identifierPlaceholder: "PK36SCBL0000001123456702",
		needsBankName: true,
	},
	jazzcash: {
		label: "JazzCash",
		identifierLabel: "JazzCash mobile number",
		identifierHint: "The mobile number the wallet is registered to.",
		identifierPlaceholder: "0300 1234567",
		needsBankName: false,
	},
	easypaisa: {
		label: "Easypaisa",
		identifierLabel: "Easypaisa mobile number",
		identifierHint: "The mobile number the wallet is registered to.",
		identifierPlaceholder: "0345 1234567",
		needsBankName: false,
	},
} as const satisfies Record<PayoutDestinationKind, PayoutDestinationProfile>;

export const PAYOUT_DESTINATION_ORDER = [
	"bank",
	"jazzcash",
	"easypaisa",
] as const satisfies readonly PayoutDestinationKind[];

export function isPayoutDestinationKind(value: string): value is PayoutDestinationKind {
	return value in PAYOUT_DESTINATIONS;
}

/** Why a payout request would be refused right now, in the seller's words. */
export const PAYOUT_BLOCKERS = {
	payout_destination_missing: "Tell us where to send your money.",
} as const;

export function payoutBlockerMessage(blocker: string): string {
	return blocker in PAYOUT_BLOCKERS
		? PAYOUT_BLOCKERS[blocker as keyof typeof PAYOUT_BLOCKERS]
		: "Something still needs finishing before a payout.";
}
