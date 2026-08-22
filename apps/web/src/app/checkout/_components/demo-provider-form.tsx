"use client";

import { useActionState } from "react";
import { authorizeDemoPayment } from "../actions";
import { IDLE_CHECKOUT_ACTION_STATE } from "@/lib/checkout/action-state";
import { Callout } from "@/ui/callout";
import { SubmitButton } from "@/ui/submit-button";

export function DemoProviderForm({
	attemptId,
	token,
}: {
	readonly attemptId: string;
	readonly token: string;
}) {
	const [state, action] = useActionState(authorizeDemoPayment, IDLE_CHECKOUT_ACTION_STATE);
	return (
		<form action={action} className="mt-6">
			<input type="hidden" name="attempt_id" value={attemptId} />
			<input type="hidden" name="token" value={token} />
			{state.message ? (
				<Callout tone="critical" className="mb-3">
					{state.message}
				</Callout>
			) : null}
			<SubmitButton size="lg" block pendingLabel="Confirming with provider">
				Authorize demo payment
			</SubmitButton>
		</form>
	);
}
