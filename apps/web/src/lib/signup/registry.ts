import type { FbrStatus, SellerKind, SellerTerms } from "@/lib/preloved/types";

/**
 * Every constant the signup flow argues about, declared once.
 *
 * Copy lives here rather than in JSX because three of these strings are legal
 * commitments and two are rendered in more than one place. A term whose wording
 * differs between the acceptance screen and the seller handbook is a dispute
 * nobody can adjudicate.
 */

// --- Stage 1: account creation ------------------------------------------------------

export interface SignupStep {
	readonly order: number;
	readonly path: string;
	/** Shown in the progress rail. Two words at most; it sits in a 5-inch column. */
	readonly label: string;
	readonly title: string;
	readonly blurb: string;
}

export const SIGNUP_STEPS = {
	phone: {
		order: 1,
		path: "/signup",
		label: "Number",
		title: "Start with your number",
		blurb: "One account per number. We send a six-digit code — no password to remember.",
	},
	code: {
		order: 2,
		path: "/signup/code",
		label: "Code",
		title: "Enter the code",
		blurb: "It expires in five minutes.",
	},
	handle: {
		order: 3,
		path: "/signup/handle",
		label: "Handle",
		title: "Pick a handle",
		blurb: "This is the only name buyers and sellers ever see. Your real name is never shown.",
	},
} as const satisfies Record<string, SignupStep>;

export type SignupStepKey = keyof typeof SIGNUP_STEPS;

export const SIGNUP_STEP_ORDER = ["phone", "code", "handle"] as const satisfies readonly SignupStepKey[];

/** The progress rail, derived from the registry so it can never disagree with it. */
export function signupRailSteps(): ReadonlyArray<{ key: SignupStepKey; label: string }> {
	return SIGNUP_STEP_ORDER.map((key) => ({ key, label: SIGNUP_STEPS[key].label }));
}

// --- Stage 2: the seller capability -------------------------------------------------

export interface SellerKindProfile {
	readonly kind: SellerKind;
	readonly label: string;
	readonly tagline: string;
	/** Two or three lines, rendered as a list on the chooser. */
	readonly points: readonly string[];
	readonly path: string;
}

export const SELLER_KINDS = {
	solo: {
		kind: "solo",
		label: "Just me",
		tagline: "Selling from my own wardrobe",
		points: [
			"List in a couple of minutes",
			"Your handle is your identity — no shop name needed",
			"Switch to a boutique later without a new account",
		],
		path: "/sell/solo",
	},
	boutique: {
		kind: "boutique",
		label: "A boutique",
		tagline: "A shop, a label, or a resale business",
		points: [
			"A storefront page buyers can browse and share",
			"Your own address on Preloved, indexed by search engines",
			"Logo, banner and a short bio",
		],
		path: "/sell/boutique",
	},
} as const satisfies Record<SellerKind, SellerKindProfile>;

export const SELLER_KIND_ORDER = ["solo", "boutique"] as const satisfies readonly SellerKind[];

export function isSellerKind(value: string): value is SellerKind {
	return value === "solo" || value === "boutique";
}

/**
 * The three acceptances.
 *
 * Deliberately not one checkbox. Each carries a different consequence, and a
 * single tick cannot evidence which of them the seller actually read — which is
 * the only question that matters when a listing is reported.
 *
 * `field` matches the API's problem field exactly, so a rejection renders
 * against the right control with no mapping table in between.
 */
export interface SellerTerm {
	/** Matches the API's request field, so the form posts what the contract names. */
	readonly id: keyof SellerTerms;
	readonly field: string;
	readonly title: string;
	readonly summary: string;
	/** What happens if it is broken. Stated plainly; this is the part people skip. */
	readonly consequence: string;
}

export const SELLER_TERMS = {
	replica_policy: {
		id: "replica_policy",
		field: "terms.replica_policy",
		title: "Label replicas as replicas",
		summary: "Replicas are welcome on Preloved when they say so on the listing.",
		consequence: "Passing one off as genuine is a permanent ban, first time.",
	},
	condition_disclosure: {
		id: "condition_disclosure",
		field: "terms.condition_disclosure",
		title: "Show the condition honestly",
		summary: "Five photos, one of the tag, one of any flaw, and the flaw described in words.",
		consequence: "Listings that hide a flaw are removed and the sale is refunded.",
	},
	on_platform_dealing: {
		id: "on_platform_dealing",
		field: "terms.on_platform_dealing",
		title: "Keep the deal on Preloved",
		summary: "Negotiate and take payment here, not on WhatsApp.",
		consequence: "Off-platform deals lose escrow, buyer protection and your seller rating.",
	},
} as const satisfies Record<string, SellerTerm>;

export const SELLER_TERM_ORDER = [
	"replica_policy",
	"condition_disclosure",
	"on_platform_dealing",
] as const satisfies readonly (keyof typeof SELLER_TERMS)[];

/**
 * Filer status under the Finance Act 2026.
 *
 * Captured now, acted on once a tax advisor has confirmed the rate
 * consequences. "Not sure" is a real answer and must not be a hidden default —
 * most individual sellers genuinely do not know.
 */
export interface FbrOption {
	readonly value: FbrStatus;
	readonly label: string;
	readonly hint: string;
}

export const FBR_OPTIONS = [
	{ value: "filer", label: "Filer", hint: "You have an NTN and file returns" },
	{ value: "non_filer", label: "Non-filer", hint: "No NTN" },
	{ value: "unsure", label: "Not sure", hint: "We will ask again before your first payout" },
] as const satisfies readonly FbrOption[];

// --- Courier expectation ------------------------------------------------------------

/**
 * How a city's coverage is described at signup.
 *
 * Signup is national from launch, so this sets expectations and never blocks:
 * telling a Gilgit seller "3–5 days" keeps her; refusing her does not.
 */
export const COVERAGE_COPY = {
	next_day: { label: "Next-day pickup", tone: "positive" },
	standard: { label: "1–2 day pickup", tone: "neutral" },
	extended: { label: "3–5 day pickup", tone: "caution" },
} as const satisfies Record<string, { label: string; tone: "positive" | "neutral" | "caution" }>;

export type CoverageKey = keyof typeof COVERAGE_COPY;

export function coverageCopy(coverage: string) {
	return COVERAGE_COPY[coverage as CoverageKey] ?? COVERAGE_COPY.standard;
}
