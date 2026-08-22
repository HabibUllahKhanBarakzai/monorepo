import Link from "next/link";
import { MarketplaceShell } from "./_components/marketplace-shell";
import { ProductGrid } from "./_components/product-grid";
import { currentAccount } from "./signup/actions";
import { listListingCategories, listPublicListings } from "@/lib/preloved/client.server";
import { buttonVariants } from "@/ui/button";

export default async function HomePage() {
	const [account, listingResult, categoryResult] = await Promise.all([
		currentAccount(),
		listPublicListings(),
		listListingCategories(),
	]);
	const listings = listingResult.ok ? listingResult.data : [];
	const categories = categoryResult.ok ? categoryResult.data : [];
	const hero = listings.find((listing) => listing.cover_url);
	const sellHref = account?.seller ? "/listings/new" : account ? "/sell" : "/signup?next=sell";

	return (
		<MarketplaceShell account={account} categories={categories}>
			<main>
				<section className="border-line bg-sunken relative mx-auto grid min-h-[500px] max-w-[1440px] overflow-hidden border-x border-b lg:grid-cols-[0.9fr_1.1fr]">
					<div className="relative z-10 flex flex-col justify-center px-6 py-16 sm:px-10 lg:px-16">
						<p className="text-accent text-xs font-semibold tracking-[0.18em] uppercase">
							Your wardrobe has more to give
						</p>
						<h1 className="text-ink mt-5 max-w-xl text-4xl leading-[1.03] font-semibold tracking-[-0.045em] text-balance sm:text-5xl lg:text-6xl">
							Sell it simply. Find it preloved.
						</h1>
						<p className="text-ink-muted mt-6 max-w-lg text-base leading-7 text-balance">
							Give great fashion another life. Browse freely, or let our listing assistant turn a few words
							and photos into a polished listing.
						</p>
						<div className="mt-8">
							<Link href={sellHref} className={buttonVariants({ size: "lg" })}>
								Sell an item
							</Link>
						</div>
						<div className="text-ink-muted mt-10 flex flex-wrap gap-x-7 gap-y-3 text-xs">
							<span className="inline-flex items-center gap-2">
								<ShieldIcon />
								Protected payments
							</span>
							<span className="inline-flex items-center gap-2">
								<TruckIcon />
								Delivery across Pakistan
							</span>
						</div>
					</div>
					<div className="relative min-h-80 lg:min-h-full">
						{hero?.cover_url ? (
							<>
								{/* eslint-disable-next-line @next/next/no-img-element */}
								<img
									src={hero.cover_url}
									alt={hero.title}
									className="absolute inset-0 size-full object-cover"
								/>
								<div className="from-sunken absolute inset-0 bg-gradient-to-r via-transparent to-transparent" />
							</>
						) : (
							<div className="from-accent-quiet via-surface to-sunken absolute inset-0 bg-gradient-to-br" />
						)}
					</div>
				</section>

				<section className="mx-auto max-w-[1440px] px-4 py-16 sm:px-6 lg:px-8">
					<div className="mb-7 flex items-end justify-between">
						<div>
							<p className="text-accent text-xs font-semibold tracking-[0.16em] uppercase">
								Freshly approved
							</p>
							<h2 className="text-ink mt-2 text-2xl font-semibold tracking-[-0.025em]">
								Recommended for you
							</h2>
						</div>
						<Link href="/search" className="text-ink-muted hover:text-ink text-sm">
							View all →
						</Link>
					</div>
					{listingResult.ok ? <ProductGrid listings={listings.slice(0, 8)} /> : <CatalogueUnavailable />}
				</section>

				<section className="border-line bg-sunken border-y">
					<div className="mx-auto max-w-[1440px] px-4 py-14 sm:px-6 lg:px-8">
						<h2 className="text-ink text-xl font-semibold tracking-[-0.02em]">Shop by category</h2>
						<div className="mt-7 grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-6">
							{categories.slice(0, 6).map((category, index) => (
								<Link
									href={`/search?mode=filters&category=${encodeURIComponent(category.slug)}`}
									key={category.id}
									className="bg-surface hover:border-accent group rounded-card border-line border p-5 transition-colors"
								>
									<div className="text-accent bg-accent-quiet flex size-10 items-center justify-center rounded-full text-lg font-semibold">
										{index + 1}
									</div>
									<p className="text-ink mt-6 font-medium">{category.name_en}</p>
									<p className="text-ink-subtle mt-1 text-xs">Browse preloved</p>
								</Link>
							))}
						</div>
					</div>
				</section>

				<section className="mx-auto grid max-w-[1440px] gap-10 px-4 py-16 sm:px-6 md:grid-cols-2 lg:px-8">
					<div>
						<p className="text-ink text-lg font-semibold">Popular categories</p>
						<div className="mt-5 flex flex-wrap gap-2">
							{categories.slice(0, 12).map((category) => (
								<Link
									key={category.id}
									href={`/search?mode=filters&category=${encodeURIComponent(category.slug)}`}
									className="bg-surface text-ink-muted hover:text-ink rounded-pill border-line border px-3 py-2 text-xs"
								>
									{category.name_en}
								</Link>
							))}
						</div>
					</div>
					<div>
						<p className="text-ink text-lg font-semibold">Popular searches</p>
						<div className="mt-5 flex flex-wrap gap-2">
							{["Sapphire", "Khaadi", "yellow shirt", "formal wear", "handbags", "bridal"].map((query) => (
								<Link
									key={query}
									href={`/search?mode=ai&ai=${encodeURIComponent(query)}`}
									className="bg-surface text-ink-muted hover:text-ink rounded-pill border-line border px-3 py-2 text-xs"
								>
									{query}
								</Link>
							))}
						</div>
					</div>
				</section>
			</main>
		</MarketplaceShell>
	);
}

function CatalogueUnavailable() {
	return (
		<div className="bg-critical-quiet text-critical rounded-card border-critical/20 border px-5 py-8 text-center">
			The marketplace is temporarily unavailable. Please try again shortly.
		</div>
	);
}

function ShieldIcon() {
	return (
		<svg viewBox="0 0 24 24" className="size-4" fill="none" aria-hidden="true">
			<path
				d="M12 3 5 6v5c0 4.5 2.6 8 7 10 4.4-2 7-5.5 7-10V6l-7-3Z"
				stroke="currentColor"
				strokeWidth="1.7"
			/>
		</svg>
	);
}
function TruckIcon() {
	return (
		<svg viewBox="0 0 24 24" className="size-4" fill="none" aria-hidden="true">
			<path d="M3 6h11v11H3V6Zm11 4h4l3 3v4h-7v-7Z" stroke="currentColor" strokeWidth="1.7" />
			<circle cx="7" cy="18" r="2" stroke="currentColor" strokeWidth="1.7" />
			<circle cx="18" cy="18" r="2" stroke="currentColor" strokeWidth="1.7" />
		</svg>
	);
}
