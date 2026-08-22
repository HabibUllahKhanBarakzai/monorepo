import Link from "next/link";
import type { Negotiation } from "@/lib/preloved/types";
import { formatPKR } from "@/lib/marketplace/planners";
import { formatOfferExpiry } from "@/lib/negotiation/planners";
import { OfferStatus } from "./offer-status";

export function OfferList({
	items,
	actor,
}: {
	readonly items: readonly Negotiation[];
	readonly actor: "buyer" | "seller";
}) {
	const base = actor === "buyer" ? "/offers" : "/listings/offers";
	if (items.length === 0) {
		return (
			<div className="border-line bg-surface rounded-card mt-7 border p-10 text-center">
				<h2 className="text-ink font-semibold">No offers yet</h2>
				<p className="text-ink-muted mt-2 text-sm">
					{actor === "buyer"
						? "Offers you make on marketplace items will appear here."
						: "Buyer offers on your published items will appear here."}
				</p>
				{actor === "buyer" ? (
					<Link href="/search" className="text-accent mt-4 inline-block text-sm font-medium">
						Browse items
					</Link>
				) : null}
			</div>
		);
	}
	return (
		<div className="border-line bg-surface rounded-card shadow-raised mt-7 overflow-hidden border">
			{items.map((item) => {
				const current = item.proposals.at(-1);
				return (
					<Link
						key={item.id}
						href={`${base}/${item.id}`}
						className="border-line hover:bg-raised grid gap-3 border-b p-5 last:border-b-0 sm:grid-cols-[minmax(0,1fr)_auto_auto] sm:items-center"
					>
						<div className="min-w-0">
							<h2 className="text-ink truncate font-medium">{item.title}</h2>
							<p className="text-ink-subtle mt-1 text-xs">
								With @{actor === "buyer" ? item.seller_handle : item.buyer_handle}
								{current?.status === "pending" ? ` · ${formatOfferExpiry(current.expires_at)}` : ""}
							</p>
						</div>
						<OfferStatus status={item.status} />
						<div className="sm:text-right">
							<strong className="text-ink block font-mono text-sm">
								{current ? formatPKR(current.amount_pkr) : "—"}
							</strong>
							<span className="text-ink-subtle text-xs">Ask {formatPKR(item.current_list_price_pkr)}</span>
						</div>
					</Link>
				);
			})}
		</div>
	);
}
