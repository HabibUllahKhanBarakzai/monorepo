"use client";

import { useActionState, useState } from "react";
import { Callout } from "@/ui/callout";
import { Field, TextInput } from "@/ui/field";
import { SubmitButton } from "@/ui/submit-button";
import { IDLE_ACTION_STATE, problemFor } from "@/lib/signup/action-state";
import { formatPhoneAsTyped, looksSubmittable, type SignupIntent } from "@/lib/signup/planners";
import { requestCode } from "../actions";

export function PhoneForm({ intent }: { readonly intent: SignupIntent }) {
	const [state, submit] = useActionState(requestCode, IDLE_ACTION_STATE);
	const [phone, setPhone] = useState("");

	const problem = problemFor(state, "phone");
	const complete = looksSubmittable(phone);

	return (
		<form action={submit} className="space-y-5" noValidate>
			<input type="hidden" name="intent" value={intent} />

			<Field
				id="phone"
				label="Mobile number"
				hint="Any format works — 0300, +92 or 0092."
				problem={problem}
				aside={
					complete ? (
						<span className="text-positive inline-flex items-center gap-1 text-[0.75rem]">
							<svg viewBox="0 0 12 12" fill="none" aria-hidden="true" className="size-3">
								<path
									d="M2.5 6.2 4.8 8.5 9.5 3.8"
									stroke="currentColor"
									strokeWidth="1.8"
									strokeLinecap="round"
									strokeLinejoin="round"
								/>
							</svg>
							Looks right
						</span>
					) : null
				}
			>
				<TextInput
					id="phone"
					name="phone"
					value={phone}
					onChange={(event) => setPhone(formatPhoneAsTyped(event.target.value))}
					invalid={Boolean(problem)}
					type="tel"
					inputMode="tel"
					autoComplete="tel"
					autoFocus
					placeholder="0300 1234567"
					className="font-mono tracking-[0.02em] tabular-nums"
				/>
			</Field>

			{state.message ? <Callout tone="critical">{state.message}</Callout> : null}

			{/*
			  Never disabled on the client's own judgement. `looksSubmittable` is a
			  hint for the tick above; if it is wrong about a valid number, a
			  disabled button is a dead end with no explanation, while a server
			  round trip is one second and a sentence.
			*/}
			<SubmitButton block size="lg" pendingLabel="Sending code">
				Send code
			</SubmitButton>

			<p className="text-ink-subtle text-center text-[0.8125rem]">
				Already have an account? The same number signs you in.
			</p>
		</form>
	);
}
