import type { PublicListingSummary } from "@/lib/preloved/types";
import { ProductCard } from "./product-card";

export function ProductGrid({ listings }: { readonly listings: readonly PublicListingSummary[] }) {
	if (listings.length === 0) {
		return (
			<div className="bg-surface rounded-card border-line border border-dashed px-6 py-16 text-center">
				<p className="text-ink font-medium">No listings found</p>
				<p className="text-ink-muted mt-2 text-sm">
					Try widening the filters, or check back after new items are reviewed.
				</p>
			</div>
		);
	}
	return (
		<div className="grid grid-cols-2 gap-x-3 gap-y-8 md:grid-cols-3 md:gap-x-5 lg:grid-cols-4">
			{listings.map((listing) => (
				<ProductCard key={listing.id} listing={listing} />
			))}
		</div>
	);
}
