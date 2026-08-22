import crypto from "node:crypto";
import Link from "next/link";
import { notFound, redirect } from "next/navigation";
import {
	fetchBuyerNegotiation,
	fetchCODOption,
	fetchPublicListing,
	listCities,
} from "@/lib/preloved/client.server";
import { planAcceptedCheckout } from "@/lib/negotiation/planners";
import { readSessionToken } from "@/lib/preloved/session.server";
import { currentAccount } from "@/app/signup/actions";
import { Wordmark } from "@/ui/wordmark";
import { CheckoutForm } from "../_components/checkout-form";

export default async function CheckoutPage({
	params,
	searchParams,
}: {
	readonly params: Promise<{ listingId: string }>;
	readonly searchParams: Promise<{ negotiation?: string }>;
}) {
	const [{ listingId }, query, session] = await Promise.all([params, searchParams, readSessionToken()]);
	const [account, listingResult, citiesResult, negotiationResult] = await Promise.all([
		currentAccount(),
		fetchPublicListing(listingId),
		listCities(),
		query.negotiation && session ? fetchBuyerNegotiation(session, query.negotiation) : Promise.resolve(null),
	]);
	if (!account) redirect(`/signup?next=${encodeURIComponent(`checkout:${listingId}`)}`);
	if (!listingResult.ok) {
		if (listingResult.error.type === "http" && listingResult.error.statusCode === 404) notFound();
		return <CheckoutFailure />;
	}
	if (listingResult.data.seller.user_id === account.id) redirect(`/items/${listingId}`);
	const acceptedCheckout = negotiationResult?.ok
		? planAcceptedCheckout(negotiationResult.data, listingId)
		: null;
	if (query.negotiation && (!acceptedCheckout || acceptedCheckout.action === "refuse")) {
		return (
			<CheckoutFailure
				message="This accepted offer is no longer available. Open your offers to review its status."
				href="/offers"
			/>
		);
	}
	const acceptedOfferId = acceptedCheckout?.action === "use" ? acceptedCheckout.acceptedOfferId : undefined;
	const codResult = session ? await fetchCODOption(session, listingId, acceptedOfferId) : null;

	return (
		<div className="min-h-dvh bg-[radial-gradient(55%_25%_at_50%_0%,var(--accent-quiet),transparent_72%)] px-4 pb-16 sm:px-6">
			<header className="mx-auto flex max-w-6xl items-center justify-between py-6">
				<Wordmark />
				<span className="text-ink-subtle text-xs">Secure checkout</span>
			</header>
			<main className="mx-auto max-w-5xl">
				<Link href={`/items/${listingId}`} className="text-ink-muted hover:text-ink text-sm">
					← Back to item
				</Link>
				<div className="mt-6 mb-5">
					<p className="text-accent text-xs font-semibold tracking-[0.14em] uppercase">Protected purchase</p>
					<h1 className="text-ink mt-2 text-2xl font-semibold tracking-[-0.03em] sm:text-3xl">
						Complete your order
					</h1>
					<p className="text-ink-muted mt-2">
						The item becomes yours only after the provider confirms payment.
					</p>
				</div>
				<CheckoutForm
					listing={listingResult.data}
					cities={citiesResult.ok ? citiesResult.data : []}
					idempotencyKey={crypto.randomUUID()}
					phone={account.phone}
					acceptedOfferId={acceptedOfferId}
					itemPricePKR={acceptedCheckout?.action === "use" ? acceptedCheckout.amountPKR : undefined}
					codOption={codResult?.ok ? codResult.data : undefined}
				/>
			</main>
		</div>
	);
}

function CheckoutFailure({
	message = "Try opening the item again.",
	href = "/search",
}: {
	readonly message?: string;
	readonly href?: string;
}) {
	return (
		<main className="mx-auto max-w-xl px-5 py-24 text-center">
			<h1 className="text-ink text-xl font-semibold">Checkout could not be loaded</h1>
			<p className="text-ink-muted mt-2">{message}</p>
			<Link href={href} className="text-accent mt-5 inline-block">
				{href === "/offers" ? "Return to offers" : "Return to marketplace"}
			</Link>
		</main>
	);
}
