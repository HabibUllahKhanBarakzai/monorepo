import Link from "next/link";
import { notFound, redirect } from "next/navigation";
import { OrderStatus } from "@/app/_components/order-status";
import { buyerOrderAction } from "@/app/order-actions";
import { formatPaisa } from "@/lib/checkout/planners";
import { ORDER_STATUS, orderNumber } from "@/lib/order/registry";
import { fetchOrder } from "@/lib/preloved/client.server";
import { readSessionToken } from "@/lib/preloved/session.server";
import { Button } from "@/ui/button";
import { ReviewForm } from "./review-form";

export default async function PurchaseDetailPage({
	params,
	searchParams,
}: {
	readonly params: Promise<{ id: string }>;
	readonly searchParams: Promise<{ error?: string; saved?: string }>;
}) {
	const { id } = await params;
	const query = await searchParams;
	const session = await readSessionToken();
	if (!session) redirect("/signup?next=purchases");
	const result = await fetchOrder(session, id);
	if (!result.ok) {
		if (result.error.type === "http" && result.error.statusCode === 404) notFound();
		throw new Error("Could not load order");
	}
	const order = result.data;
	return (
		<main className="mx-auto max-w-5xl px-5 py-10">
			<Link href="/purchases" className="text-ink-muted text-sm">
				← My purchases
			</Link>
			<div className="mt-6 flex flex-wrap items-start justify-between gap-3">
				<div>
					<p className="text-accent font-mono text-xs tracking-[0.12em] uppercase">{orderNumber(order.id)}</p>
					<h1 className="text-ink mt-2 text-3xl font-semibold tracking-[-0.04em]">{order.item_title}</h1>
					<p className="text-ink-muted mt-1">{order.variant_name}</p>
				</div>
				<OrderStatus status={order.status} />
			</div>
			{query.error ? <Notice tone="error">{query.error}</Notice> : null}
			{query.saved ? <Notice>Order updated.</Notice> : null}
			<div className="mt-8 grid gap-5 lg:grid-cols-[1.35fr_.65fr]">
				<div className="space-y-5">
					{order.cod ? (
						<section className="border-accent/30 bg-accent-quiet rounded-card border p-6">
							<h2 className="text-accent font-semibold">Cash on delivery</h2>
							<dl className="mt-4 grid gap-3 text-sm">
								<Row label="Shipping paid" value={formatPaisa(order.cod.advance_paisa)} />
								<Row label="Due to courier" value={formatPaisa(order.cod.amount_due_paisa)} />
								<Row label="Status" value={order.cod.status.replaceAll("_", " ")} />
								{order.cod.return_reason ? (
									<Row label="Return reason" value={order.cod.return_reason} />
								) : null}
							</dl>
						</section>
					) : null}
					<section className="border-line bg-surface rounded-card border p-6">
						<h2 className="text-ink font-semibold">Order progress</h2>
						<div className="mt-5 space-y-4">
							{order.events.map((event, index) => (
								<div key={`${event.created_at}-${index}`} className="flex gap-3">
									<span className="bg-accent mt-1 size-2 rounded-full" />
									<div>
										<strong className="text-ink text-sm">{ORDER_STATUS[event.to].label}</strong>
										<p className="text-ink-muted mt-0.5 text-xs">
											{new Date(event.created_at).toLocaleString("en-PK")}
										</p>
									</div>
								</div>
							))}
						</div>
					</section>
					{order.fulfilment ? (
						<section className="border-line bg-surface rounded-card border p-6">
							<h2 className="text-ink font-semibold">Delivery</h2>
							<dl className="mt-4 grid gap-3 text-sm">
								<Row label="Handover" value={order.fulfilment.method.replaceAll("_", " ")} />
								{order.fulfilment.tracking_number ? (
									<Row
										label="Tracking"
										value={`${order.fulfilment.carrier ?? "Carrier"} · ${order.fulfilment.tracking_number}`}
									/>
								) : null}
								{order.status === "in_transit" || order.status === "delivered" ? (
									<Row label="Delivery code" value={order.fulfilment.delivery_code ?? "—"} />
								) : null}
								{order.fulfilment.inspection_expires_at ? (
									<Row
										label="Protected until"
										value={new Date(order.fulfilment.inspection_expires_at).toLocaleString("en-PK")}
									/>
								) : null}
							</dl>
						</section>
					) : null}
					{order.status === "delivered" ? <BuyerDecision orderId={order.id} /> : null}
					{order.dispute ? (
						<section className="border-critical/30 bg-critical-quiet rounded-card border p-6">
							<h2 className="text-critical font-semibold">Protected dispute</h2>
							<p className="text-ink mt-3 text-sm">{order.dispute.explanation}</p>
							<p className="text-ink-muted mt-2 text-xs">
								Status: {order.dispute.status.replaceAll("_", " ")}
							</p>
							{order.status === "disputed" ? (
								<form action={buyerOrderAction} className="mt-4">
									<input type="hidden" name="order_id" value={order.id} />
									<input type="hidden" name="action" value="withdraw_dispute" />
									<Button variant="secondary" type="submit">
										Withdraw dispute
									</Button>
								</form>
							) : null}
						</section>
					) : null}
					{order.refund ? (
						<section className="border-accent/30 bg-accent-quiet rounded-card border p-6">
							<h2 className="text-accent font-semibold">Refund</h2>
							<dl className="mt-4 grid gap-3 text-sm">
								<Row label="Amount" value={formatPaisa(order.refund.amount_paisa)} />
								<Row label="Status" value={order.refund.status.replaceAll("_", " ")} />
								{order.refund.manual_reference ? (
									<Row label="Reference" value={order.refund.manual_reference} />
								) : null}
							</dl>
							{order.refund.status === "pending" || order.refund.status === "failed" ? (
								<p className="text-ink-muted mt-4 text-xs">
									Operations will update this record after the manual transfer is completed.
								</p>
							) : null}
						</section>
					) : null}
					{order.can_review ? <ReviewForm orderId={order.id} /> : null}
					{order.review ? (
						<section className="border-line bg-surface rounded-card border p-6">
							<h2 className="text-ink font-semibold">Your verified review</h2>
							<p className="text-accent mt-3 text-lg" aria-label={`${order.review.rating} out of 5 stars`}>
								{"★".repeat(order.review.rating)}
								{"☆".repeat(5 - order.review.rating)}
							</p>
							{order.review.comment ? <p className="text-ink mt-3 text-sm">{order.review.comment}</p> : null}
							<p className="text-ink-muted mt-2 text-xs">
								{order.review.anonymous ? "Published anonymously" : "Published with your username"}
								{order.review.status === "hidden" ? " · hidden by operations" : ""}
							</p>
						</section>
					) : null}
				</div>
				<aside className="space-y-5">
					<section className="border-line bg-surface rounded-card border p-6">
						<h2 className="text-ink font-semibold">Payment</h2>
						<dl className="mt-4 grid gap-3 text-sm">
							<Row label="Item" value={formatPaisa(order.item_price_paisa)} />
							<Row label="Delivery" value={formatPaisa(order.delivery_fee_paisa)} />
							<Row label="Buyer protection" value={formatPaisa(order.buyer_protection_paisa)} />
							{order.cod ? (
								<Row
									label="Payment timing"
									value={`${formatPaisa(order.cod.advance_paisa)} paid · ${formatPaisa(order.cod.amount_due_paisa)} at delivery`}
								/>
							) : null}
							<div className="border-line flex justify-between border-t pt-3 font-semibold">
								<dt>Total</dt>
								<dd>{formatPaisa(order.total_paisa)}</dd>
							</div>
						</dl>
					</section>
					{order.address ? (
						<section className="border-line bg-surface rounded-card border p-6">
							<h2 className="text-ink font-semibold">Deliver to</h2>
							<p className="text-ink mt-3 text-sm">
								{order.address.first_name} {order.address.last_name}
								<br />
								{order.address.line}
								<br />
								{order.address.city}
							</p>
						</section>
					) : null}
				</aside>
			</div>
		</main>
	);
}

function BuyerDecision({ orderId }: { readonly orderId: string }) {
	return (
		<section className="border-line bg-surface rounded-card border p-6">
			<h2 className="text-ink font-semibold">Is everything okay?</h2>
			<p className="text-ink-muted mt-2 text-sm">Check the item before releasing protected payment.</p>
			<form action={buyerOrderAction} className="mt-5">
				<input type="hidden" name="order_id" value={orderId} />
				<input type="hidden" name="action" value="accept_delivery" />
				<Button type="submit">Everything is okay</Button>
			</form>
			<form action={buyerOrderAction} className="border-line mt-6 grid gap-3 border-t pt-5">
				<input type="hidden" name="order_id" value={orderId} />
				<input type="hidden" name="action" value="open_dispute" />
				<label className="text-ink text-sm font-medium">
					Report an issue
					<select
						name="reason"
						className="border-line bg-canvas mt-2 block w-full rounded-lg border p-3 font-normal"
					>
						<option value="not_as_described">Not as described</option>
						<option value="damaged">Damaged item</option>
						<option value="missing_pieces">Missing pieces</option>
						<option value="authenticity_concern">Authenticity concern</option>
					</select>
				</label>
				<textarea
					name="explanation"
					required
					minLength={10}
					maxLength={1000}
					className="border-line bg-canvas min-h-24 rounded-lg border p-3 text-sm"
					placeholder="Explain what differs from the listing"
				/>
				<Button variant="secondary" type="submit">
					Keep funds held and report
				</Button>
			</form>
		</section>
	);
}
function Row({ label, value }: { readonly label: string; readonly value: string }) {
	return (
		<div className="flex justify-between gap-4">
			<dt className="text-ink-muted">{label}</dt>
			<dd className="text-ink text-right font-medium capitalize">{value}</dd>
		</div>
	);
}
function Notice({
	children,
	tone = "success",
}: {
	readonly children: React.ReactNode;
	readonly tone?: "success" | "error";
}) {
	return (
		<p
			className={`${tone === "error" ? "bg-critical-quiet text-critical" : "bg-positive-quiet text-positive"} mt-5 rounded-lg px-4 py-3 text-sm`}
		>
			{children}
		</p>
	);
}
