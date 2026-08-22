import Link from "next/link";
import { notFound } from "next/navigation";
import { fetchPublicSeller } from "@/lib/preloved/client.server";

export default async function SellerProfilePage({
	params,
}: {
	readonly params: Promise<{ handle: string }>;
}) {
	const { handle } = await params;
	const result = await fetchPublicSeller(handle);
	if (!result.ok) {
		if (result.error.type === "http" && result.error.statusCode === 404) notFound();
		throw new Error("Could not load seller profile");
	}
	const seller = result.data;
	const name = seller.storefront_name || `@${seller.handle}`;
	return (
		<main className="mx-auto max-w-4xl px-5 py-10">
			<Link href="/search" className="text-ink-muted text-sm">
				← Marketplace
			</Link>
			<header className="border-line bg-surface rounded-card mt-6 border p-6">
				<p className="text-accent text-xs font-semibold tracking-wide uppercase">Verified seller profile</p>
				<h1 className="text-ink mt-2 text-3xl font-semibold">{name}</h1>
				<p className="text-ink-muted mt-2">
					@{seller.handle} · {seller.city.replaceAll("_", " ")} · member since{" "}
					{new Date(seller.joined_at).getFullYear()}
				</p>
				{seller.storefront_bio ? <p className="text-ink mt-4">{seller.storefront_bio}</p> : null}
				<div className="mt-6 grid gap-3 sm:grid-cols-3">
					<Metric label="Items sold" value={String(seller.reputation.items_sold)} />
					<Metric
						label="Rating"
						value={
							seller.reputation.review_count ? `${seller.reputation.average_rating.toFixed(1)} / 5` : "New"
						}
					/>
					<Metric label="Verified reviews" value={String(seller.reputation.review_count)} />
				</div>
			</header>
			<section className="mt-8">
				<h2 className="text-ink text-xl font-semibold">Verified purchase reviews</h2>
				<div className="mt-4 grid gap-4">
					{seller.reviews.length === 0 ? (
						<div className="border-line bg-surface rounded-card text-ink-muted border p-8 text-center text-sm">
							No reviews yet.
						</div>
					) : (
						seller.reviews.map((review) => (
							<article key={review.id} className="border-line bg-surface rounded-card border p-5">
								<div className="flex items-start justify-between gap-4">
									<div>
										<p className="text-accent" aria-label={`${review.rating} out of 5 stars`}>
											{"★".repeat(review.rating)}
											{"☆".repeat(5 - review.rating)}
										</p>
										<strong className="text-ink mt-2 block text-sm">{review.item_title}</strong>
									</div>
									<time className="text-ink-muted text-xs">
										{new Date(review.created_at).toLocaleDateString("en-PK")}
									</time>
								</div>
								{review.comment ? <p className="text-ink mt-4 text-sm leading-6">{review.comment}</p> : null}
								<p className="text-ink-muted mt-3 text-xs">
									{review.reviewer_handle ? `@${review.reviewer_handle}` : "Anonymous verified buyer"}
								</p>
							</article>
						))
					)}
				</div>
			</section>
		</main>
	);
}

function Metric({ label, value }: { readonly label: string; readonly value: string }) {
	return (
		<div className="bg-sunken rounded-lg p-4">
			<p className="text-ink-muted text-xs tracking-wide uppercase">{label}</p>
			<strong className="text-ink mt-2 block text-lg">{value}</strong>
		</div>
	);
}
