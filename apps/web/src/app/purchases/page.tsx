import Link from "next/link";
import { redirect } from "next/navigation";
import { OrderStatus } from "@/app/_components/order-status";
import { formatPaisa } from "@/lib/checkout/planners";
import { orderNumber } from "@/lib/order/registry";
import { listBuyerOrders } from "@/lib/preloved/client.server";
import { readSessionToken } from "@/lib/preloved/session.server";
import { Wordmark } from "@/ui/wordmark";

export default async function PurchasesPage() {
	const session = await readSessionToken();
	if (!session) redirect("/signup?next=purchases");
	const result = await listBuyerOrders(session);
	if (!result.ok) throw new Error("Could not load purchases");

	return (
		<div className="min-h-dvh">
			<header className="border-line border-b px-5 py-5">
				<div className="mx-auto flex max-w-4xl items-center justify-between">
					<Wordmark />
					<Link href="/" className="text-ink-muted text-sm font-medium">
						Marketplace
					</Link>
				</div>
			</header>
			<main className="mx-auto max-w-4xl px-5 py-10">
				<p className="text-accent font-mono text-xs tracking-[0.14em] uppercase">Buying</p>
				<h1 className="text-ink mt-2 text-3xl font-semibold tracking-[-0.04em]">My purchases</h1>
				<p className="text-ink-muted mt-2">
					Track delivery, inspect what arrived, and keep payment protected.
				</p>
				<div className="mt-8 grid gap-3">
					{result.data.length === 0 ? (
						<Empty />
					) : (
						result.data.map((order) => (
							<Link
								key={order.id}
								href={`/purchases/${order.id}`}
								className="border-line bg-surface hover:border-accent rounded-card flex items-center gap-4 border p-5 transition-colors"
							>
								<div className="bg-accent-quiet text-accent grid size-12 shrink-0 place-items-center rounded-full font-semibold">
									{order.item_title.slice(0, 1).toUpperCase()}
								</div>
								<div className="min-w-0 flex-1">
									<h2 className="text-ink truncate font-semibold">{order.item_title}</h2>
									<p className="text-ink-muted mt-1 text-xs">
										{orderNumber(order.id)} · {order.variant_name}
									</p>
								</div>
								<div className="text-right">
									<OrderStatus status={order.status} />
									<p className="text-ink mt-2 font-mono text-sm">{formatPaisa(order.total_paisa)}</p>
								</div>
							</Link>
						))
					)}
				</div>
			</main>
		</div>
	);
}

function Empty() {
	return (
		<div className="border-line bg-surface rounded-card border p-10 text-center">
			<h2 className="text-ink font-semibold">No purchases yet</h2>
			<p className="text-ink-muted mt-2 text-sm">Orders will appear here as soon as checkout starts.</p>
			<Link href="/search" className="text-accent mt-4 inline-block text-sm font-semibold">
				Browse items
			</Link>
		</div>
	);
}
