import { describe, expect, it } from "vitest";
import type { ListingCategory } from "@/lib/preloved/types";
import { planSubmissionReadiness } from "./submission";

const category = {
	id: "11111111-1111-1111-1111-111111111111",
	slug: "shirts",
	name_en: "Shirts",
	name_ur: "شرٹس",
	fields: [
		{
			key: "material",
			label_en: "Material",
			label_ur: "کپڑا",
			question: "What material is it?",
			value_kind: "text",
			allowed_values: [],
			scope: "product",
			required: true,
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
			required: true,
			unit: null,
		},
	],
} satisfies ListingCategory;

describe("planSubmissionReadiness", () => {
	it("is ready when photos and every required detail are present", () => {
		const plan = planSubmissionReadiness(
			{
				media: Array.from({ length: 5 }, (_, position) => ({ position })),
				attributes: { material: "cotton" },
				variants: [{ attributes: { size: "M" } }],
			},
			category,
		);

		expect(plan.ready).toBe(true);
		expect(plan.checks.every((check) => check.complete)).toBe(true);
	});

	it("says exactly how many more photos are needed", () => {
		const plan = planSubmissionReadiness(
			{
				media: Array.from({ length: 3 }, (_, position) => ({ position })),
				attributes: { material: "cotton" },
				variants: [{ attributes: { size: "M" } }],
			},
			category,
		);

		expect(plan.ready).toBe(false);
		expect(plan.checks[0]).toMatchObject({ complete: false, detail: "Add 2 more photos" });
	});

	it("identifies missing product and per-option details", () => {
		const plan = planSubmissionReadiness(
			{
				media: Array.from({ length: 5 }, (_, position) => ({ position })),
				attributes: {},
				variants: [{ attributes: { size: "S" } }, { attributes: {} }],
			},
			category,
		);

		expect(plan.checks[1]).toMatchObject({
			complete: false,
			detail: "Add Material, Size for option 2",
		});
	});
});
