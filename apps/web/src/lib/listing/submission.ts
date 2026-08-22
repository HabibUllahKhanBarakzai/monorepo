import type { ListingCategory } from "@/lib/preloved/types";

const MINIMUM_SUBMISSION_PHOTOS = 5;

export interface SubmissionCheck {
	readonly key: "photos" | "required_details";
	readonly label: string;
	readonly detail: string;
	readonly complete: boolean;
}

export interface SubmissionReadiness {
	readonly ready: boolean;
	readonly checks: readonly SubmissionCheck[];
}

interface SubmissionCandidate {
	readonly media: readonly unknown[];
	readonly attributes: Readonly<Record<string, unknown>>;
	readonly variants: readonly { readonly attributes: Readonly<Record<string, unknown>> }[];
}

/** Mirror the API's submission requirements so the seller can fix them before confirming. */
export function planSubmissionReadiness(
	listing: SubmissionCandidate,
	category: ListingCategory,
): SubmissionReadiness {
	const photoCount = listing.media.length;
	const missingDetails = category.fields.flatMap((field) => {
		if (!field.required) return [];
		if (field.scope === "product") {
			return hasAttribute(listing.attributes, field.key) ? [] : [field.label_en];
		}
		return listing.variants.flatMap((variant, index) =>
			hasAttribute(variant.attributes, field.key)
				? []
				: [`${field.label_en}${listing.variants.length > 1 ? ` for option ${index + 1}` : ""}`],
		);
	});
	const checks: readonly SubmissionCheck[] = [
		{
			key: "photos",
			label: "At least 5 photos",
			detail:
				photoCount >= MINIMUM_SUBMISSION_PHOTOS
					? `${photoCount} photos added`
					: `Add ${MINIMUM_SUBMISSION_PHOTOS - photoCount} more ${MINIMUM_SUBMISSION_PHOTOS - photoCount === 1 ? "photo" : "photos"}`,
			complete: photoCount >= MINIMUM_SUBMISSION_PHOTOS,
		},
		{
			key: "required_details",
			label: "Required item details",
			detail:
				missingDetails.length === 0
					? "All required details are filled in"
					: `Add ${missingDetails.join(", ")}`,
			complete: missingDetails.length === 0,
		},
	];
	return { ready: checks.every((check) => check.complete), checks };
}

function hasAttribute(attributes: Readonly<Record<string, unknown>>, key: string): boolean {
	return Object.prototype.hasOwnProperty.call(attributes, key);
}
