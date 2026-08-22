import { notFound, redirect } from "next/navigation";
import { MarketplaceShell } from "@/app/_components/marketplace-shell";
import { currentAccount } from "@/app/signup/actions";
import { fetchBuyerNegotiation, listListingCategories } from "@/lib/preloved/client.server";
import { readSessionToken } from "@/lib/preloved/session.server";
import { Callout } from "@/ui/callout";
import { OfferConversation } from "../_components/offer-conversation";
import { buyerOfferAction } from "../actions";

export default async function BuyerOfferPage({
	params,
	searchParams,
}: {
	readonly params: Promise<{ id: string }>;
	readonly searchParams: Promise<{ error?: string; saved?: string }>;
}) {
	const [{ id }, query, session] = await Promise.all([params, searchParams, readSessionToken()]);
	if (!session) redirect("/signup?next=browse");
	const [account, offerResult, categoriesResult] = await Promise.all([
		currentAccount(),
		fetchBuyerNegotiation(session, id),
		listListingCategories(),
	]);
	if (!offerResult.ok) {
		if (offerResult.error.type === "http" && offerResult.error.statusCode === 404) notFound();
		return (
			<MarketplaceShell account={account} categories={categoriesResult.ok ? categoriesResult.data : []}>
				<main className="mx-auto max-w-4xl px-5 py-16">
					<Callout tone="critical">This offer conversation could not be loaded.</Callout>
				</main>
			</MarketplaceShell>
		);
	}
	return (
		<MarketplaceShell account={account} categories={categoriesResult.ok ? categoriesResult.data : []}>
			<OfferConversation
				thread={offerResult.data}
				actor="buyer"
				action={buyerOfferAction}
				error={query.error}
				saved={query.saved === "1"}
			/>
		</MarketplaceShell>
	);
}
