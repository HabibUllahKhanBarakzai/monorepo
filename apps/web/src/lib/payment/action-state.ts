import type { ApiError } from "@/lib/preloved/result";
import { problemsByField } from "@/lib/preloved/result";

/**
 * State for the two payout forms.
 *
 * This lives outside `actions.ts` because a `"use server"` module may only
 * export async functions — exporting the idle constant from there compiles and
 * then throws on the first submit, which is how the payout form came to be
 * broken in the browser while every unit test passed.
 */
export interface PayoutActionState {
	readonly status: "idle" | "error" | "success";
	readonly message: string;
	/** Keyed by the API's own field names, so a rejection renders under the input that caused it. */
	readonly problems?: Readonly<Record<string, string>>;
}

export const IDLE_PAYOUT_STATE: PayoutActionState = { status: "idle", message: "" };

/** Flattens field problems to the message a form actually renders. */
export function messagesByField(error: ApiError): Readonly<Record<string, string>> {
	return Object.fromEntries(
		Object.entries(problemsByField(error)).map(([field, problem]) => [field, problem.message]),
	);
}
