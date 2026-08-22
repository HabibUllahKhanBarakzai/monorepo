import type { ManualPaymentDecision } from "@/api/types";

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
