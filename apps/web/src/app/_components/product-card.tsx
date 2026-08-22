import Link from "next/link";
import type { PublicListingSummary } from "@/lib/preloved/types";
import { conditionLabel, formatPKR } from "@/lib/marketplace/planners";

export function ProductCard({ listing }: { readonly listing: PublicListingSummary }) {
	return (
		<article className="group min-w-0">
			<Link
				href={`/items/${listing.id}`}
				className="rounded-card focus-visible:ring-ring block focus-visible:ring-2 focus-visible:outline-none"
			>
				<div className="bg-surface rounded-card border-line relative aspect-[4/5] overflow-hidden border">
					{listing.cover_url ? (
						// The API resolves storage URLs; they are intentionally not constrained to one image host.
						// eslint-disable-next-line @next/next/no-img-element
						<img
							src={listing.cover_url}
							alt={listing.title}
							className="size-full object-cover transition-transform duration-[var(--tempo-settled)] ease-[var(--ease-out)] group-hover:scale-[1.025]"
						/>
					) : (
						<div className="from-accent-quiet to-surface text-accent flex size-full items-center justify-center bg-gradient-to-br text-4xl font-semibold">
							{listing.title.slice(0, 1).toUpperCase()}
						</div>
					)}
					<span className="bg-canvas/85 text-ink rounded-pill border-line absolute bottom-2 left-2 border px-2 py-1 text-[0.625rem] font-semibold tracking-[0.1em] uppercase backdrop-blur">
						{conditionLabel(listing.condition)}
					</span>
				</div>
				<div className="pt-3">
					<p className="text-ink-subtle truncate text-[0.6875rem] font-semibold tracking-[0.12em] uppercase">
						{listing.brand ?? listing.category_name_en}
					</p>
					<h3 className="text-ink mt-1 truncate text-sm font-medium">{listing.title}</h3>
					<div className="mt-2 flex items-end justify-between gap-2">
						<p className="text-ink font-semibold">{formatPKR(listing.price_pkr)}</p>
						<p className="text-ink-subtle truncate text-xs">{listing.city}</p>
					</div>
				</div>
			</Link>
		</article>
	);
}
