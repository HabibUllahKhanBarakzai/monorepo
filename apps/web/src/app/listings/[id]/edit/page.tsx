import Link from "next/link";
import { notFound, redirect } from "next/navigation";
import { fetchOwnedListing, listCities, listListingCategories } from "@/lib/preloved/client.server";
import { readSessionToken } from "@/lib/preloved/session.server";
import { ACTIONS_BY_STATUS, STATUS_LABELS } from "@/lib/listing/registry";
import { planSubmissionReadiness } from "@/lib/listing/submission";
import { Button, buttonVariants } from "@/ui/button";
import { Callout } from "@/ui/callout";
import { transitionListing } from "../../actions";
import { ListingForm } from "../../_components/listing-form";
import { SubmitForReview } from "../../_components/submit-for-review";

export default async function EditListingPage({
	params,
	searchParams,
}: {
	readonly params: Promise<{ id: string }>;
	readonly searchParams: Promise<{ saved?: string; submitted?: string; action_error?: string }>;
}) {
	const [{ id }, query, session] = await Promise.all([params, searchParams, readSessionToken()]);
	if (!session) redirect("/signup?next=listings");
	const [listing, categories, cities] = await Promise.all([
		fetchOwnedListing(session, id),
		listListingCategories(),
		listCities(),
	]);
	if (!listing.ok) {
		if (listing.error.statusCode === 404) notFound();
		throw new Error("Could not load listing");
	}
	if (!categories.ok || !cities.ok) throw new Error("Could not prepare listing form");
	const actions = ACTIONS_BY_STATUS[listing.data.status];
	const category = categories.data.find((item) => item.id === listing.data.category_id);
	if (!category) throw new Error("Could not find listing category");
	const submissionReadiness = planSubmissionReadiness(listing.data, category);
	const inReview = listing.data.status === "pending_moderation";
	return (
		<main className="p-5 lg:p-8">
			<div className="mx-auto max-w-3xl">
				<header className="border-line mb-8 flex flex-col gap-4 border-b pb-6 sm:flex-row sm:items-end sm:justify-between">
					<div>
						<p className="text-ink-subtle font-mono text-[0.75rem] tracking-[0.12em] uppercase">
							{STATUS_LABELS[listing.data.status]}
						</p>
						<h1 className="text-ink mt-1 text-2xl font-semibold tracking-[-0.025em]">
							{inReview ? "Listing review" : "Edit listing"}
						</h1>
						<p className="text-ink-muted mt-2">
							{inReview
								? "Your listing is private while the Preloved team reviews it."
								: `Version ${listing.data.version} · changes are private until review.`}
						</p>
					</div>
					{actions.length ? (
						<div className="flex flex-wrap gap-2">
							{actions.map((action) =>
								action === "submit" ? (
									<SubmitForReview
										key={action}
										listingId={id}
										readiness={submissionReadiness}
										isResubmission={listing.data.status === "rejected"}
									/>
								) : (
									<form key={action} action={transitionListing}>
										<input type="hidden" name="listing_id" value={id} />
										<input type="hidden" name="action" value={action} />
										<Button
											type="submit"
											variant={action === "archive" || action === "mark_sold" ? "danger" : "secondary"}
											size="sm"
										>
											{actionLabel(action)}
										</Button>
									</form>
								),
							)}
						</div>
					) : null}
				</header>
				{query.saved ? (
					<Callout tone="positive" className="mb-6">
						Draft saved.
					</Callout>
				) : null}
				{query.submitted ? (
					<Callout tone="positive" className="mb-6">
						Submitted for review. We will keep it private until the review is complete.
					</Callout>
				) : null}
				{query.action_error ? (
					<Callout tone="critical" className="mb-6">
						{query.action_error === "requirements"
							? "This listing is missing something required for review. Check the details and photos, save, and try again."
							: "That action is no longer available for this listing. Refresh and check its current status."}
					</Callout>
				) : null}
				{listing.data.status === "rejected" ? (
					<Callout tone="caution" className="mb-6">
						<div>
							<p className="font-medium">Changes requested</p>
							<p className="mt-1">
								{listing.data.moderation_note ??
									"Review the listing details, make the requested changes, and resubmit when it is ready."}
							</p>
						</div>
					</Callout>
				) : null}
				{inReview ? (
					<InReviewPanel title={listing.data.title} />
				) : (
					<ListingForm categories={categories.data} cities={cities.data} listing={listing.data} />
				)}
			</div>
		</main>
	);
}

function InReviewPanel({ title }: { readonly title: string }) {
	return (
		<section className="border-line rounded-card bg-surface shadow-raised border p-6 sm:p-8">
			<div
				className="bg-accent-quiet text-accent rounded-pill flex size-11 items-center justify-center text-lg"
				aria-hidden="true"
			>
				✓
			</div>
			<h2 className="text-ink mt-5 text-xl font-semibold tracking-[-0.02em]">Your listing is in review</h2>
			<p className="text-ink-muted mt-2 max-w-xl text-sm leading-6">
				We received “{title}”. It is not visible to buyers yet. When the review is complete, its status will
				change to Live or Needs changes.
			</p>
			<div className="border-line mt-6 flex flex-col gap-3 border-t pt-5 sm:flex-row sm:items-center sm:justify-between">
				<p className="text-ink-subtle text-[0.8125rem]">
					You cannot edit this listing while it is being reviewed.
				</p>
				<Link href="/listings" className={buttonVariants({ variant: "secondary", size: "sm" })}>
					Back to listings
				</Link>
			</div>
		</section>
	);
}

function actionLabel(action: string) {
	return (
		(
			{
				submit: "Submit for review",
				pause: "Pause",
				resume: "Resubmit",
				mark_sold: "Mark sold",
				archive: "Archive",
			} as Record<string, string>
		)[action] ?? action
	);
}
