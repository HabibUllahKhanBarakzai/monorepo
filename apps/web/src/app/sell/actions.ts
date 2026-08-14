"use server";

import { redirect } from "next/navigation";
import { checkStorefrontSlug, startSelling } from "@/lib/preloved/client.server";
import { readSessionToken } from "@/lib/preloved/session.server";
import type { Availability } from "@/lib/preloved/types";
import { failedWith, refusedWith, type ActionState } from "@/lib/signup/action-state";
import { planSellerRegistration, readTerms } from "@/lib/signup/planners";
import { isSellerKind } from "@/lib/signup/registry";

/**
 * Stage 2b and 2c.
 *
 * One action for both kinds: solo and boutique differ by which fields are sent,
 * which `planSellerRegistration` decides, not by which code path runs. Two
 * actions would be two places to forget a term.
 */
export async function registerSeller(previous: ActionState, form: FormData): Promise<ActionState> {
	const kind = String(form.get("kind") ?? "");
	if (!isSellerKind(kind)) {
		return refusedWith("Choose whether you are selling as an individual or as a boutique.", previous);
	}

	const sessionToken = await readSessionToken();
	if (!sessionToken) {
		redirect("/signup?next=sell");
	}

	const registration = planSellerRegistration({
		kind,
		city: String(form.get("city") ?? ""),
		terms: readTerms(form),
		storefront: {
			name: String(form.get("storefront_name") ?? ""),
			slug: String(form.get("storefront_slug") ?? ""),
			bio: String(form.get("storefront_bio") ?? ""),
		},
		fbrStatus: String(form.get("fbr_status") ?? ""),
	});

	const result = await startSelling(sessionToken, registration);
	if (!result.ok) {
		return failedWith(result.error, previous);
	}

	redirect("/sell/done");
}

/**
 * Live availability for the storefront address.
 *
 * Advisory, like the handle check. `null` on failure so a dropped request leaves
 * the field usable.
 */
export async function lookUpStorefrontSlug(slug: string): Promise<Availability | null> {
	const normalised = slug.trim().toLowerCase();
	if (normalised.length < 3) return null;

	const result = await checkStorefrontSlug(normalised);
	return result.ok ? result.data : null;
}
