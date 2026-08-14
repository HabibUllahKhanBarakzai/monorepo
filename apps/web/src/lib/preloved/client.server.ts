import "server-only";

import {
	conflictError,
	httpError,
	invalidError,
	networkError,
	rateLimitedError,
	success,
	unauthenticatedError,
	type FieldProblem,
	type Result,
} from "./result";
import type {
	Authentication,
	Availability,
	City,
	Listing,
	ListingCategory,
	ListingDraft,
	ListingSummary,
	MediaAsset,
	OtpChallenge,
	ProfileCompletion,
	SelfUser,
	SellerRegistration,
} from "./types";

/**
 * The only place this app talks to the Go API.
 *
 * It runs server-side exclusively. The browser never holds an API token and
 * never learns the API's address, so there is no CORS hop in the request path
 * and no credential in a bundle.
 */

const API_URL = process.env.PRELOVED_API_URL ?? "http://localhost:8080";

/** Named on the API side too. The value only ever moves server to server. */
export const SESSION_COOKIE = "preloved_session";

/**
 * 8 seconds. Long enough for a cold Go handler on a slow link, short enough that
 * a hung request fails while the user is still willing to retry rather than
 * reload.
 */
const TIMEOUT_MS = 8_000;

interface RequestOptions {
	readonly method: "GET" | "POST" | "PATCH" | "DELETE";
	readonly path: string;
	readonly body?: unknown;
	/** Sent as the session cookie. Absent means an anonymous call. */
	readonly sessionToken?: string | null;
	/**
	 * Retry on 5xx and network failure. Safe only where a duplicate has no cost:
	 * never on OTP request (a second SMS), never on seller registration.
	 */
	readonly retryable?: boolean;
	/**
	 * The browser's address, forwarded so the API can rate limit the person
	 * rather than this server.
	 *
	 * Without it every visitor shares one bucket keyed on this process's
	 * address: the per-IP limit stops being a limit on abuse and becomes a
	 * platform-wide signup outage on the 21st request of the window. The API
	 * only believes the header from peers listed in its TRUSTED_PROXIES.
	 */
	readonly clientIP?: string | null;
}

interface RawResponse<T> {
	readonly body: T;
	readonly setCookies: readonly string[];
}

/**
 * The private executor. Auth mode, retry policy and error shaping live here so
 * that no operation below re-implements any of them.
 */
async function execute<T>(options: RequestOptions): Promise<Result<RawResponse<T>>> {
	const attempts = options.retryable ? 3 : 1;
	let lastFailure = networkError("Request never ran");

	for (let attempt = 0; attempt < attempts; attempt++) {
		const outcome = await attemptOnce<T>(options);
		if (outcome.ok || !outcome.error.isRetryable) {
			return outcome;
		}
		lastFailure = { ok: false, error: outcome.error };

		if (attempt < attempts - 1) {
			// Exponential, from 200ms. The user is watching a spinner, so the
			// ceiling matters more than the ideal backoff curve.
			await sleep(200 * 2 ** attempt);
		}
	}
	return lastFailure;
}

async function attemptOnce<T>(options: RequestOptions): Promise<Result<RawResponse<T>>> {
	const headers: Record<string, string> = { Accept: "application/json" };
	if (options.body !== undefined) {
		headers["Content-Type"] = "application/json";
	}
	if (options.sessionToken) {
		headers["Cookie"] = `${SESSION_COOKIE}=${options.sessionToken}`;
	}
	if (options.clientIP) {
		headers["X-Forwarded-For"] = options.clientIP;
	}

	let response: Response;
	try {
		response = await fetch(`${API_URL}${options.path}`, {
			method: options.method,
			headers,
			body: options.body === undefined ? undefined : JSON.stringify(options.body),
			signal: AbortSignal.timeout(TIMEOUT_MS),
			// Signup is never cached. Nothing here is idempotent enough to be, and
			// a cached availability answer is worse than none.
			cache: "no-store",
		});
	} catch (cause) {
		const timedOut = cause instanceof Error && cause.name === "TimeoutError";
		return networkError(timedOut ? `Timed out after ${TIMEOUT_MS}ms` : "Could not reach the API", cause);
	}

	// getSetCookie keeps multiple Set-Cookie headers separate; joining and
	// re-splitting on commas corrupts any cookie with a date in it.
	const setCookies = response.headers.getSetCookie();

	if (response.status === 204) {
		return success({ body: undefined as T, setCookies });
	}

	const payload = await readJson(response);
	if (response.ok) {
		return success({ body: payload as T, setCookies });
	}
	return failureFrom(response.status, payload);
}

async function readJson(response: Response): Promise<unknown> {
	try {
		return await response.json();
	} catch {
		return null;
	}
}

/** Maps an RFC 7807 body onto the error taxonomy. */
function failureFrom(status: number, payload: unknown) {
	const problem = asProblem(payload);
	const detail = problem?.detail ?? problem?.title ?? `HTTP ${status}`;

	switch (status) {
		case 401:
			return unauthenticatedError();
		// 403 and 409 are both "the request is fine, the account is in the wrong
		// state", and both carry a message the API authored for this exact case.
		// Falling 403 through to `http` told a woman whose account was closed to
		// "try again in a moment" instead of to contact support.
		case 403:
		case 409:
			return conflictError(status, detail);
		case 429:
			return rateLimitedError(problem?.retry_after_seconds ?? 60, detail);
		case 422:
			return invalidError(problem?.problems ?? [], detail);
		default:
			return httpError(status, detail, payload);
	}
}

interface ProblemBody {
	readonly title?: string;
	readonly detail?: string;
	readonly retry_after_seconds?: number;
	readonly problems?: readonly FieldProblem[];
}

function asProblem(payload: unknown): ProblemBody | null {
	return typeof payload === "object" && payload !== null ? (payload as ProblemBody) : null;
}

function sleep(ms: number): Promise<void> {
	return new Promise((resolve) => setTimeout(resolve, ms));
}

// --- operations ------------------------------------------------------------------
//
// Each export's doc says when to use it. Signatures take a single object once
// there is more than one field, so call sites label themselves.

/**
 * Send a one-time code. Not retried: a retry is a second SMS to a real person,
 * and the API's own rate limit would reject it anyway.
 */
export async function requestOtp(input: {
	phone: string;
	locale?: string;
	/** The browser's address. Omitting it buckets every visitor together. */
	clientIP?: string | null;
}): Promise<Result<OtpChallenge>> {
	const result = await execute<OtpChallenge>({
		method: "POST",
		path: "/v1/auth/otp/request",
		body: { phone: input.phone, locale: input.locale },
		clientIP: input.clientIP,
	});
	return result.ok ? success(result.data.body) : result;
}

/**
 * Exchange a code for a session. Returns the raw `Set-Cookie` headers alongside
 * the account so the caller can re-issue the session on this app's own origin.
 */
export async function verifyOtp(input: {
	challengeId: string;
	code: string;
}): Promise<Result<{ authentication: Authentication; setCookies: readonly string[] }>> {
	const result = await execute<Authentication>({
		method: "POST",
		path: "/v1/auth/otp/verify",
		body: { challenge_id: input.challengeId, code: input.code },
	});
	return result.ok
		? success({ authentication: result.data.body, setCookies: result.data.setCookies })
		: result;
}

/** Revoke the session held by this token. */
export async function signOut(sessionToken: string): Promise<Result<void>> {
	const result = await execute<void>({ method: "DELETE", path: "/v1/auth/session", sessionToken });
	return result.ok ? success(undefined) : result;
}

/** The signed-in account, including the seller capability and every verification axis. */
export async function fetchSelf(sessionToken: string): Promise<Result<SelfUser>> {
	const result = await execute<SelfUser>({
		method: "GET",
		path: "/v1/me",
		sessionToken,
		retryable: true,
	});
	return result.ok ? success(result.data.body) : result;
}

/** Stage 1.3: claim a handle and pick a language. */
export async function completeProfile(
	sessionToken: string,
	input: ProfileCompletion,
): Promise<Result<SelfUser>> {
	const result = await execute<SelfUser>({
		method: "PATCH",
		path: "/v1/me",
		body: input,
		sessionToken,
	});
	return result.ok ? success(result.data.body) : result;
}

/** Advisory: the unique index decides the real winner at claim time. */
export async function checkHandle(handle: string): Promise<Result<Availability>> {
	const result = await execute<Availability>({
		method: "GET",
		path: `/v1/handles/${encodeURIComponent(handle)}/availability`,
		retryable: true,
	});
	return result.ok ? success(result.data.body) : result;
}

/** Advisory, as with handles. */
export async function checkStorefrontSlug(slug: string): Promise<Result<Availability>> {
	const result = await execute<Availability>({
		method: "GET",
		path: `/v1/storefronts/${encodeURIComponent(slug)}/availability`,
		retryable: true,
	});
	return result.ok ? success(result.data.body) : result;
}

/** Stage 2b/2c: enable selling on an account that already exists. */
export async function startSelling(
	sessionToken: string,
	input: SellerRegistration,
): Promise<Result<SelfUser>> {
	const result = await execute<SelfUser>({
		method: "POST",
		path: "/v1/me/seller",
		body: input,
		sessionToken,
	});
	return result.ok ? success(result.data.body) : result;
}

/** Cities a seller can ship from, in registry order — the acquisition cities lead. */
export async function listCities(): Promise<Result<readonly City[]>> {
	const result = await execute<{ cities: readonly City[] }>({
		method: "GET",
		path: "/v1/cities",
		retryable: true,
	});
	return result.ok ? success(result.data.body.cities) : result;
}

export async function listListingCategories(): Promise<Result<readonly ListingCategory[]>> {
	const result = await execute<{ categories: readonly ListingCategory[] }>({
		method: "GET",
		path: "/v1/listing-categories",
		retryable: true,
	});
	return result.ok ? success(result.data.body.categories) : result;
}

export async function listOwnedListings(sessionToken: string): Promise<Result<readonly ListingSummary[]>> {
	const result = await execute<{ listings: readonly ListingSummary[] }>({
		method: "GET",
		path: "/v1/me/listings",
		sessionToken,
		retryable: true,
	});
	return result.ok ? success(result.data.body.listings) : result;
}

export async function fetchOwnedListing(sessionToken: string, id: string): Promise<Result<Listing>> {
	const result = await execute<Listing>({
		method: "GET",
		path: `/v1/me/listings/${encodeURIComponent(id)}`,
		sessionToken,
		retryable: true,
	});
	return result.ok ? success(result.data.body) : result;
}

export async function createListing(sessionToken: string, input: ListingDraft): Promise<Result<Listing>> {
	const result = await execute<Listing>({
		method: "POST",
		path: "/v1/me/listings",
		body: input,
		sessionToken,
	});
	return result.ok ? success(result.data.body) : result;
}

export async function updateListing(
	sessionToken: string,
	id: string,
	input: ListingDraft & { readonly expected_version: number },
): Promise<Result<Listing>> {
	const result = await execute<Listing>({
		method: "PATCH",
		path: `/v1/me/listings/${encodeURIComponent(id)}`,
		body: input,
		sessionToken,
	});
	return result.ok ? success(result.data.body) : result;
}

export async function actOnListing(
	sessionToken: string,
	id: string,
	action: "submit" | "pause" | "resume" | "mark_sold" | "archive",
): Promise<Result<Listing>> {
	const result = await execute<Listing>({
		method: "POST",
		path: `/v1/me/listings/${encodeURIComponent(id)}/actions`,
		body: { action },
		sessionToken,
	});
	return result.ok ? success(result.data.body) : result;
}

export async function uploadListingImage(sessionToken: string, file: File): Promise<Result<MediaAsset>> {
	const body = new FormData();
	body.set("file", file);
	let response: Response;
	try {
		response = await fetch(`${API_URL}/v1/media`, {
			method: "POST",
			headers: { Accept: "application/json", Cookie: `${SESSION_COOKIE}=${sessionToken}` },
			body,
			signal: AbortSignal.timeout(20_000),
			cache: "no-store",
		});
	} catch (cause) {
		return networkError("Could not upload the image", cause);
	}
	const payload = await readJson(response);
	return response.ok ? success(payload as MediaAsset) : failureFrom(response.status, payload);
}
