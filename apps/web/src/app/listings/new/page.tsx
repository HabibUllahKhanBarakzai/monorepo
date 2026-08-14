import { listCities, listListingCategories } from "@/lib/preloved/client.server";
import { ListingForm } from "../_components/listing-form";

export default async function NewListingPage() {
	const [categories, cities] = await Promise.all([listListingCategories(), listCities()]);
	if (!categories.ok || !cities.ok) throw new Error("Could not prepare the listing form");
	return (
		<main className="p-5 lg:p-8">
			<div className="mx-auto max-w-3xl">
				<header className="mb-8">
					<p className="text-ink-subtle font-mono text-[0.75rem] tracking-[0.12em] uppercase">New draft</p>
					<h1 className="text-ink mt-1 text-2xl font-semibold tracking-[-0.025em]">What are you selling?</h1>
					<p className="text-ink-muted mt-2">Save a draft now. Add anything missing before you publish.</p>
				</header>
				<ListingForm categories={categories.data} cities={cities.data} />
			</div>
		</main>
	);
}
