import type { ListingCategory, ListingDraft, ListingVariantDraft } from "@/lib/preloved/types";

export interface RawListingVariant {
	readonly id: string;
	readonly priceRupees: string;
	readonly quantity: string;
	readonly attributes: Readonly<Record<string, string>>;
}

export interface RawListingForm {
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
	readonly codEnabled?: boolean;
	readonly mediaIds: readonly string[];
	readonly attributes: Readonly<Record<string, string>>;
	readonly hasVariants: boolean;
	readonly variants: readonly RawListingVariant[];
}

export function planListingDraft(
	raw: RawListingForm,
	categories: readonly ListingCategory[],
): ListingDraft | null {
	const category = categories.find((item) => item.id === raw.categoryId);
	if (!category) return null;
	const price = Number(raw.priceRupees);
	const quantity = raw.inventoryMode === "one_of_one" ? 1 : Number(raw.quantity);
	if (!Number.isFinite(price) || !Number.isInteger(quantity)) return null;

	const attributes = planAttributes(
		category.fields.filter((field) => !raw.hasVariants || field.scope === "product"),
		raw.attributes,
	);
	if (!attributes) return null;
	let variants: ListingVariantDraft[] | undefined;
	if (raw.hasVariants) {
		const plannedVariants = planVariants(raw.variants, category);
		if (!plannedVariants || plannedVariants.length < 2) return null;
		variants = plannedVariants;
	}
	const plannedPrice = variants ? Math.min(...variants.map((variant) => variant.price_pkr)) : price;
	const plannedQuantity = variants
		? variants.reduce((total, variant) => total + variant.quantity, 0)
		: quantity;

	return {
		category_id: raw.categoryId,
		kind: raw.kind === "bundle" ? "bundle" : "single",
		inventory_mode: variants || raw.inventoryMode === "tracked" ? "tracked" : "one_of_one",
		quantity: plannedQuantity,
		title: raw.title.trim(),
		description: raw.description.trim(),
		flaws: raw.flaws.trim(),
		condition: isCondition(raw.condition) ? raw.condition : "good",
		price_pkr: Math.round(plannedPrice),
		city: raw.city,
		cod_enabled: raw.codEnabled ?? true,
		media_ids: [...raw.mediaIds],
		attributes,
		variants,
	};
}

function planVariants(
	rawVariants: readonly RawListingVariant[],
	category: ListingCategory,
): ListingVariantDraft[] | null {
	const fields = category.fields.filter((field) => field.scope === "variant");
	const planned: ListingVariantDraft[] = [];
	for (const [index, raw] of rawVariants.entries()) {
		const price = Number(raw.priceRupees);
		const quantity = Number(raw.quantity);
		if (!Number.isFinite(price) || !Number.isInteger(quantity)) return null;
		const attributes = planAttributes(fields, raw.attributes);
		if (!attributes) return null;
		const name = fields
			.map((field) => raw.attributes[field.key]?.trim())
			.filter(Boolean)
			.join(" · ");
		planned.push({
			...(raw.id ? { id: raw.id } : {}),
			name: name || `Option ${index + 1}`,
			inventory_mode: "tracked",
			quantity,
			price_pkr: Math.round(price),
			attributes,
		});
	}
	return planned;
}

function planAttributes(
	fields: ListingCategory["fields"],
	raw: Readonly<Record<string, string>>,
): Record<string, unknown> | null {
	const attributes: Record<string, unknown> = {};
	for (const field of fields) {
		const value = raw[field.key]?.trim();
		if (!value) continue;
		if (field.value_kind === "integer" || field.value_kind === "decimal") {
			const numeric = Number(value);
			if (!Number.isFinite(numeric)) return null;
			attributes[field.key] = numeric;
		} else if (field.value_kind === "boolean") {
			attributes[field.key] = value === "true";
		} else if (field.value_kind === "text_list") {
			attributes[field.key] = value
				.split(",")
				.map((item) => item.trim())
				.filter(Boolean);
		} else {
			attributes[field.key] = value;
		}
	}
	return attributes;
}

function isCondition(value: string): value is ListingDraft["condition"] {
	return value === "new_with_tags" || value === "like_new" || value === "good" || value === "fair";
}
