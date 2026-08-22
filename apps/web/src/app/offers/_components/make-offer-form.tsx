"use client";

import { useActionState } from "react";
import { IDLE_OFFER_ACTION_STATE } from "@/lib/negotiation/action-state";
import { formatPKR } from "@/lib/marketplace/planners";
import { Callout } from "@/ui/callout";
import { Field, TextInput } from "@/ui/field";
import { SubmitButton } from "@/ui/submit-button";
import { makeOffer } from "../actions";

export function MakeOfferForm({
	listingId,
	listPricePKR,
}: {
	readonly listingId: string;
	readonly listPricePKR: number;
}) {
	const [state, action] = useActionState(makeOffer, IDLE_OFFER_ACTION_STATE);
	return (
		<form action={action} className="border-line bg-surface rounded-card mt-3 border p-4">
			<input type="hidden" name="listing_id" value={listingId} />
			<input type="hidden" name="list_price_pkr" value={listPricePKR} />
			<Field
				id="offer-amount"
				label="Your offer"
				hint={`Asking price ${formatPKR(listPricePKR)} · expires in 48 hours`}
				problem={state.problems?.amount_pkr?.message}
			>
				<TextInput
					id="offer-amount"
					name="amount_pkr"
					inputMode="numeric"
					placeholder="e.g. 10,500"
					required
					invalid={Boolean(state.problems?.amount_pkr)}
				/>
			</Field>
			{state.message ? (
				<Callout tone="critical" className="mt-3">
					{state.message}
				</Callout>
			) : null}
			<SubmitButton block className="mt-3" pendingLabel="Sending offer">
				Make offer
			</SubmitButton>
			<p className="text-ink-subtle mt-2 text-xs">Payment and contact details stay off the conversation.</p>
		</form>
	);
}
