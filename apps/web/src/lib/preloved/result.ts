/**
 * Failures from the API are values, not exceptions.
 *
 * A thrown error lets a call site forget to handle failure and still typecheck.
 * On this surface that means a signup form that silently does nothing on a
 * dropped connection — which, on the connections this app targets, is the
 * common case rather than the edge case.
 */

/**
 * Error layers, in the order they occur:
 * 1. `network`         — the API was never reached (timeout, DNS, refused)
 * 2. `http`            — reached, but answered with a status we have no shape for
 * 3. `unauthenticated` — no valid session
 * 4. `conflict`        — the request was well-formed but the account is in the wrong state
 * 5. `rate_limited`    — too many attempts; the remedy is to wait
 * 6. `invalid`         — field-level problems the API authored for a human to read
 */
export type ApiErrorType = "network" | "http" | "unauthenticated" | "conflict" | "rate_limited" | "invalid";

/** One thing wrong with one field, as the API reported it. */
export interface FieldProblem {
	readonly field: string;
	readonly code: string;
	readonly message: string;
}

export interface ApiError {
	readonly type: ApiErrorType;
	/** For logs. Never rendered, except for `invalid` and `conflict`. */
	readonly message: string;
	/** Present for `http`, `conflict`, `rate_limited`, `invalid`. */
	readonly statusCode?: number;
	/** Decided once, here, so no call site has to work it out. */
	readonly isRetryable: boolean;
	/** Only for `invalid`. Every problem the API found, not just the first. */
	readonly problems?: readonly FieldProblem[];
	/** Only for `rate_limited`. */
	readonly retryAfterSeconds?: number;
	readonly cause?: unknown;
}

export interface Success<T> {
	readonly ok: true;
	readonly data: T;
}
export interface Failure {
	readonly ok: false;
	readonly error: ApiError;
}
export type Result<T> = Success<T> | Failure;

export function success<T>(data: T): Success<T> {
	return { ok: true, data };
}

export function networkError(message: string, cause?: unknown): Failure {
	return { ok: false, error: { type: "network", message, isRetryable: true, cause } };
}

export function httpError(statusCode: number, message: string, cause?: unknown): Failure {
	return {
		ok: false,
		error: {
			type: "http",
			message,
			statusCode,
			// 5xx is worth another attempt; a 4xx we have no shape for will fail
			// again identically, and retrying it just delays the error.
			isRetryable: statusCode >= 500,
			cause,
		},
	};
}

export function unauthenticatedError(): Failure {
	return {
		ok: false,
		error: { type: "unauthenticated", message: "No valid session", statusCode: 401, isRetryable: false },
	};
}

export function conflictError(statusCode: number, message: string): Failure {
	return { ok: false, error: { type: "conflict", message, statusCode, isRetryable: false } };
}

export function rateLimitedError(retryAfterSeconds: number, message: string): Failure {
	return {
		ok: false,
		error: {
			type: "rate_limited",
			message,
			statusCode: 429,
			// Retryable, but only after the wait — never by an automatic retry
			// loop, which would spend the allowance the user is waiting on.
			isRetryable: false,
			retryAfterSeconds,
		},
	};
}

export function invalidError(problems: readonly FieldProblem[], message: string): Failure {
	return { ok: false, error: { type: "invalid", message, statusCode: 422, isRetryable: false, problems } };
}

/**
 * The one place an error becomes a sentence a person reads.
 *
 * Exhaustive on purpose: a seventh error type will not compile until it has
 * copy, which is the only reliable way to stop `[object Object]` reaching a
 * signup screen.
 */
export function getUserMessage(error: ApiError): string {
	switch (error.type) {
		case "network":
			return "We could not reach Preloved. Check your connection and try again.";
		case "http":
			return "Something went wrong at our end. Try again in a moment.";
		case "unauthenticated":
			return "Your session has ended. Start again to continue.";
		case "conflict":
			// Authored by the API for this specific state — "You already sell on
			// Preloved" is more useful than anything generic.
			return error.message;
		case "rate_limited": {
			const seconds = error.retryAfterSeconds ?? 60;
			return seconds > 90
				? `Too many attempts. Try again in ${Math.ceil(seconds / 60)} minutes.`
				: `Too many attempts. Try again in ${seconds} seconds.`;
		}
		case "invalid":
			// Field problems render against their own fields; this is the fallback
			// for a 422 with nothing attributable.
			return error.problems?.[0]?.message ?? "Check the details and try again.";
	}
}

/**
 * Index field problems by field name, for rendering each against its own input.
 *
 * @example
 * const problems = problemsByField(error);
 * problems["terms.replica_policy"]?.message;
 */
export function problemsByField(error: ApiError): Readonly<Record<string, FieldProblem>> {
	const byField: Record<string, FieldProblem> = {};
	for (const problem of error.problems ?? []) {
		// First wins: the API orders problems the way the form is laid out, so the
		// earliest one is the one closest to where the user is looking.
		byField[problem.field] ??= problem;
	}
	return byField;
}
