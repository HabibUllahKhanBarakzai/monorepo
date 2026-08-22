import Link from "next/link";
import { notFound, redirect } from "next/navigation";
import { fetchOrder, fetchPublicListing } from "@/lib/preloved/client.server";
import { formatPaisa } from "@/lib/checkout/planners";
import { readSessionToken } from "@/lib/preloved/session.server";
import { Wordmark } from "@/ui/wordmark";
import { buttonVariants } from "@/ui/button";

export default async function CheckoutReturnPage({
	searchParams,
}: {
	readonly searchParams: Promise<{ order?: string }>;
}) {
	const orderId = (await searchParams).order;
	if (!orderId) notFound();
	const sessionToken = await readSessionToken();
	if (!sessionToken) redirect("/signup");
	const result = await fetchOrder(sessionToken, orderId);
	if (!result.ok) {
		if (result.error.type === "http" && result.error.statusCode === 404) notFound();
		return <ReturnFailure />;
	}
	const order = result.data;
	const listingResult = await fetchPublicListing(order.listing_id);
	const title = order.item_title || (listingResult.ok ? listingResult.data.title : "Your item");
	const confirmed = order.status === "paid" || order.status === "cod_confirmed";
	const isCOD = order.payment_method === "cod" && order.cod;

	return (
		<div className="min-h-dvh px-5 pb-16">
			<header className="mx-auto max-w-5xl py-6">
				<Wordmark />
			</header>
			<main className="rounded-card border-line bg-surface shadow-raised mx-auto mt-12 max-w-xl border p-7 text-center sm:p-10">
				<div
					className={
						confirmed
							? "bg-positive-quiet text-positive mx-auto grid size-14 place-items-center rounded-full text-2xl"
							: "bg-caution-quiet text-caution mx-auto grid size-14 place-items-center rounded-full text-2xl"
					}
				>
					{confirmed ? "✓" : "…"}
				</div>
				<p className="text-accent mt-5 text-xs font-semibold tracking-[0.14em] uppercase">
					Order {order.id.slice(0, 8).toUpperCase()}
				</p>
				<h1 className="text-ink mt-2 text-2xl font-semibold tracking-[-0.03em]">
					{confirmed ? "Your order is confirmed" : "Payment is not confirmed"}
				</h1>
				<p className="text-ink-muted mx-auto mt-3 max-w-md leading-6">
					{confirmed
						? isCOD
							? `${title} is reserved for you. Shipping is paid; pay ${formatPaisa(isCOD.amount_due_paisa)} to the courier at delivery.`
							: `${title} is now reserved for you. Your payment stays protected until delivery and the inspection window.`
						: "The provider has not confirmed payment, so the order remains unpaid and the seller will not be asked to ship."}
				</p>
				<div className="border-line bg-sunken rounded-control mt-6 border p-4 text-left text-sm">
					<div className="flex justify-between">
						<span className="text-ink-muted">Payment status</span>
						<strong className={confirmed ? "text-positive" : "text-caution"}>
							{isCOD ? "Shipping paid · COD confirmed" : confirmed ? "Paid" : "Not paid"}
						</strong>
					</div>
					<div className="border-line mt-3 flex justify-between border-t pt-3">
						<span className="text-ink-muted">{isCOD ? "Due at delivery" : "Total"}</span>
						<strong>{formatPaisa(isCOD ? isCOD.amount_due_paisa : order.total_paisa)}</strong>
					</div>
				</div>
				<div className="mt-6 grid gap-2">
					<Link
						href={confirmed ? `/purchases/${order.id}` : `/items/${order.listing_id}`}
						className={buttonVariants({ size: "lg", block: true })}
					>
						{confirmed ? "View my order" : "Return to item"}
					</Link>
					<Link href="/search" className={buttonVariants({ variant: "ghost", block: true })}>
						Browse marketplace
					</Link>
				</div>
			</main>
		</div>
	);
}

function ReturnFailure() {
	return (
		<main className="mx-auto max-w-xl px-5 py-24 text-center">
			<h1 className="text-ink text-xl font-semibold">Order status could not be loaded</h1>
			<p className="text-ink-muted mt-2">
				Your provider receipt remains the source of truth. Try again in a moment.
			</p>
		</main>
	);
}
