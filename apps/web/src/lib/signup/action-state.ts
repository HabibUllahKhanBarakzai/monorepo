import { getUserMessage, problemsByField, type ApiError, type FieldProblem } from "@/lib/preloved/result";

/**
 * What a Server Action hands back to its form.
 *
 * There is no success member: every success in this flow ends in a redirect, so
 * a "succeeded" state would only ever be rendered for the frame before the
 * navigation — and would be one more branch every page had to handle.
 */
export interface ActionState {
	readonly status: "idle" | "error";
	/** Rendered above the form. Empty when the failure is entirely field-level. */
	readonly message?: string;
	/** Keyed by the API's field name, so each input renders its own problem. */
	readonly problems?: Readonly<Record<string, FieldProblem>>;
	/**
	 * Increments on every failure.
	 *
	 * Two identical rejections produce two different states, which is what lets a
	 * client leaf react to the *second* wrong code. Without it, `status` stays
	 * `"error"`, React sees no change, and the boxes keep the refused digits.
	 */
	readonly attempt: number;
}

export const IDLE_ACTION_STATE: ActionState = { status: "idle", attempt: 0 };

/**
 * Turn an API failure into form state.
 *
 * Field problems are attached to their fields and, when every problem is
 * attributable, no banner is shown — a summary that repeats what is already
 * printed under three inputs is noise.
 */
export function failedWith(error: ApiError, previous: ActionState): ActionState {
	const problems = problemsByField(error);
	const attributable = Object.keys(problems).length > 0;

	return {
		status: "error",
		message: attributable ? undefined : getUserMessage(error),
		problems,
		attempt: previous.attempt + 1,
	};
}

/** A failure this app decided on, with no API round trip. */
export function refusedWith(message: string, previous: ActionState): ActionState {
	return { status: "error", message, attempt: previous.attempt + 1 };
}

/** The problem for one field, if the last submit produced one. */
export function problemFor(state: ActionState, field: string): string | undefined {
	return state.problems?.[field]?.message;
}
