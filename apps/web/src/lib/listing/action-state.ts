import type { ActionState } from "@/lib/signup/action-state";

export interface ListingFormSnapshot {
	readonly listingId: string;
	readonly expectedVersion: string;
	readonly categoryId: string;
	readonly kind: string;
	readonly inventoryMode: string;
	readonly quantity: string;
	readonly title: string;
	readonly description: string;
	readonly flaws: string;
	readonly condition: string;
	readonly priceRupees: string;
	readonly city: string;
	readonly codEnabled: boolean;
	readonly photos: readonly { readonly id: string; readonly url: string }[];
	readonly attributes: Readonly<Record<string, string>>;
	readonly hasVariants: boolean;
	readonly variants: readonly ListingVariantSnapshot[];
}

export interface ListingVariantSnapshot {
	readonly id: string;
	readonly priceRupees: string;
	readonly quantity: string;
	readonly attributes: Readonly<Record<string, string>>;
}

export interface ListingActionState extends ActionState {
	readonly values?: ListingFormSnapshot;
}

export const IDLE_LISTING_ACTION_STATE: ListingActionState = { status: "idle", attempt: 0 };
