import type { PublicListingFilters } from "@/lib/preloved/client.server";

export const MARKETPLACE_CONDITIONS = ["new_with_tags", "like_new", "good", "fair"] as const;

type QueryValue = string | readonly string[] | undefined;

export interface MarketplacePlan {
	readonly filters: PublicListingFilters;
	readonly values: {
		readonly q: string;
		readonly category: string;
		readonly city: string;
		readonly condition: string;
		readonly minPrice: string;
		readonly maxPrice: string;
	};
}

export function planMarketplaceSearch(params: Readonly<Record<string, QueryValue>>): MarketplacePlan {
	const q = clean(first(params.q));
	const category = clean(first(params.category));
	const city = clean(first(params.city));
	const rawCondition = clean(first(params.condition));
	const condition = MARKETPLACE_CONDITIONS.includes(rawCondition as (typeof MARKETPLACE_CONDITIONS)[number])
		? rawCondition
		: "";
	const minPrice = positiveInteger(first(params.min_price));
	const maxPrice = positiveInteger(first(params.max_price));

	return {
		filters: {
			...(q ? { q } : {}),
			...(category ? { category } : {}),
			...(city ? { city } : {}),
			...(condition ? { condition } : {}),
			...(minPrice ? { minPrice: Number(minPrice) } : {}),
			...(maxPrice ? { maxPrice: Number(maxPrice) } : {}),
		},
		values: { q, category, city, condition, minPrice, maxPrice },
	};
}

function first(value: QueryValue): string {
	if (typeof value === "string" || value === undefined) return value ?? "";
	return value[0] ?? "";
}

function clean(value: string): string {
	return value.trim().slice(0, 120);
}

function positiveInteger(value: string): string {
	const cleaned = clean(value);
	return /^\d+$/.test(cleaned) && Number(cleaned) > 0 ? String(Number(cleaned)) : "";
}

export function conditionLabel(condition: string): string {
	return (
		(
			{
				new_with_tags: "New with tags",
				like_new: "Like new",
				good: "Good",
				fair: "Fair",
			} as Record<string, string>
		)[condition] ?? condition
	);
}

export function formatPKR(price: number): string {
	return `PKR ${new Intl.NumberFormat("en-PK").format(price)}`;
}
