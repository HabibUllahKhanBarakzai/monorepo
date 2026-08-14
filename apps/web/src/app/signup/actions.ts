"use server";

import { headers } from "next/headers";
import { redirect } from "next/navigation";
import { checkHandle, completeProfile, fetchSelf, requestOtp, verifyOtp } from "@/lib/preloved/client.server";
import type { Availability } from "@/lib/preloved/types";
import {
	clearPendingChallenge,
	devCodeVisible,
	parseSessionCookie,
	readPendingChallenge,
	readSessionToken,
	writePendingChallenge,
	writeSession,
} from "@/lib/preloved/session.server";
import { failedWith, refusedWith, type ActionState } from "@/lib/signup/action-state";
import { planDestination, readIntent, withIntent } from "@/lib/signup/planners";
import { SIGNUP_STEPS } from "@/lib/signup/registry";

/**
 * Stage 1, as Server Actions.
 *
 * Each one is a shell: read the form, call one client operation, translate the
 * failure, redirect on success. The decisions live in `planners.ts` and the
 * network shape lives in `client.server.ts`.
 */

/** Send a code and move to the code step. */
export async function requestCode(previous: ActionState, form: FormData): Promise<ActionState> {
	const phone = String(form.get("phone") ?? "").trim();
	const intent = readIntent(String(form.get("intent") ?? ""));

	if (phone === "") {
		return refusedWith("Enter your mobile number.", previous);
	}

	const result = await requestOtp({ phone, clientIP: await callerAddress() });
	if (!result.ok) {
		return failedWith(result.error, previous);
	}

	await writePendingChallenge({
		challengeId: result.data.challenge_id,
		maskedPhone: result.data.masked_phone,
		expiresAt: result.data.expires_at,
		resendAvailableAt: result.data.resend_available_at,
		phone,
		...(devCodeVisible() && result.data.dev_code ? { devCode: result.data.dev_code } : {}),
	});

	// Never inside a try/catch: redirect signals by throwing, and catching it
	// here would swallow the navigation and leave the user on this step.
	redirect(withIntent(SIGNUP_STEPS.code.path, intent));
}

/** Verify a code, adopt the session, and route by what the account still needs. */
export async function verifyCode(previous: ActionState, form: FormData): Promise<ActionState> {
	const code = String(form.get("code") ?? "").trim();
	const intent = readIntent(String(form.get("intent") ?? ""));

	if (code.length !== 6) {
		return refusedWith("Enter all six digits.", previous);
	}

	const pending = await readPendingChallenge();
	if (!pending) {
		// The cookie outlives the code by design, so reaching here means a very
		// stale tab rather than an expired code.
		redirect(withIntent(SIGNUP_STEPS.phone.path, intent));
	}

	const result = await verifyOtp({ challengeId: pending.challengeId, code });
	if (!result.ok) {
		return failedWith(result.error, previous);
	}

	const session = parseSessionCookie(result.data.setCookies);
	if (!session) {
		// The API answered 200 without a session cookie. Not recoverable here, and
		// silently continuing would produce a signed-out "signed in" state.
		return refusedWith("We could not start your session. Try again.", previous);
	}

	await writeSession(session);
	await clearPendingChallenge();

	const user = result.data.authentication.user;
	const destination = planDestination({
		profileComplete: user.handle !== null,
		alreadySells: user.seller !== null,
		intent,
	});
	redirect(withIntent(destination.path, intent));
}

/** Ask for a fresh code. The API's cooldown is the authority; this surfaces it. */
export async function resendCode(previous: ActionState, form: FormData): Promise<ActionState> {
	const intent = readIntent(String(form.get("intent") ?? ""));
	const pending = await readPendingChallenge();
	if (!pending) {
		redirect(withIntent(SIGNUP_STEPS.phone.path, intent));
	}

	// The number comes from the challenge cookie, not from the form, so the code
	// screen never has to hold it in its HTML.
	const result = await requestOtp({ phone: pending.phone, clientIP: await callerAddress() });
	if (!result.ok) {
		return failedWith(result.error, previous);
	}

	await writePendingChallenge({
		challengeId: result.data.challenge_id,
		maskedPhone: result.data.masked_phone,
		expiresAt: result.data.expires_at,
		resendAvailableAt: result.data.resend_available_at,
		phone: pending.phone,
		...(devCodeVisible() && result.data.dev_code ? { devCode: result.data.dev_code } : {}),
	});
	redirect(withIntent(SIGNUP_STEPS.code.path, intent));
}

/** Stage 1.3: claim the handle and finish account creation. */
export async function claimHandle(previous: ActionState, form: FormData): Promise<ActionState> {
	const handle = String(form.get("handle") ?? "")
		.trim()
		.toLowerCase();
	const locale = String(form.get("locale") ?? "en");
	const intent = readIntent(String(form.get("intent") ?? ""));

	const sessionToken = await readSessionToken();
	if (!sessionToken) {
		redirect(withIntent(SIGNUP_STEPS.phone.path, intent));
	}

	const result = await completeProfile(sessionToken, {
		handle,
		locale: locale === "ur" ? "ur" : "en",
	});
	if (!result.ok) {
		return failedWith(result.error, previous);
	}

	const destination = planDestination({
		profileComplete: result.data.handle !== null,
		alreadySells: result.data.seller !== null,
		intent,
	});
	redirect(destination.path);
}

/**
 * Live availability for the handle field.
 *
 * Advisory: the unique index decides the real winner when the handle is claimed,
 * so a `true` here is "probably yours", not a reservation. Returning `null` on
 * failure is deliberate — a dropped availability check must leave the field
 * usable rather than block a submit that would have worked.
 */
export async function lookUpHandle(handle: string): Promise<Availability | null> {
	const normalised = handle.trim().toLowerCase();
	if (normalised.length < 3) return null;

	const result = await checkHandle(normalised);
	return result.ok ? result.data : null;
}

/**
 * The browser's address, for the API's per-IP rate limit.
 *
 * Without it the API sees this server's address on every request and buckets
 * every visitor together — which turns the limit from a control on abuse into a
 * platform-wide signup outage once the window fills.
 *
 * The leftmost entry is the address the first proxy saw. It is only as
 * trustworthy as the deployment in front of this app, which is exactly why the
 * API re-checks it against its own TRUSTED_PROXIES rather than believing us.
 */
async function callerAddress(): Promise<string | null> {
	const store = await headers();
	const forwarded = store.get("x-forwarded-for");
	if (forwarded) {
		return forwarded.split(",")[0]?.trim() || null;
	}
	return store.get("x-real-ip");
}

/** The signed-in account, for pages that need to decide what to render. */
export async function currentAccount() {
	const sessionToken = await readSessionToken();
	if (!sessionToken) return null;

	const result = await fetchSelf(sessionToken);
	return result.ok ? result.data : null;
}
