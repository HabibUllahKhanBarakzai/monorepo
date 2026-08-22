"use server";

import { revalidatePath } from "next/cache";
import { planPayoutAmount } from "@/lib/payment/planners";
import { requestSellerPayout } from "@/lib/preloved/client.server";
import { getUserMessage } from "@/lib/preloved/result";
import { readSessionToken } from "@/lib/preloved/session.server";

export interface PayoutActionState {
	readonly status: "idle" | "error" | "success";
	readonly message: string;
}

export const IDLE_PAYOUT_STATE: PayoutActionState = { status: "idle", message: "" };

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
