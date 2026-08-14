import { notFound, redirect } from "next/navigation";
import { fetchOwnedListing, listCities, listListingCategories } from "@/lib/preloved/client.server";
import { readSessionToken } from "@/lib/preloved/session.server";
import { ACTIONS_BY_STATUS, STATUS_LABELS } from "@/lib/listing/registry";
import { Button } from "@/ui/button";
import { Callout } from "@/ui/callout";
import { transitionListing } from "../../actions";
import { ListingForm } from "../../_components/listing-form";

export default async function EditListingPage({
	params,
	searchParams,
}: {
	readonly params: Promise<{ id: string }>;
	readonly searchParams: Promise<{ saved?: string; action_error?: string }>;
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
	return (
		<main className="p-5 lg:p-8">
			<div className="mx-auto max-w-3xl">
				<header className="border-line mb-8 flex flex-col gap-4 border-b pb-6 sm:flex-row sm:items-end sm:justify-between">
					<div>
						<p className="text-ink-subtle font-mono text-[0.75rem] tracking-[0.12em] uppercase">
							{STATUS_LABELS[listing.data.status]}
						</p>
						<h1 className="text-ink mt-1 text-2xl font-semibold tracking-[-0.025em]">Edit listing</h1>
						<p className="text-ink-muted mt-2">
							Version {listing.data.version} · changes are private until review.
						</p>
					</div>
					{actions.length ? (
						<div className="flex flex-wrap gap-2">
							{actions.map((action) => (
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
							))}
						</div>
					) : null}
				</header>
				{query.saved ? (
					<Callout tone="positive" className="mb-6">
						Draft saved.
					</Callout>
				) : null}
				{query.action_error ? (
					<Callout tone="critical" className="mb-6">
						That status change could not be applied. Check the listing requirements and try again.
					</Callout>
				) : null}
				<ListingForm categories={categories.data} cities={cities.data} listing={listing.data} />
			</div>
		</main>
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
