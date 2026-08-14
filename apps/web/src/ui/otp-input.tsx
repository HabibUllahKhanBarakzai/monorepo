"use client";

import { useEffect, useId, useRef, useState } from "react";
import { cn } from "@/lib/cn";

const LENGTH = 6;

/**
 * Six-digit code entry.
 *
 * Six separate boxes rather than one field, because on a phone keypad the boxes
 * are what tell you how many digits are left. The complications that buys are
 * all handled here so no page has to:
 *
 * - **SMS autofill.** `autocomplete="one-time-code"` on the first box. Both iOS
 *   and Android deliver the whole code into that one input, so any input longer
 *   than a character is spread across the boxes rather than truncated.
 * - **Paste.** Same distribution path, so pasting from a notification works.
 * - **Backspace on an empty box** moves back and clears, which is what a person
 *   expects and what a naive implementation gets wrong.
 * - **Auto-submit** on the sixth digit, guarded so a rejected code does not
 *   resubmit itself in a loop.
 *
 * The joined value is carried by a hidden input, so the form posts one `code`
 * field and works without JavaScript having rearranged anything.
 */
export function OtpInput({
	name = "code",
	invalid,
	errorNonce = 0,
	disabled,
	autoSubmit = true,
}: {
	readonly name?: string;
	readonly invalid?: boolean;
	/**
	 * Changes on every rejection. `invalid` alone stays `true` across a second
	 * wrong code, so an effect keyed on it would not fire again and the boxes
	 * would keep the refused digits.
	 */
	readonly errorNonce?: number;
	readonly disabled?: boolean;
	readonly autoSubmit?: boolean;
}) {
	const [digits, setDigits] = useState<readonly string[]>(() => Array<string>(LENGTH).fill(""));
	const [clearedNonce, setClearedNonce] = useState(errorNonce);
	const inputsRef = useRef<Array<HTMLInputElement | null>>([]);
	const lastSubmitted = useRef<string | null>(null);
	const groupId = useId();

	// A rejected code is cleared so the user can retype rather than backspace six
	// times. Adjusted during render — React's documented way to reset state when
	// a prop changes — because doing it in an effect renders the refused digits
	// once before wiping them, which reads as a flicker.
	if (invalid && errorNonce !== clearedNonce) {
		setClearedNonce(errorNonce);
		setDigits(Array<string>(LENGTH).fill(""));
	}

	const code = digits.join("");

	// Refs are off limits during render, and focus is a DOM effect anyway. Both
	// halves of the recovery that touch a ref happen here: the caret returns to
	// the first box, and the submit guard forgets the refused code so retyping
	// the same digits — which is right when the failure was "expired", not
	// "wrong" — submits again instead of sitting there.
	useEffect(() => {
		if (!invalid) return;
		lastSubmitted.current = null;
		inputsRef.current[0]?.focus();
	}, [invalid, errorNonce]);

	useEffect(() => {
		if (!autoSubmit || code.length !== LENGTH || disabled) return;
		// Guarded against the value that was just refused, so a wrong code does
		// not resubmit the instant React restores it.
		if (lastSubmitted.current === code) return;

		lastSubmitted.current = code;
		inputsRef.current[0]?.form?.requestSubmit();
	}, [code, autoSubmit, disabled]);

	function write(startIndex: number, value: string) {
		const incoming = value.replace(/\D/g, "");
		if (incoming === "") return;

		setDigits((current) => {
			const next = [...current];
			for (let offset = 0; offset < incoming.length && startIndex + offset < LENGTH; offset++) {
				next[startIndex + offset] = incoming[offset] ?? "";
			}
			return next;
		});

		const landing = Math.min(startIndex + incoming.length, LENGTH - 1);
		inputsRef.current[landing]?.focus();
		inputsRef.current[landing]?.select();
	}

	function handleKeyDown(index: number, event: React.KeyboardEvent<HTMLInputElement>) {
		switch (event.key) {
			case "Backspace": {
				event.preventDefault();
				setDigits((current) => {
					const next = [...current];
					// Empty box: clear the one before it and go there. Occupied box:
					// clear in place and stay.
					const target = next[index] === "" ? Math.max(index - 1, 0) : index;
					next[target] = "";
					inputsRef.current[target]?.focus();
					return next;
				});
				return;
			}
			case "ArrowLeft":
				event.preventDefault();
				inputsRef.current[Math.max(index - 1, 0)]?.focus();
				return;
			case "ArrowRight":
				event.preventDefault();
				inputsRef.current[Math.min(index + 1, LENGTH - 1)]?.focus();
				return;
			default:
				return;
		}
	}

	return (
		<>
			<input type="hidden" name={name} value={code} />

			{/* `aria-invalid` sits on each box rather than on the group: the group
			    role does not support it, and the boxes are what get corrected. */}
			<div
				role="group"
				aria-labelledby={`${groupId}-label`}
				className={cn(
					"flex gap-2 sm:gap-2.5",
					invalid && "animate-[shake_var(--tempo-settled)_var(--ease-out)] motion-reduce:animate-none",
				)}
			>
				<span id={`${groupId}-label`} className="sr-only">
					Six-digit code
				</span>

				{digits.map((digit, index) => (
					<input
						// The boxes are positional and never reordered, so the index is
						// a stable identity here.
						key={index}
						ref={(element) => {
							inputsRef.current[index] = element;
						}}
						value={digit}
						onChange={(event) => write(index, event.target.value)}
						onKeyDown={(event) => handleKeyDown(index, event)}
						onPaste={(event) => {
							event.preventDefault();
							write(0, event.clipboardData.getData("text"));
						}}
						onFocus={(event) => event.target.select()}
						disabled={disabled}
						aria-invalid={invalid || undefined}
						inputMode="numeric"
						autoComplete={index === 0 ? "one-time-code" : "off"}
						// maxLength 1 keeps typing tidy; autofill and paste both arrive
						// through handlers that ignore it.
						maxLength={1}
						aria-label={`Digit ${index + 1}`}
						className={cn(
							"rounded-control bg-sunken h-14 w-full min-w-0 border text-center",
							"text-ink caret-accent font-mono text-xl tabular-nums",
							"transition-[border-color,box-shadow,background-color] duration-[var(--tempo-instant)] ease-[var(--ease-out)]",
							"focus:border-accent focus:bg-surface focus:ring-accent-quiet focus:ring-4 focus:outline-none",
							"disabled:opacity-60",
							invalid ? "border-critical" : digit ? "border-line-strong" : "border-line",
						)}
					/>
				))}
			</div>
		</>
	);
}
