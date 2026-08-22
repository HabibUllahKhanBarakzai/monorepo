import { describe, expect, it } from "vitest";
import { planListingDraft } from "./planners";
import type { ListingCategory } from "@/lib/preloved/types";

const category = {
	id: "11111111-1111-1111-1111-111111111111",
	slug: "formal-wear",
	name_en: "Formal wear",
	name_ur: "فارمل",
	fields: [
		{
			key: "material",
			label_en: "Fabric",
			label_ur: "کپڑا",
			question: "What fabric is it made from?",
			value_kind: "text",
			allowed_values: [],
			scope: "product",
			required: true,
			unit: null,
		},
		{
			key: "pieces",
			label_en: "Pieces",
			label_ur: "حصے",
			question: "How many pieces are included?",
			value_kind: "integer",
			allowed_values: [],
			scope: "product",
			required: false,
			unit: null,
		},
		{
			key: "size",
			label_en: "Size",
			label_ur: "سائز",
			question: "What size is it?",
			value_kind: "text",
			allowed_values: [],
			scope: "variant",
			required: false,
			unit: null,
		},
	],
} satisfies ListingCategory;

describe("planListingDraft", () => {
	it("pins one-of-one inventory to one and keeps the whole PKR price", () => {
		const plan = planListingDraft(
			{
				categoryId: category.id,
				kind: "single",
				inventoryMode: "one_of_one",
				quantity: "90",
				title: "  Silk formal suit ",
				description: "A detailed description of the outfit.",
				flaws: "None",
				condition: "like_new",
				priceRupees: "12500",
				city: "lahore",
				mediaIds: ["asset"],
				attributes: { material: "silk", pieces: "3" },
				hasVariants: false,
				variants: [],
			},
			[category],
		);
		expect(plan).toMatchObject({
			quantity: 1,
			price_pkr: 12_500,
			title: "Silk formal suit",
			attributes: { material: "silk", pieces: 3 },
		});
	});

	it("keeps tracked inventory explicit", () => {
		const plan = planListingDraft(
			{
				categoryId: category.id,
				kind: "bundle",
				inventoryMode: "tracked",
				quantity: "24",
				title: "Lawn bundle",
				description: "Twenty four identical unstitched lawn sets.",
				flaws: "",
				condition: "new_with_tags",
				priceRupees: "3500",
				city: "karachi",
				mediaIds: [],
				attributes: { material: "lawn" },
				hasVariants: false,
				variants: [],
			},
			[category],
		);
		expect(plan?.quantity).toBe(24);
		expect(plan?.inventory_mode).toBe("tracked");
		expect(plan?.kind).toBe("bundle");
	});

	it("plans variant attributes, prices, and stock independently", () => {
		const plan = planListingDraft(
			{
				categoryId: category.id,
				kind: "single",
				inventoryMode: "one_of_one",
				quantity: "1",
				title: "Silk formal suit",
				description: "A detailed description of the outfit.",
				flaws: "",
				condition: "like_new",
				priceRupees: "",
				city: "lahore",
				mediaIds: [],
				attributes: { material: "silk" },
				hasVariants: true,
				variants: [
					{ id: "", priceRupees: "12000", quantity: "2", attributes: { size: "S" } },
					{ id: "variant-id", priceRupees: "13000", quantity: "3", attributes: { size: "M" } },
				],
			},
			[category],
		);

		expect(plan).toMatchObject({
			inventory_mode: "tracked",
			quantity: 5,
			price_pkr: 12_000,
			attributes: { material: "silk" },
			variants: [
				{ name: "S", quantity: 2, price_pkr: 12_000, attributes: { size: "S" } },
				{ id: "variant-id", name: "M", quantity: 3, price_pkr: 13_000, attributes: { size: "M" } },
			],
		});
	});
});
