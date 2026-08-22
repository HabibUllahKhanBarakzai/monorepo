import type { MaintenanceSellerPayout, ManualPaymentDecision } from "@/api/types";
import { PAYOUT_DESTINATIONS } from "./registry";

export function planManualPaymentDecision(
	action: string,
	reference: string,
	note: string,
):
	| { readonly ok: true; readonly decision: ManualPaymentDecision }
	| { readonly ok: false; readonly message: string } {
	const normalizedReference = reference.trim();
	const normalizedNote = note.trim().replace(/\s+/g, " ");
	if (action !== "mark_paid" && action !== "mark_failed")
		return { ok: false, message: "Choose a payment result." };
	if (action === "mark_paid" && !normalizedReference)
		return { ok: false, message: "Enter the transfer reference before marking paid." };
	if (action === "mark_failed" && normalizedNote.length < 5)
		return { ok: false, message: "Explain why the payment failed." };
	return { ok: true, decision: { action, manual_reference: normalizedReference, note: normalizedNote } };
}

export interface PayoutTransferInstruction {
	readonly methodLabel: string;
	readonly identifierLabel: string;
	readonly identifier: string;
	readonly accountHolder: string;
	readonly bankName: string | null;
	/**
	 * Legacy rows predate destinations and were backfilled by migration 16. They
	 * are flagged rather than presented as instructions, because an operator
	 * acting on "legacy-<uuid>" as if it were an IBAN is the failure mode this
	 * whole panel exists to prevent.
	 */
	readonly legacy: boolean;
}

/**
 * Reads the immutable destination snapshot off a payout into the instruction an
 * operator actually types into their banking app.
 *
 * The snapshot is deliberately not a live lookup: it was taken when the seller
 * requested the payout, so a destination edited afterwards cannot redirect this
 * transfer.
 */
export function planPayoutTransfer(payout: MaintenanceSellerPayout): PayoutTransferInstruction {
	const profile = PAYOUT_DESTINATIONS[payout.destination_kind];
	return {
		methodLabel: profile.label,
		identifierLabel: profile.identifierLabel,
		identifier: payout.destination_account_identifier,
		accountHolder: payout.destination_account_holder,
		bankName: payout.destination_bank_name ?? null,
		legacy: payout.destination_account_identifier.startsWith("legacy-"),
	};
}
