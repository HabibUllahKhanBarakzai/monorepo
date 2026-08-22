"use client";

import { useActionState, useState } from "react";
import { PAYOUT_DESTINATION_ORDER, PAYOUT_DESTINATIONS } from "@/lib/payment/registry";
import type { MaskedPayoutDestination, PayoutDestinationKind } from "@/lib/preloved/types";
import { IDLE_PAYOUT_STATE } from "@/lib/payment/action-state";
import { submitPayoutDestination } from "./actions";

export function DestinationForm({ current }: { readonly current: MaskedPayoutDestination | null }) {
	const [state, action, pending] = useActionState(submitPayoutDestination, IDLE_PAYOUT_STATE);
	// The identifier a seller types depends on where the money is going, so the
	// kind has to be live state rather than a submitted value.
	const [kind, setKind] = useState<PayoutDestinationKind>(current?.kind ?? "bank");
	const profile = PAYOUT_DESTINATIONS[kind];

	return (
		<form action={action} className="mt-4 grid gap-4" data-testid="payout-destination-form">
			<label className="text-ink text-sm font-medium">
				Send my money to
				<select
					name="kind"
					value={kind}
					onChange={(event) => setKind(event.target.value as PayoutDestinationKind)}
					className="border-line bg-page mt-1 block w-full rounded-lg border px-3 py-2"
				>
					{PAYOUT_DESTINATION_ORDER.map((option) => (
						<option key={option} value={option}>
							{PAYOUT_DESTINATIONS[option].label}
						</option>
					))}
				</select>
			</label>

			<Field
				id="account_holder_name"
				label="Account holder name"
				hint="Exactly as it appears on the account."
				problem={state.problems?.account_holder_name}
			>
				<input
					id="account_holder_name"
					name="account_holder_name"
					defaultValue={current?.account_holder_name ?? ""}
					autoComplete="name"
					className="border-line bg-page mt-1 block w-full rounded-lg border px-3 py-2"
				/>
			</Field>

			{profile.needsBankName ? (
				<Field
					id="bank_name"
					label="Bank"
					hint="The bank that holds the account."
					problem={state.problems?.bank_name}
				>
					<input
						id="bank_name"
						name="bank_name"
						defaultValue={current?.bank_name ?? ""}
						className="border-line bg-page mt-1 block w-full rounded-lg border px-3 py-2"
					/>
				</Field>
			) : null}

			<Field
				id="account_identifier"
				label={profile.identifierLabel}
				hint={profile.identifierHint}
				problem={state.problems?.account_identifier}
			>
				<input
					id="account_identifier"
					name="account_identifier"
					placeholder={profile.identifierPlaceholder}
					inputMode={profile.needsBankName ? "text" : "numeric"}
					className="border-line bg-page mt-1 block w-full rounded-lg border px-3 py-2 font-mono"
				/>
			</Field>

			<div className="flex flex-wrap items-center gap-3">
				<button
					disabled={pending}
					className="bg-accent text-on-accent rounded-lg px-5 py-2.5 text-sm font-semibold disabled:opacity-60"
				>
					{pending ? "Saving…" : current ? "Replace payout details" : "Save payout details"}
				</button>
				{state.message ? (
					<p
						role="status"
						data-testid="destination-message"
						className={`text-sm ${state.status === "error" ? "text-critical" : "text-positive"}`}
					>
						{state.message}
					</p>
				) : null}
			</div>
		</form>
	);
}

function Field({
	id,
	label,
	hint,
	problem,
	children,
}: {
	readonly id: string;
	readonly label: string;
	readonly hint: string;
	readonly problem?: string;
	readonly children: React.ReactNode;
}) {
	return (
		<div>
			<label htmlFor={id} className="text-ink text-sm font-medium">
				{label}
			</label>
			{children}
			{problem ? (
				<p role="alert" className="text-critical mt-1 text-[0.8125rem]">
					{problem}
				</p>
			) : (
				<p className="text-ink-subtle mt-1 text-[0.8125rem]">{hint}</p>
			)}
		</div>
	);
}
