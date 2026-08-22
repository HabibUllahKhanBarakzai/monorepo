import Link from "next/link";
import { notFound, redirect } from "next/navigation";
import { OrderStatus } from "@/app/_components/order-status";
import { sellerOrderAction } from "@/app/order-actions";
import { formatPaisa } from "@/lib/checkout/planners";
import { orderNumber } from "@/lib/order/registry";
import { fetchSellerOrder } from "@/lib/preloved/client.server";
import { readSessionToken } from "@/lib/preloved/session.server";
import { Button } from "@/ui/button";

export default async function SellerOrderPage({
	params,
	searchParams,
}: {
	readonly params: Promise<{ id: string }>;
	readonly searchParams: Promise<{ error?: string; saved?: string }>;
}) {
	const { id } = await params;
	const query = await searchParams;
	const session = await readSessionToken();
	if (!session) redirect("/signup?next=listings%2Forders");
	const result = await fetchSellerOrder(session, id);
	if (!result.ok) {
		if (result.error.type === "http" && result.error.statusCode === 404) notFound();
		throw new Error("Could not load sale");
	}
	const order = result.data;
	return (
		<main className="mx-auto max-w-5xl px-5 py-10 lg:px-8">
			<Link href="/listings/orders" className="text-ink-muted text-sm">
				← Orders
			</Link>
			<div className="mt-6 flex flex-wrap items-start justify-between gap-3">
				<div>
					<p className="text-accent font-mono text-xs tracking-[0.12em] uppercase">{orderNumber(order.id)}</p>
					<h1 className="text-ink mt-2 text-3xl font-semibold">{order.item_title}</h1>
					<p className="text-ink-muted mt-1">Your earnings: {formatPaisa(order.item_price_paisa)}</p>
				</div>
				<OrderStatus status={order.status} />
			</div>
			{query.error ? (
				<p className="bg-critical-quiet text-critical mt-5 rounded-lg p-3 text-sm">{query.error}</p>
			) : null}
			{query.saved ? (
				<p className="bg-positive-quiet text-positive mt-5 rounded-lg p-3 text-sm">Handover updated.</p>
			) : null}
			<div className="mt-8 grid gap-5 lg:grid-cols-[1fr_.7fr]">
				<section className="border-line bg-surface rounded-card border p-6">
					<h2 className="text-ink font-semibold">Handover</h2>
					{order.status === "paid" ||
					order.status === "cod_confirmed" ||
					order.status === "fulfilment_planned" ? (
						<FulfilmentForm orderId={order.id} current={order.fulfilment?.method} />
					) : (
						<p className="text-ink-muted mt-3 text-sm">The handover plan is locked after dispatch.</p>
					)}
					{order.fulfilment ? (
						<dl className="border-line mt-6 grid gap-3 border-t pt-5 text-sm">
							<Row label="Method" value={order.fulfilment.method.replaceAll("_", " ")} />
							<Row label="Reference" value={order.fulfilment.handover_reference} />
							{order.fulfilment.tracking_number ? (
								<Row
									label="Tracking"
									value={`${order.fulfilment.carrier ?? ""} ${order.fulfilment.tracking_number}`}
								/>
							) : null}
						</dl>
					) : null}
					{order.status === "fulfilment_planned" && order.fulfilment?.method === "self_ship" ? (
						<form action={sellerOrderAction} className="mt-5">
							<input type="hidden" name="order_id" value={order.id} />
							<input type="hidden" name="action" value="dispatch_self_ship" />
							<Button type="submit">Confirm parcel dispatched</Button>
						</form>
					) : null}
				</section>
				<aside className="space-y-5">
					{order.cod ? (
						<section className="border-accent/30 bg-accent-quiet rounded-card border p-6">
							<h2 className="text-accent font-semibold">Cash on delivery</h2>
							<dl className="mt-4 grid gap-3 text-sm">
								<Row label="Buyer paid shipping" value={formatPaisa(order.cod.advance_paisa)} />
								<Row label="Courier collects" value={formatPaisa(order.cod.amount_due_paisa)} />
								<Row label="Collection" value={order.cod.status.replaceAll("_", " ")} />
								{order.cod.collection_reference ? (
									<Row label="Reference" value={order.cod.collection_reference} />
								) : null}
							</dl>
							<p className="text-ink-muted mt-4 text-xs">
								Your earning is held only after operations records the courier collection.
							</p>
						</section>
					) : null}
					<section className="border-line bg-surface rounded-card border p-6">
						<h2 className="text-ink font-semibold">Buyer privacy</h2>
						<p className="text-ink-muted mt-3 text-sm leading-6">
							The buyer’s street address and delivery phone stay hidden. Use the handover reference; the
							courier handles the final address.
						</p>
					</section>
					{order.dispute ? (
						<section className="border-critical/30 bg-critical-quiet rounded-card border p-6">
							<h2 className="text-critical font-semibold">Payment is held</h2>
							<p className="text-ink mt-3 text-sm">{order.dispute.explanation}</p>
							<p className="text-ink-muted mt-2 text-xs">Operations is reviewing this case.</p>
						</section>
					) : null}
				</aside>
			</div>
		</main>
	);
}

function FulfilmentForm({ orderId, current }: { readonly orderId: string; readonly current?: string }) {
	return (
		<form action={sellerOrderAction} className="mt-5 grid gap-4">
			<input type="hidden" name="order_id" value={orderId} />
			<input type="hidden" name="action" value="plan_fulfilment" />
			<label className="text-sm font-medium">
				Method
				<select
					name="method"
					defaultValue={current ?? "dropoff"}
					className="border-line bg-canvas mt-2 block w-full rounded-lg border p-3 font-normal"
				>
					<option value="dropoff">Drop off nearby — no printer</option>
					<option value="courier_pickup">Courier pickup</option>
					<option value="self_ship">Ship it yourself</option>
				</select>
			</label>
			<div className="grid gap-3 sm:grid-cols-2">
				<label className="text-sm font-medium">
					Carrier
					<input
						name="carrier"
						className="border-line bg-canvas mt-2 block w-full rounded-lg border p-3 font-normal"
						placeholder="Required for self-ship"
					/>
				</label>
				<label className="text-sm font-medium">
					Tracking number
					<input
						name="tracking_number"
						className="border-line bg-canvas mt-2 block w-full rounded-lg border p-3 font-normal"
					/>
				</label>
			</div>
			<label className="text-sm font-medium">
				Pickup window
				<input
					name="pickup_window"
					className="border-line bg-canvas mt-2 block w-full rounded-lg border p-3 font-normal"
					placeholder="Required for courier pickup"
				/>
			</label>
			<Button type="submit">Save handover plan</Button>
		</form>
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
