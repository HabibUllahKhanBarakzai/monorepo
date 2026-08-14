"use client";

import { useActionState, useEffect, useState } from "react";
import { Callout } from "@/ui/callout";
import { OtpInput } from "@/ui/otp-input";
import { SubmitButton } from "@/ui/submit-button";
import { IDLE_ACTION_STATE } from "@/lib/signup/action-state";
import { planResend, type SignupIntent } from "@/lib/signup/planners";
import { resendCode, verifyCode } from "../actions";

export function CodeForm({
	intent,
	maskedPhone,
	resendAvailableAt,
}: {
	readonly intent: SignupIntent;
	readonly maskedPhone: string;
	readonly resendAvailableAt: string;
}) {
	const [state, submit] = useActionState(verifyCode, IDLE_ACTION_STATE);
	const failed = state.status === "error";

	return (
		<div className="space-y-5">
			<form action={submit} className="space-y-5" noValidate>
				<input type="hidden" name="intent" value={intent} />

				<div className="space-y-2">
					<OtpInput invalid={failed} errorNonce={state.attempt} />
					<p className="text-ink-subtle text-[0.8125rem]">
						Sent to <span className="text-ink-muted font-mono">{maskedPhone}</span>
					</p>
				</div>

				{state.message ? <Callout tone="critical">{state.message}</Callout> : null}
				{state.problems?.code ? <Callout tone="critical">{state.problems.code.message}</Callout> : null}

				{/*
				  The six boxes submit themselves on the last digit, so this button is
				  the fallback for autofill that lands oddly, and the affordance that
				  tells everyone else the form is finishable.
				*/}
				<SubmitButton block size="lg" pendingLabel="Checking code">
					Continue
				</SubmitButton>
			</form>

			<ResendRow intent={intent} resendAvailableAt={resendAvailableAt} />
		</div>
	);
}

function ResendRow({
	intent,
	resendAvailableAt,
}: {
	readonly intent: SignupIntent;
	readonly resendAvailableAt: string;
}) {
	const [, resend] = useActionState(resendCode, IDLE_ACTION_STATE);
	const seconds = useCountdown(resendAvailableAt);

	return (
		<form action={resend} className="flex items-center justify-center gap-1.5 text-[0.8125rem]">
			<input type="hidden" name="intent" value={intent} />

			<span className="text-ink-subtle">Did not get it?</span>
			{seconds > 0 ? (
				// A live region, so the wait is announced rather than only shown —
				// but polite, so it does not interrupt code entry.
				<span aria-live="polite" className="text-ink-muted tabular-nums">
					Resend in {seconds}s
				</span>
			) : (
				<button
					type="submit"
					className="rounded-control text-accent hover:text-accent-hover focus-visible:ring-ring px-1 font-medium underline-offset-4 transition-colors hover:underline focus-visible:ring-2 focus-visible:outline-none"
				>
					Send another code
				</button>
			)}
		</form>
	);
}

/**
 * Seconds until the resend is allowed.
 *
 * Starts at zero and fills in after mount so that server and client render the
 * same first frame — reading the clock during render is the classic hydration
 * mismatch, and this one would flash a wrong number on every page load.
 */
function useCountdown(resendAvailableAt: string): number {
	const [seconds, setSeconds] = useState(0);

	useEffect(() => {
		function tick() {
			const state = planResend(resendAvailableAt, Date.now());
			setSeconds(state.action === "wait" ? state.seconds : 0);
		}

		tick();
		const timer = setInterval(tick, 1000);
		return () => clearInterval(timer);
	}, [resendAvailableAt]);

	return seconds;
}
