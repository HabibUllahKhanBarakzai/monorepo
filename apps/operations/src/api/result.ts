export type ApiErrorType = "network" | "http" | "validation";

export interface ApiError {
	readonly type: ApiErrorType;
	readonly message: string;
	readonly statusCode?: number;
	readonly isRetryable: boolean;
	readonly fieldProblems?: readonly FieldProblem[];
	readonly cause?: unknown;
}

export interface FieldProblem {
	readonly field: string;
	readonly code: string;
	readonly message: string;
}

export type Result<T> =
	| { readonly ok: true; readonly data: T }
	| { readonly ok: false; readonly error: ApiError };

export function success<T>(data: T): Result<T> {
	return { ok: true, data };
}

export function networkFailure(message: string, cause?: unknown): Result<never> {
	return { ok: false, error: { type: "network", message, isRetryable: true, cause } };
}

export function httpFailure(statusCode: number, message: string): Result<never> {
	return {
		ok: false,
		error: { type: "http", message, statusCode, isRetryable: statusCode === 429 || statusCode >= 500 },
	};
}

export function validationFailure(message: string, fieldProblems: readonly FieldProblem[]): Result<never> {
	return { ok: false, error: { type: "validation", message, fieldProblems, isRetryable: false } };
}

/** Translate classified API errors into safe copy for internal operators. */
export function userMessage(error: ApiError): string {
	switch (error.type) {
		case "network":
			return "The operations API could not be reached. Check the connection and try again.";
		case "http":
			if (error.statusCode === 401) return "Your session ended. Sign in again.";
			if (error.statusCode === 403) return "This account does not have operations access.";
			if (error.statusCode === 404) return "This record no longer exists or moved out of the queue.";
			if (error.statusCode === 409) return "This record changed. Refresh before taking another action.";
			return "The operations API is temporarily unavailable. Try again shortly.";
		case "validation":
			return error.message;
	}
}
