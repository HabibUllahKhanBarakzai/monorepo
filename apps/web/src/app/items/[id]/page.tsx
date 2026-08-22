import Link from "next/link";
import { notFound } from "next/navigation";
import { MarketplaceShell } from "../../_components/marketplace-shell";
import { MakeOfferForm } from "../../offers/_components/make-offer-form";
import { currentAccount } from "../../signup/actions";
import { fetchPublicListing, listListingCategories } from "@/lib/preloved/client.server";
import { conditionLabel, formatPKR } from "@/lib/marketplace/planners";
import { buttonVariants } from "@/ui/button";
import { cn } from "@/lib/cn";

interface ItemPageProps {
	readonly params: Promise<{ id: string }>;
}

export default async function ItemPage({ params }: ItemPageProps) {
	const { id } = await params;
	const [account, categoryResult, listingResult] = await Promise.all([
		currentAccount(),
		listListingCategories(),
		fetchPublicListing(id),
	]);
	if (!listingResult.ok) {
		if (listingResult.error.type === "http" && listingResult.error.statusCode === 404) notFound();
		return (
			<MarketplaceShell account={account} categories={categoryResult.ok ? categoryResult.data : []}>
				<main className="mx-auto max-w-3xl px-4 py-24 text-center">
					<h1 className="text-ink text-2xl font-semibold">This item could not be loaded</h1>
					<p className="text-ink-muted mt-3">Please try again in a moment.</p>
				</main>
			</MarketplaceShell>
		);
	}
	const listing = listingResult.data;
	const categories = categoryResult.ok ? categoryResult.data : [];
	const sellerName = listing.seller.storefront_name || `@${listing.seller.handle}`;
	const isOwner = account?.id === listing.seller.user_id;

	return (
		<MarketplaceShell account={account} categories={categories}>
			<main className="mx-auto max-w-[1440px] px-4 py-8 sm:px-6 lg:px-8">
				<Link href="/search" className="text-ink-muted hover:text-ink text-sm">
					← Back to marketplace
				</Link>
				<div className="mt-6 grid gap-10 lg:grid-cols-[minmax(0,1.25fr)_minmax(340px,0.75fr)]">
					<section aria-label="Item photos" className="min-w-0">
						{listing.media.length > 0 ? (
							<div className="grid snap-x snap-mandatory auto-cols-[88%] grid-flow-col gap-3 overflow-x-auto sm:auto-cols-[48%] lg:grid-flow-row lg:grid-cols-2 lg:overflow-visible">
								{listing.media.map((medium, index) => (
									<div
										key={medium.id}
										className={cn(
											"bg-surface rounded-card border-line relative aspect-[4/5] snap-start overflow-hidden border",
											index === 0 && listing.media.length % 2 === 1 ? "lg:col-span-2 lg:aspect-[8/5]" : "",
										)}
									>
										{/* eslint-disable-next-line @next/next/no-img-element */}
										<img
											src={medium.url}
											alt={medium.alt_text || `${listing.title}, photo ${index + 1}`}
											className="size-full object-cover"
										/>
									</div>
								))}
							</div>
						) : (
							<div className="from-accent-quiet to-surface text-accent rounded-card border-line flex aspect-[4/3] items-center justify-center border bg-gradient-to-br text-6xl font-semibold">
								{listing.title.slice(0, 1).toUpperCase()}
							</div>
						)}
					</section>

					<aside className="lg:sticky lg:top-32 lg:self-start">
						<p className="text-accent text-xs font-semibold tracking-[0.15em] uppercase">
							{attributeText(listing.attributes.brand) || listing.category_name_en} ·{" "}
							{conditionLabel(listing.condition)}
						</p>
						<h1 className="text-ink mt-3 text-3xl font-semibold tracking-[-0.035em] text-balance">
							{listing.title}
						</h1>
						<p className="text-ink mt-5 text-2xl font-semibold">{formatPKR(listing.price_pkr)}</p>
						<dl className="text-ink-muted rounded-card border-line bg-line mt-6 grid grid-cols-2 gap-px overflow-hidden border text-sm">
							<Fact label="Condition" value={conditionLabel(listing.condition)} />
							<Fact label="City" value={humanise(listing.city)} />
							<Fact label="Category" value={listing.category_name_en} />
							<Fact
								label="Pieces"
								value={
									attributeText(listing.attributes.pieces) || (listing.kind === "bundle" ? "Bundle" : "1")
								}
							/>
						</dl>
						<div className="border-line mt-8 border-t pt-7">
							<h2 className="text-ink font-semibold">About this item</h2>
							<p className="text-ink-muted mt-3 leading-6 whitespace-pre-line">{listing.description}</p>
							{listing.flaws ? (
								<div className="bg-caution-quiet text-caution rounded-control mt-4 px-4 py-3 text-sm">
									<span className="font-semibold">Seller disclosed: </span>
									{listing.flaws}
								</div>
							) : null}
						</div>
						{Object.entries(listing.attributes).length > 0 ? (
							<div className="border-line mt-7 border-t pt-7">
								<h2 className="text-ink font-semibold">Details</h2>
								<dl className="mt-4 grid grid-cols-2 gap-x-5 gap-y-4">
									{Object.entries(listing.attributes).map(([key, value]) => (
										<div key={key}>
											<dt className="text-ink-subtle text-xs capitalize">{humanise(key)}</dt>
											<dd className="text-ink mt-1 text-sm">{attributeText(value)}</dd>
										</div>
									))}
								</dl>
							</div>
						) : null}
						<Link
							href={`/sellers/${listing.seller.handle}`}
							className="bg-surface rounded-card border-line hover:border-accent mt-8 block border p-5 transition-colors"
						>
							<p className="text-ink-subtle text-xs tracking-[0.12em] uppercase">Sold by</p>
							<div className="mt-3 flex items-center gap-3">
								<div className="bg-accent-quiet text-accent flex size-10 items-center justify-center rounded-full font-semibold">
									{sellerName.slice(0, 1).toUpperCase()}
								</div>
								<div>
									<p className="text-ink font-medium">{sellerName}</p>
									<p className="text-ink-subtle text-xs">
										Member since {new Date(listing.seller.joined_at).getFullYear()}
									</p>
									<p className="text-ink-subtle mt-1 text-xs">
										{listing.seller.reputation.review_count
											? `${listing.seller.reputation.average_rating.toFixed(1)} ★ · ${listing.seller.reputation.review_count} reviews`
											: "New seller"}{" "}
										· {listing.seller.reputation.items_sold} sold
									</p>
								</div>
							</div>
						</Link>
						<div className="mt-5 grid gap-3">
							{isOwner ? (
								<Link
									href={`/listings/${listing.id}/edit`}
									className={buttonVariants({ size: "lg", block: true })}
								>
									Manage your listing
								</Link>
							) : account ? (
								<Link
									href={`/checkout/${listing.id}`}
									className={buttonVariants({ size: "lg", block: true })}
								>
									Buy now
								</Link>
							) : (
								<Link
									href={`/signup?next=${encodeURIComponent(`checkout:${listing.id}`)}`}
									className={buttonVariants({ size: "lg", block: true })}
								>
									Sign in to buy
								</Link>
							)}
						</div>
						{!isOwner && account ? (
							<MakeOfferForm listingId={listing.id} listPricePKR={listing.price_pkr} />
						) : !isOwner ? (
							<Link
								href={`/signup?next=${encodeURIComponent(`offer:${listing.id}`)}`}
								className={buttonVariants({
									variant: "secondary",
									size: "lg",
									block: true,
									className: "mt-3",
								})}
							>
								Sign in to make an offer
							</Link>
						) : null}
						<p className="text-ink-subtle mt-5 flex items-start gap-2 text-xs leading-5">
							<ShieldIcon />
							Your payment will be held securely until delivery is confirmed.
						</p>
					</aside>
				</div>
			</main>
		</MarketplaceShell>
	);
}

function Fact({ label, value }: { readonly label: string; readonly value: string }) {
	return (
		<div className="bg-surface p-4">
			<dt className="text-ink-subtle text-xs">{label}</dt>
			<dd className="text-ink mt-1 font-medium">{value}</dd>
		</div>
	);
}
function humanise(value: string): string {
	return value
		.replaceAll("_", " ")
		.replaceAll("-", " ")
		.replace(/\b\w/g, (letter) => letter.toUpperCase());
}
function attributeText(value: unknown): string {
	if (typeof value === "string") return value;
	if (typeof value === "number") return String(value);
	if (Array.isArray(value)) return value.map(attributeText).filter(Boolean).join(", ");
	return "";
}
function ShieldIcon() {
	return (
		<svg viewBox="0 0 24 24" className="mt-0.5 size-4 shrink-0" fill="none" aria-hidden="true">
			<path
				d="M12 3 5 6v5c0 4.5 2.6 8 7 10 4.4-2 7-5.5 7-10V6l-7-3Z"
				stroke="currentColor"
				strokeWidth="1.7"
			/>
		</svg>
	);
}
