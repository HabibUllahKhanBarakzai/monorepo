import { describe, expect, it } from "vitest";
import { conditionLabel, formatPKR, planMarketplaceSearch } from "./planners";

describe("planMarketplaceSearch", () => {
	it("normalises valid catalogue filters", () => {
		expect(
			planMarketplaceSearch({
				q: "  yellow shirt ",
				category: " shirts ",
				city: " Lahore ",
				condition: "fair",
				min_price: "0500",
				max_price: "2500",
			}),
		).toEqual({
			filters: {
				q: "yellow shirt",
				category: "shirts",
				city: "Lahore",
				condition: "fair",
				minPrice: 500,
				maxPrice: 2500,
			},
			values: {
				q: "yellow shirt",
				category: "shirts",
				city: "Lahore",
				condition: "fair",
				minPrice: "500",
				maxPrice: "2500",
			},
		});
	});

	it("drops invalid condition and price input before calling the API", () => {
		const plan = planMarketplaceSearch({ condition: "not-good", min_price: "free", max_price: "-5" });
		expect(plan.filters).toEqual({});
		expect(plan.values.condition).toBe("");
	});
});

describe("marketplace labels", () => {
	it("formats condition and Pakistani rupees for people", () => {
		expect(conditionLabel("new_with_tags")).toBe("New with tags");
		expect(formatPKR(12500)).toBe("PKR 12,500");
	});
});
