"use client";

import { useActionState } from "react";
import { IDLE_PAYOUT_STATE } from "@/lib/payment/action-state";
import { submitPayoutRequest } from "./actions";

export function PayoutForm({ availablePaisa }: { readonly availablePaisa: number }) {
	const [state, action, pending] = useActionState(submitPayoutRequest, IDLE_PAYOUT_STATE);
	if (availablePaisa <= 0)
		return <p className="text-ink-muted text-sm">No earnings are ready to withdraw yet.</p>;
	return (
		<form action={action} className="mt-4 flex flex-col gap-3 sm:flex-row sm:items-end">
			<label className="text-ink text-sm font-medium">
				Amount (PKR)
				<input
					name="amount_pkr"
					inputMode="numeric"
					min="1"
					max={Math.floor(availablePaisa / 100)}
					required
					className="border-line bg-page mt-1 block w-full rounded-lg border px-3 py-2"
				/>
			</label>
			<button
				disabled={pending}
				className="bg-accent text-on-accent rounded-lg px-5 py-2.5 text-sm font-semibold disabled:opacity-60"
			>
				{pending ? "Requesting…" : "Request payout"}
			</button>
			{state.message ? (
				<p
					role="status"
					className={`text-sm ${state.status === "error" ? "text-critical" : "text-positive"}`}
				>
					{state.message}
				</p>
			) : null}
		</form>
	);
}
