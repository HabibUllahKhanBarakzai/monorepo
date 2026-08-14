"use client";

import { useActionState, useEffect, useState, useTransition } from "react";
import type { Availability } from "@/lib/preloved/types";
import { Callout } from "@/ui/callout";
import { ChoiceCard } from "@/ui/choice-card";
import { Field, TextInput } from "@/ui/field";
import { Spinner } from "@/ui/spinner";
import { SubmitButton } from "@/ui/submit-button";
import { IDLE_ACTION_STATE, problemFor } from "@/lib/signup/action-state";
import type { SignupIntent } from "@/lib/signup/planners";
import { claimHandle, lookUpHandle } from "../actions";

/** How long to wait after the last keystroke before asking the server. */
const DEBOUNCE_MS = 350;

export function HandleForm({ intent }: { readonly intent: SignupIntent }) {
	const [state, submit] = useActionState(claimHandle, IDLE_ACTION_STATE);
	const [handle, setHandle] = useState("");
	const availability = useAvailability(handle);

	const serverProblem = problemFor(state, "handle");

	return (
		<form action={submit} className="space-y-6" noValidate>
			<input type="hidden" name="intent" value={intent} />

			<Field
				id="handle"
				label="Handle"
				hint="Letters, numbers, dots and underscores. You cannot change it later."
				problem={serverProblem ?? availability.problem}
				aside={<AvailabilityBadge availability={availability} />}
			>
				<TextInput
					id="handle"
					name="handle"
					value={handle}
					// Lowercased on the way in, because the server stores it that way
					// and a field that silently changes your capitals on submit is
					// worse than one that never accepted them.
					onChange={(event) => setHandle(event.target.value.toLowerCase().replace(/\s/g, ""))}
					invalid={Boolean(serverProblem ?? availability.problem)}
					autoFocus
					autoCapitalize="none"
					autoCorrect="off"
					spellCheck={false}
					autoComplete="off"
					maxLength={30}
					placeholder="sana.k"
					prefix="@"
				/>
			</Field>

			{availability.suggestions.length > 0 ? (
				<div className="space-y-2">
					<p className="text-ink-subtle text-[0.8125rem]">Free right now:</p>
					<div className="flex flex-wrap gap-2">
						{availability.suggestions.map((suggestion) => (
							<button
								key={suggestion}
								type="button"
								onClick={() => setHandle(suggestion)}
								className="rounded-pill border-line bg-surface text-ink-muted hover:border-accent-line hover:bg-accent-quiet hover:text-ink focus-visible:ring-ring border px-3 py-1.5 font-mono text-[0.8125rem] transition-[border-color,color,background-color] duration-[var(--tempo-instant)] focus-visible:ring-2 focus-visible:outline-none"
							>
								@{suggestion}
							</button>
						))}
					</div>
				</div>
			) : null}

			<fieldset className="space-y-2">
				<legend className="text-ink mb-2 text-[0.8125rem] font-medium">Language</legend>
				<div className="grid gap-2 sm:grid-cols-2">
					<ChoiceCard name="locale" value="en" label="English" defaultChecked />
					<ChoiceCard name="locale" value="ur" label="اردو" description="Urdu" />
				</div>
			</fieldset>

			{state.message ? <Callout tone="critical">{state.message}</Callout> : null}

			<Callout tone="neutral">
				Buyers and sellers only ever see your handle. Your real name is never shown to anyone you trade with,
				and your address is only visible to the courier.
			</Callout>

			<SubmitButton block size="lg" pendingLabel="Creating your account">
				Create account
			</SubmitButton>
		</form>
	);
}

function AvailabilityBadge({ availability }: { readonly availability: AvailabilityState }) {
	if (availability.status === "checking") {
		return (
			<span className="text-ink-subtle inline-flex items-center gap-1.5 text-[0.75rem]">
				<Spinner label="Checking availability" />
				Checking
			</span>
		);
	}
	if (availability.status === "free") {
		return (
			<span aria-live="polite" className="text-positive text-[0.75rem] font-medium">
				Available
			</span>
		);
	}
	return null;
}

interface AvailabilityState {
	readonly status: "idle" | "checking" | "free" | "unavailable";
	readonly problem?: string;
	readonly suggestions: readonly string[];
}

/**
 * Ask the server whether a handle is free, 350ms after typing stops.
 *
 * Advisory: the unique index decides the real winner at claim time, so this can
 * only ever say "probably". A failed lookup deliberately reports nothing rather
 * than an error — the submit still works, and a red field caused by a dropped
 * request would be a lie.
 */
function useAvailability(handle: string): AvailabilityState {
	const [result, setResult] = useState<Availability | null>(null);
	const [isChecking, startChecking] = useTransition();

	useEffect(() => {
		// No reset on a too-short handle: the staleness guard below already
		// ignores an answer that belongs to a different value, and clearing state
		// from inside an effect only buys a second render.
		if (handle.length < 3) return;

		const timer = setTimeout(() => {
			startChecking(async () => {
				const answer = await lookUpHandle(handle);
				setResult(answer);
			});
		}, DEBOUNCE_MS);

		return () => clearTimeout(timer);
	}, [handle]);

	if (handle.length < 3) {
		return { status: "idle", suggestions: [] };
	}
	if (isChecking || result === null || result.value !== handle) {
		// `result.value !== handle` means the answer belongs to an earlier
		// keystroke. Showing it would flash a stale "taken" against a handle the
		// user has already changed.
		return { status: "checking", suggestions: [] };
	}
	if (result.available) {
		return { status: "free", suggestions: [] };
	}
	return {
		status: "unavailable",
		problem: describeUnavailable(result.reason),
		suggestions: result.suggestions,
	};
}

/**
 * Copy for each rejection reason.
 *
 * A `switch` rather than a lookup so that a new reason on the API side surfaces
 * as an unhandled case in review rather than as a blank message.
 */
function describeUnavailable(reason: Availability["reason"]): string {
	switch (reason) {
		case "taken":
			return "That handle is taken.";
		case "reserved":
			return "That handle is reserved.";
		case "too_short":
			return "At least three characters.";
		case "too_long":
			return "Thirty characters at most.";
		case "invalid_characters":
			return "Letters, numbers, dots and underscores only.";
		case "bad_edges":
			return "Start and end with a letter or number.";
		case "repeated_separators":
			return "No two dots or underscores in a row.";
		case null:
		case undefined:
			return "That handle cannot be used.";
	}
}
