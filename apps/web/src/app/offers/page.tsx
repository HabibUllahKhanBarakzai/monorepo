import { redirect } from "next/navigation";
import { MarketplaceShell } from "@/app/_components/marketplace-shell";
import { currentAccount } from "@/app/signup/actions";
import { listBuyerNegotiations, listListingCategories } from "@/lib/preloved/client.server";
import { readSessionToken } from "@/lib/preloved/session.server";
import { Callout } from "@/ui/callout";
import { OfferList } from "./_components/offer-list";

export default async function BuyerOffersPage() {
	const session = await readSessionToken();
	if (!session) redirect("/signup?next=browse");
	const [account, offersResult, categoriesResult] = await Promise.all([
		currentAccount(),
		listBuyerNegotiations(session),
		listListingCategories(),
	]);
	return (
		<MarketplaceShell account={account} categories={categoriesResult.ok ? categoriesResult.data : []}>
			<main className="mx-auto max-w-4xl px-5 py-10">
				<p className="text-accent font-mono text-xs tracking-[0.14em] uppercase">Buying</p>
				<h1 className="text-ink mt-2 text-3xl font-semibold tracking-[-0.04em]">My offers</h1>
				<p className="text-ink-muted mt-2">
					Review replies, counter safely, and check out at an accepted price.
				</p>
				{offersResult.ok ? (
					<OfferList items={offersResult.data} actor="buyer" />
				) : (
					<Callout tone="critical" className="mt-7">
						Offers could not be loaded. Try again in a moment.
					</Callout>
				)}
			</main>
		</MarketplaceShell>
	);
}
