"use server";

import { revalidatePath } from "next/cache";
import { redirect } from "next/navigation";
import {
	actOnListing,
	createListing,
	listListingCategories,
	updateListing,
} from "@/lib/preloved/client.server";
import { readSessionToken } from "@/lib/preloved/session.server";
import { failedWith, refusedWith, type ActionState } from "@/lib/signup/action-state";
import { planListingDraft } from "@/lib/listing/planners";
import type { ListingActionState, ListingFormSnapshot } from "@/lib/listing/action-state";

export async function saveListing(previous: ListingActionState, form: FormData): Promise<ListingActionState> {
	const values = snapshotFrom(form);
	const session = await readSessionToken();
	if (!session) redirect("/signup?next=listings");
	const categoriesResult = await listListingCategories();
	if (!categoriesResult.ok) return withValues(failedWith(categoriesResult.error, previous), values);
	const draft = planListingDraft(
		{
			...values,
			mediaIds: values.photos.map((photo) => photo.id),
		},
		categoriesResult.data,
	);
	if (!draft)
		return withValues(refusedWith("Check the category, quantity, price and attributes.", previous), values);

	const id = values.listingId;
	const result = id
		? await updateListing(session, id, { ...draft, expected_version: Number(values.expectedVersion) })
		: await createListing(session, draft);
	if (!result.ok) return withValues(failedWith(result.error, previous), values);
	redirect(`/listings/${result.data.id}/edit?saved=1`);
}

function snapshotFrom(form: FormData): ListingFormSnapshot {
	const attributes: Record<string, string> = {};
	for (const [key, value] of form.entries()) {
		if (key.startsWith("attribute.") && typeof value === "string") attributes[key.slice(10)] = value;
	}
	const mediaIds = form.getAll("media_id").map(String);
	const mediaUrls = form.getAll("media_url").map(String);
	const variantCount = Number(form.get("variant_count") ?? 0);
	const variants = Array.from({ length: Number.isInteger(variantCount) ? variantCount : 0 }, (_, index) => {
		const variantAttributes: Record<string, string> = {};
		const prefix = `variant.${index}.attribute.`;
		for (const [key, value] of form.entries()) {
			if (key.startsWith(prefix) && typeof value === "string") {
				variantAttributes[key.slice(prefix.length)] = value;
			}
		}
		return {
			id: String(form.get(`variant.${index}.id`) ?? ""),
			priceRupees: String(form.get(`variant.${index}.price_rupees`) ?? ""),
			quantity: String(form.get(`variant.${index}.quantity`) ?? "1"),
			attributes: variantAttributes,
		};
	});
	return {
		listingId: String(form.get("listing_id") ?? ""),
		expectedVersion: String(form.get("expected_version") ?? ""),
		categoryId: String(form.get("category_id") ?? ""),
		kind: String(form.get("kind") ?? "single"),
		inventoryMode: String(form.get("inventory_mode") ?? "one_of_one"),
		quantity: String(form.get("quantity") ?? "1"),
		title: String(form.get("title") ?? ""),
		description: String(form.get("description") ?? ""),
		flaws: String(form.get("flaws") ?? ""),
		condition: String(form.get("condition") ?? ""),
		priceRupees: String(form.get("price_rupees") ?? ""),
		city: String(form.get("city") ?? ""),
		codEnabled: form.get("cod_enabled") === "true",
		photos: mediaIds.map((id, index) => ({ id, url: mediaUrls[index] ?? "" })).filter((photo) => photo.url),
		attributes,
		hasVariants: form.get("has_variants") === "true",
		variants,
	};
}

function withValues(state: ActionState, values: ListingFormSnapshot): ListingActionState {
	return { ...state, values };
}

export async function transitionListing(form: FormData): Promise<void> {
	const session = await readSessionToken();
	if (!session) redirect("/signup?next=listings");
	const id = String(form.get("listing_id") ?? "");
	const action = String(form.get("action") ?? "") as "submit" | "pause" | "resume" | "mark_sold" | "archive";
	const result = await actOnListing(session, id, action);
	if (!result.ok) {
		const reason = result.error.type === "invalid" ? "requirements" : "state";
		redirect(`/listings/${id}/edit?action_error=${reason}`);
	}
	revalidatePath("/listings");
	revalidatePath(`/listings/${id}/edit`);
	redirect(`/listings/${id}/edit${action === "submit" ? "?submitted=1" : ""}`);
}
