"use server";

import { revalidatePath } from "next/cache";
import { messagesByField, type PayoutActionState } from "@/lib/payment/action-state";
import { planPayoutAmount, planPayoutDestination } from "@/lib/payment/planners";
import { requestSellerPayout, setPayoutDestination } from "@/lib/preloved/client.server";
import { getUserMessage } from "@/lib/preloved/result";
import { readSessionToken } from "@/lib/preloved/session.server";

export async function submitPayoutRequest(
	_state: PayoutActionState,
	formData: FormData,
): Promise<PayoutActionState> {
	const session = await readSessionToken();
	if (!session) return { status: "error", message: "Sign in again to request a payout." };
	const plan = planPayoutAmount(String(formData.get("amount_pkr") ?? ""));
	if (!plan.ok) return { status: "error", message: getUserMessage(plan.error) };
	const result = await requestSellerPayout(session, plan.data);
	if (!result.ok) return { status: "error", message: getUserMessage(result.error) };
	revalidatePath("/listings/payouts");
	return { status: "success", message: "Payout requested. Operations will record the transfer here." };
}

export async function submitPayoutDestination(
	_state: PayoutActionState,
	formData: FormData,
): Promise<PayoutActionState> {
	const session = await readSessionToken();
	if (!session) return { status: "error", message: "Sign in again to save your payout details." };
	const plan = planPayoutDestination(formData);
	if (!plan.ok) {
		return { status: "error", message: getUserMessage(plan.error), problems: messagesByField(plan.error) };
	}
	const result = await setPayoutDestination(session, plan.data);
	if (!result.ok) {
		return {
			status: "error",
			message: getUserMessage(result.error),
			problems: messagesByField(result.error),
		};
	}
	revalidatePath("/listings/payouts");
	return {
		status: "success",
		message: `Saved. Payouts will be sent to ${result.data.masked_identifier}.`,
	};
}
