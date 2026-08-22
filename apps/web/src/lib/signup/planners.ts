import type { SellerKind, SellerRegistration, SellerTerms } from "@/lib/preloved/types";
import { SELLER_KINDS, SIGNUP_STEPS } from "./registry";

/**
 * Pure decisions for the signup flow.
 *
 * Nothing here touches the network, cookies, or the DOM, so every rule below is
 * testable with a plain object. The Server Actions are the shell that executes
 * what these return.
 */

// --- Phone ---------------------------------------------------------------------------

/**
 * Format a Pakistani number as it is typed: `03001234567` → `0300 1234567`.
 *
 * Presentation only. The API normalises to E.164 and is the sole authority on
 * what a valid number is — this exists so the field does not look like a wall of
 * digits on a small screen.
 */
export function formatPhoneAsTyped(raw: string): string {
	const digits = raw.replace(/\D/g, "");
	if (digits === "") return "";

	// Someone pasting +92… or 0092… should see it become the local form they
	// recognise rather than fighting the field.
	const local = digits.startsWith("0092")
		? `0${digits.slice(4)}`
		: digits.startsWith("92") && digits.length >= 11
			? `0${digits.slice(2)}`
			: digits.startsWith("3")
				? `0${digits}`
				: digits;

	const trimmed = local.slice(0, 11);
	return trimmed.length <= 4 ? trimmed : `${trimmed.slice(0, 4)} ${trimmed.slice(4)}`;
}

/**
 * Whether the number is complete enough to submit.
 *
 * An affordance for the submit button, not a validation. Being stricter here
 * than the API is how a legitimate number becomes unsubmittable with no
 * explanation, so this only checks length and the mobile prefix.
 */
export function looksSubmittable(raw: string): boolean {
	const digits = raw.replace(/\D/g, "");
	const national = digits.startsWith("0092")
		? digits.slice(4)
		: digits.startsWith("92") && digits.length === 12
			? digits.slice(2)
			: digits.startsWith("0")
				? digits.slice(1)
				: digits;
	return national.length === 10 && national.startsWith("3");
}

// --- Routing -------------------------------------------------------------------------

/** Why the person is signing up. Carried through the flow as `?next=`. */
export type SignupIntent = "sell" | "browse" | `checkout:${string}` | `offer:${string}`;

export function readIntent(value: string | undefined | null): SignupIntent {
	if (value === "sell") return "sell";
	if (
		value &&
		/^checkout:[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i.test(value)
	) {
		return value as `checkout:${string}`;
	}
	if (
		value &&
		/^offer:[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i.test(value)
	) {
		return value as `offer:${string}`;
	}
	return "browse";
}

export type Destination =
	| { action: "choose_handle"; path: string }
	| { action: "start_selling"; path: string }
	| { action: "enter_app"; path: string };

/**
 * Where to send someone once they are authenticated.
 *
 * One planner for two call sites — after code verification and after handle
 * selection — because the rule is the same at both and a duplicated version
 * would diverge the first time the intent handling changed.
 */
export function planDestination(input: {
	profileComplete: boolean;
	alreadySells: boolean;
	intent: SignupIntent;
	sellerKind?: SellerKind | null;
}): Destination {
	// Stage 1.3 outstanding beats every other consideration: buyers see a handle,
	// and a seller without one has no identity to attach a listing to.
	if (!input.profileComplete) {
		return { action: "choose_handle", path: SIGNUP_STEPS.handle.path };
	}

	// Selling is a capability, so someone who already has it is not sent back
	// through a flow that would only 409.
	if (input.intent === "sell" && !input.alreadySells) {
		const path = input.sellerKind ? SELLER_KINDS[input.sellerKind].path : "/sell";
		return { action: "start_selling", path };
	}
	if (input.intent.startsWith("checkout:")) {
		return { action: "enter_app", path: `/checkout/${input.intent.slice("checkout:".length)}` };
	}
	if (input.intent.startsWith("offer:")) {
		return { action: "enter_app", path: `/items/${input.intent.slice("offer:".length)}?offer=1` };
	}

	return { action: "enter_app", path: "/" };
}

/** Append the intent to a path, so it survives a redirect. */
export function withIntent(path: string, intent: SignupIntent): string {
	return intent === "browse" ? path : `${path}?next=${encodeURIComponent(intent)}`;
}

// --- Resend cooldown -------------------------------------------------------------------

export type ResendState = { action: "wait"; seconds: number } | { action: "ready" };

/**
 * Whether the resend link is live yet.
 *
 * Clamped at both ends: a clock skewed forward would otherwise show a countdown
 * that never reaches zero, and one skewed back would show a negative.
 */
export function planResend(resendAvailableAt: string, nowMs: number): ResendState {
	const available = Date.parse(resendAvailableAt);
	if (Number.isNaN(available)) return { action: "ready" };

	const seconds = Math.ceil((available - nowMs) / 1000);
	if (seconds <= 0) return { action: "ready" };
	return { action: "wait", seconds: Math.min(seconds, 300) };
}

// --- Storefront ---------------------------------------------------------------------

const SLUG_MAX_LENGTH = 40;

/**
 * Derive a storefront slug from its display name.
 *
 * Mirrors `account.SlugFromName` in the Go service so the field shows the same
 * default the server would pick. The server remains authoritative — this is a
 * pre-filled, editable suggestion, not a validation — but the two must agree or
 * the default value fails its own form on submit.
 *
 * Non-ASCII is dropped rather than transliterated: a wrong transliteration in a
 * permanent, indexed URL is worse than a shorter one the seller can edit.
 *
 * @example deriveStorefrontSlug("Zohra & Co.") // "zohra-co"
 */
export function deriveStorefrontSlug(name: string): string {
	let slug = "";
	let lastWasDash = true; // suppresses a leading dash

	for (const character of name.trim().toLowerCase()) {
		if (/[a-z0-9]/.test(character)) {
			slug += character;
			lastWasDash = false;
		} else if (/[\s\-_.&]/.test(character) && !lastWasDash) {
			slug += "-";
			lastWasDash = true;
		}
	}

	return trimDashes(trimDashes(slug).slice(0, SLUG_MAX_LENGTH));
}

function trimDashes(value: string): string {
	return value.replace(/^-+/, "").replace(/-+$/, "");
}

/** The public address a slug will produce, for the live preview under the field. */
export function storefrontUrl(slug: string): string {
	return `preloved.pk/shop/${slug || "your-shop"}`;
}

// --- Registration ----------------------------------------------------------------------

/**
 * Shape a submitted form into the API's registration body.
 *
 * The one rule it enforces is structural: storefront fields are sent for a
 * boutique and omitted for a solo seller. Sending them anyway is a 422, and
 * absorbing that here rather than at the API would produce an account the
 * buyer-facing code cannot classify.
 */
export function planSellerRegistration(input: {
	kind: SellerKind;
	city: string;
	terms: SellerTerms;
	storefront: { name: string; slug: string; bio: string } | null;
	fbrStatus: string;
}): SellerRegistration {
	const registration: SellerRegistration = {
		kind: input.kind,
		city: input.city,
		terms: input.terms,
	};

	if (input.kind !== "boutique") {
		return registration;
	}

	return {
		...registration,
		storefront: {
			name: input.storefront?.name.trim() ?? "",
			slug: input.storefront?.slug.trim() ?? "",
			// An empty bio is absent, not an empty string: two ways to say "none"
			// is one more than the column should have to store.
			bio: input.storefront?.bio.trim() || null,
		},
		...(isFbrStatus(input.fbrStatus) ? { fbr_status: input.fbrStatus } : {}),
	};
}

function isFbrStatus(value: string): value is SellerRegistration["fbr_status"] & string {
	return value === "filer" || value === "non_filer" || value === "unsure";
}

/** Read the three acceptances off a submitted form. */
export function readTerms(form: { get(name: string): FormDataEntryValue | null }): SellerTerms {
	return {
		replica_policy: form.get("replica_policy") === "on",
		condition_disclosure: form.get("condition_disclosure") === "on",
		on_platform_dealing: form.get("on_platform_dealing") === "on",
	};
}
