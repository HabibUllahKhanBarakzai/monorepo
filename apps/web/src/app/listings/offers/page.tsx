import { redirect } from "next/navigation";
import { OfferList } from "@/app/offers/_components/offer-list";
import { listSellerNegotiations } from "@/lib/preloved/client.server";
import { readSessionToken } from "@/lib/preloved/session.server";
import { Callout } from "@/ui/callout";

export default async function SellerOffersPage() {
	const session = await readSessionToken();
	if (!session) redirect("/signup?next=listings%2Foffers");
	const result = await listSellerNegotiations(session);
	return (
		<main className="mx-auto max-w-5xl px-5 py-10 lg:px-8">
			<p className="text-accent font-mono text-xs tracking-[0.14em] uppercase">Seller workspace</p>
			<h1 className="text-ink mt-2 text-3xl font-semibold tracking-[-0.04em]">Offers</h1>
			<p className="text-ink-muted mt-2">Accept, decline, or counter buyer offers on your published items.</p>
			{result.ok ? (
				<OfferList items={result.data} actor="seller" />
			) : (
				<Callout tone="critical" className="mt-7">
					Offers could not be loaded. Try again in a moment.
				</Callout>
			)}
		</main>
	);
}
