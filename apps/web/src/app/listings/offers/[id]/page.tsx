import { notFound, redirect } from "next/navigation";
import { OfferConversation } from "@/app/offers/_components/offer-conversation";
import { sellerOfferAction } from "@/app/offers/actions";
import { fetchSellerNegotiation } from "@/lib/preloved/client.server";
import { readSessionToken } from "@/lib/preloved/session.server";
import { Callout } from "@/ui/callout";

export default async function SellerOfferPage({
	params,
	searchParams,
}: {
	readonly params: Promise<{ id: string }>;
	readonly searchParams: Promise<{ error?: string; saved?: string }>;
}) {
	const [{ id }, query, session] = await Promise.all([params, searchParams, readSessionToken()]);
	if (!session) redirect("/signup?next=listings%2Foffers");
	const result = await fetchSellerNegotiation(session, id);
	if (!result.ok) {
		if (result.error.type === "http" && result.error.statusCode === 404) notFound();
		return (
			<main className="mx-auto max-w-5xl px-5 py-10 lg:px-8">
				<Callout tone="critical">This offer conversation could not be loaded.</Callout>
			</main>
		);
	}
	return (
		<OfferConversation
			thread={result.data}
			actor="seller"
			action={sellerOfferAction}
			error={query.error}
			saved={query.saved === "1"}
		/>
	);
}
