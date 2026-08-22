import type { PayoutDestinationKind } from "@/api/types";

/**
 * How an operator refers to each destination while making the transfer.
 *
 * `satisfies Record<PayoutDestinationKind, …>` means a fourth destination added
 * to the API contract breaks the build here rather than rendering a blank label
 * next to an account number somebody is about to send money to.
 */
export const PAYOUT_DESTINATIONS = {
	bank: { label: "Bank / IBFT", identifierLabel: "IBAN" },
	jazzcash: { label: "JazzCash", identifierLabel: "Wallet number" },
	easypaisa: { label: "Easypaisa", identifierLabel: "Wallet number" },
} as const satisfies Record<
	PayoutDestinationKind,
	{ readonly label: string; readonly identifierLabel: string }
>;
