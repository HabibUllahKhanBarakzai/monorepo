import "server-only";

import { cookies } from "next/headers";
import { SESSION_COOKIE } from "./client.server";

/**
 * Session and in-flight signup state, held in HttpOnly cookies on this app's
 * origin.
 *
 * The token is re-issued here rather than passed through from the API because
 * the two run on different origins in development and behind different paths in
 * production. Nothing in the browser can read either cookie.
 */

/** Carries the OTP challenge between the phone step and the code step. */
export const CHALLENGE_COOKIE = "preloved_challenge";

interface IssuedSession {
	readonly token: string;
	readonly expiresAt: Date | null;
}

/**
 * Pull the session out of the API's `Set-Cookie` headers.
 *
 * Pure, and separate from the cookie store, because the parsing is the part
 * worth testing and `cookies()` is the part that needs a request context.
 *
 * @example
 * parseSessionCookie(["preloved_session=abc; Path=/; HttpOnly"]) // { token: "abc", expiresAt: null }
 */
export function parseSessionCookie(setCookies: readonly string[]): IssuedSession | null {
	for (const header of setCookies) {
		const [pair, ...attributes] = header.split(";");
		const separator = pair?.indexOf("=") ?? -1;
		if (!pair || separator < 0) continue;

		const name = pair.slice(0, separator).trim();
		const value = pair.slice(separator + 1).trim();
		if (name !== SESSION_COOKIE || value === "") continue;

		return { token: value, expiresAt: readExpiry(attributes) };
	}
	return null;
}

function readExpiry(attributes: readonly string[]): Date | null {
	for (const attribute of attributes) {
		const [key, ...rest] = attribute.split("=");
		if (key?.trim().toLowerCase() !== "expires") continue;

		const parsed = new Date(rest.join("="));
		// An unparseable date becomes a session cookie rather than an Invalid Date
		// written into the jar, which browsers treat as "expire immediately".
		return Number.isNaN(parsed.getTime()) ? null : parsed;
	}
	return null;
}

export async function readSessionToken(): Promise<string | null> {
	const store = await cookies();
	return store.get(SESSION_COOKIE)?.value ?? null;
}

export async function writeSession(session: IssuedSession): Promise<void> {
	const store = await cookies();
	store.set(SESSION_COOKIE, session.token, {
		httpOnly: true,
		sameSite: "lax",
		secure: process.env.NODE_ENV === "production",
		path: "/",
		...(session.expiresAt ? { expires: session.expiresAt } : {}),
	});
}

export async function clearSession(): Promise<void> {
	const store = await cookies();
	store.delete(SESSION_COOKIE);
	store.delete(CHALLENGE_COOKIE);
}

/**
 * The in-flight challenge.
 *
 * A cookie rather than client state so that a refresh, a backgrounded tab, or a
 * connection drop between the phone step and the code step does not send the
 * user back to the start — which on a patchy connection is a routine event.
 */
export interface PendingChallenge {
	readonly challengeId: string;
	readonly maskedPhone: string;
	readonly expiresAt: string;
	readonly resendAvailableAt: string;
	/**
	 * The number as it was typed, so a resend does not have to un-mask anything.
	 *
	 * Kept here rather than in a hidden form field: the masked version exists so
	 * the code screen does not show the number, and a hidden input would put the
	 * full number back into the HTML that screen renders.
	 */
	readonly phone: string;
	/**
	 * The code itself, when the API is configured to echo it.
	 *
	 * Development only, twice over: the API refuses to echo outside development,
	 * and {@link devCodeVisible} refuses to surface it outside development. It
	 * exists so the flow can be driven — by a person or by Playwright — before an
	 * SMS provider is contracted.
	 */
	readonly devCode?: string;
}

/**
 * Whether a development code may be shown.
 *
 * Two independent gates have to agree. One of them being flipped by accident is
 * a mistake; both being flipped is a decision.
 */
export function devCodeVisible(): boolean {
	return process.env.NODE_ENV !== "production" && process.env.PRELOVED_SHOW_DEV_OTP === "true";
}

export async function writePendingChallenge(challenge: PendingChallenge): Promise<void> {
	const store = await cookies();
	store.set(CHALLENGE_COOKIE, JSON.stringify(challenge), {
		httpOnly: true,
		sameSite: "lax",
		secure: process.env.NODE_ENV === "production",
		path: "/",
		// Ten minutes: twice the code's lifetime, so an expired code produces a
		// clear "that code expired" rather than a bare redirect to the start.
		maxAge: 600,
	});
}

export async function readPendingChallenge(): Promise<PendingChallenge | null> {
	const store = await cookies();
	const raw = store.get(CHALLENGE_COOKIE)?.value;
	if (!raw) return null;

	try {
		const parsed: unknown = JSON.parse(raw);
		return isPendingChallenge(parsed) ? parsed : null;
	} catch {
		// A malformed cookie is treated as no cookie. It can only come from a
		// format change on our side, and restarting the flow is the right recovery.
		return null;
	}
}

export async function clearPendingChallenge(): Promise<void> {
	const store = await cookies();
	store.delete(CHALLENGE_COOKIE);
}

function isPendingChallenge(value: unknown): value is PendingChallenge {
	if (typeof value !== "object" || value === null) return false;
	const candidate = value as Record<string, unknown>;
	return (
		typeof candidate.challengeId === "string" &&
		typeof candidate.maskedPhone === "string" &&
		typeof candidate.expiresAt === "string" &&
		typeof candidate.resendAvailableAt === "string" &&
		typeof candidate.phone === "string"
	);
}
