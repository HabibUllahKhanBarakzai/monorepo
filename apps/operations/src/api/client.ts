import {
	httpFailure,
	networkFailure,
	success,
	validationFailure,
	type FieldProblem,
	type Result,
} from "./result";

const API_BASE_URL = (import.meta.env.VITE_API_BASE_URL as string | undefined)?.replace(/\/$/, "") ?? "";
const REQUEST_TIMEOUT_MS = 10_000;

interface RequestOptions {
	readonly method: "GET" | "POST" | "PATCH" | "DELETE";
	readonly path: string;
	readonly body?: unknown;
	readonly retryable?: boolean;
}

interface ProblemBody {
	readonly title?: string;
	readonly detail?: string;
	readonly problems?: readonly FieldProblem[];
}

/** Execute one same-origin API request; cookie credentials never enter application state. */
export async function request<T>(options: RequestOptions): Promise<Result<T>> {
	const attempts = options.retryable ? 3 : 1;
	let failure: Result<never> = networkFailure("Request did not run");
	for (let attempt = 0; attempt < attempts; attempt++) {
		const result = await requestOnce<T>(options);
		if (result.ok || !result.error.isRetryable) return result;
		failure = result;
		if (attempt < attempts - 1) await wait(200 * 2 ** attempt);
	}
	return failure;
}

async function requestOnce<T>(options: RequestOptions): Promise<Result<T>> {
	let response: Response;
	try {
		response = await fetch(`${API_BASE_URL}${options.path}`, {
			method: options.method,
			credentials: "include",
			headers:
				options.body === undefined
					? { Accept: "application/json" }
					: { Accept: "application/json", "Content-Type": "application/json" },
			body: options.body === undefined ? undefined : JSON.stringify(options.body),
			signal: AbortSignal.timeout(REQUEST_TIMEOUT_MS),
		});
	} catch (cause) {
		return networkFailure("Could not reach the operations API", cause);
	}
	if (response.status === 204) return success(undefined as T);
	const payload = await readJson(response);
	if (response.ok) return success(payload as T);
	const problem = asProblem(payload);
	if (response.status === 422 && problem.problems.length > 0) {
		return validationFailure(problem.message, problem.problems);
	}
	return httpFailure(response.status, problem.message);
}

async function readJson(response: Response): Promise<unknown> {
	try {
		return await response.json();
	} catch {
		return null;
	}
}

function asProblem(payload: unknown): {
	readonly message: string;
	readonly problems: readonly FieldProblem[];
} {
	if (!payload || typeof payload !== "object")
		return { message: "The API rejected the request.", problems: [] };
	const body = payload as ProblemBody;
	return {
		message: body.detail ?? body.title ?? "The API rejected the request.",
		problems: Array.isArray(body.problems) ? body.problems : [],
	};
}

function wait(milliseconds: number): Promise<void> {
	return new Promise((resolve) => setTimeout(resolve, milliseconds));
}
