"use client";

import { useFormStatus } from "react-dom";
import { Button, type ButtonProps } from "./button";
import { Spinner } from "./spinner";

/**
 * A submit button that knows whether its own form is in flight.
 *
 * `useFormStatus` reads the nearest enclosing form, so no page has to thread a
 * `pending` flag down. It must be a separate client leaf: putting the hook in
 * the page would turn the whole form into a client component for one boolean.
 *
 * The label stays put while pending and the spinner takes the leading slot, so
 * the button does not resize under the thumb that just pressed it.
 */
export function SubmitButton({
	children,
	pendingLabel,
	disabled,
	...props
}: ButtonProps & { readonly pendingLabel?: string }) {
	const { pending } = useFormStatus();

	return (
		<Button type="submit" disabled={pending || disabled} aria-disabled={pending} {...props}>
			{pending ? <Spinner label={pendingLabel ?? "Working"} /> : null}
			{children}
		</Button>
	);
}
