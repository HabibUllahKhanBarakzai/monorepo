import { listCities, listListingCategories } from "@/lib/preloved/client.server";
import { ListingForm } from "../_components/listing-form";

export default async function NewListingPage() {
	const [categories, cities] = await Promise.all([listListingCategories(), listCities()]);
	if (!categories.ok || !cities.ok) throw new Error("Could not prepare the listing form");
	return (
		<main>
			<h1 className="sr-only">Create a listing with the listing assistant</h1>
			<ListingForm categories={categories.data} cities={cities.data} />
		</main>
	);
}
