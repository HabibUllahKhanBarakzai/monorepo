import Link from "next/link";
import { redirect } from "next/navigation";
import { OrderStatus } from "@/app/_components/order-status";
import { formatPaisa } from "@/lib/checkout/planners";
import { orderNumber } from "@/lib/order/registry";
import { listSellerOrders } from "@/lib/preloved/client.server";
import { readSessionToken } from "@/lib/preloved/session.server";

export default async function SellerOrdersPage() {
	const session = await readSessionToken();
	if (!session) redirect("/signup?next=listings%2Forders");
	const result = await listSellerOrders(session);
	if (!result.ok) throw new Error("Could not load seller orders");
	return (
		<main className="mx-auto max-w-5xl px-5 py-10 lg:px-8">
			<p className="text-accent font-mono text-xs tracking-[0.14em] uppercase">Seller workspace</p>
			<h1 className="text-ink mt-2 text-3xl font-semibold tracking-[-0.04em]">Orders</h1>
			<p className="text-ink-muted mt-2">Plan handover and follow every paid sale.</p>
			<div className="mt-8 grid gap-3">
				{result.data.length === 0 ? (
					<div className="border-line bg-surface rounded-card text-ink-muted border p-10 text-center text-sm">
						Paid sales will appear here.
					</div>
				) : (
					result.data.map((order) => (
						<Link
							key={order.id}
							href={`/listings/orders/${order.id}`}
							className="border-line bg-surface hover:border-accent rounded-card grid gap-3 border p-5 transition-colors sm:grid-cols-[1fr_auto_auto] sm:items-center"
						>
							<div>
								<h2 className="text-ink font-semibold">{order.item_title}</h2>
								<p className="text-ink-muted mt-1 text-xs">
									{orderNumber(order.id)} · {order.variant_name}
								</p>
							</div>
							<OrderStatus status={order.status} />
							<strong className="font-mono text-sm">{formatPaisa(order.item_price_paisa)}</strong>
						</Link>
					))
				)}
			</div>
		</main>
	);
}
