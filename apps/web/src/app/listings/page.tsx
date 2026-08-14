import Image from "next/image";
import Link from "next/link";
import { redirect } from "next/navigation";
import { listOwnedListings } from "@/lib/preloved/client.server";
import { readSessionToken } from "@/lib/preloved/session.server";
import { STATUS_LABELS } from "@/lib/listing/registry";
import { buttonVariants } from "@/ui/button";

export default async function ListingsPage() {
	const session = await readSessionToken();
	if (!session) redirect("/signup?next=listings");
	const result = await listOwnedListings(session);
	if (!result.ok) throw new Error("Could not load listings");
	const listings = result.data;
	return (
		<main className="p-5 lg:p-8">
			<div className="mx-auto max-w-6xl">
				<div className="flex items-end justify-between gap-4">
					<div>
						<p className="text-ink-subtle font-mono text-[0.75rem] tracking-[0.12em] uppercase">Inventory</p>
						<h1 className="text-ink mt-1 text-2xl font-semibold tracking-[-0.025em]">Listings</h1>
						<p className="text-ink-muted mt-2">Draft, review, live, and sold inventory in one place.</p>
					</div>
					<p className="text-ink-subtle font-mono text-[0.75rem]">{listings.length} total</p>
				</div>
				{listings.length === 0 ? (
					<EmptyState />
				) : (
					<div className="border-line bg-surface rounded-card shadow-raised mt-7 overflow-hidden border">
						<div className="text-ink-subtle border-line hidden grid-cols-[minmax(0,1fr)_8rem_7rem_7rem] border-b px-4 py-2 text-[0.6875rem] font-medium tracking-[0.1em] uppercase md:grid">
							<span>Item</span>
							<span>Status</span>
							<span>Stock</span>
							<span className="text-right">Price</span>
						</div>
						{listings.map((item) => (
							<Link
								key={item.id}
								href={`/listings/${item.id}/edit`}
								className="border-line hover:bg-raised grid gap-3 border-b p-4 last:border-b-0 md:grid-cols-[minmax(0,1fr)_8rem_7rem_7rem] md:items-center"
							>
								<div className="flex min-w-0 items-center gap-3">
									{item.cover_url ? (
										<Image
											src={item.cover_url}
											alt=""
											width={48}
											height={60}
											unoptimized
											className="bg-sunken rounded-control h-[3.75rem] w-12 object-cover"
										/>
									) : (
										<div className="bg-sunken border-line rounded-control h-[3.75rem] w-12 border" />
									)}
									<div className="min-w-0">
										<p className="text-ink truncate font-medium">{item.title}</p>
										<p className="text-ink-subtle mt-0.5 truncate text-[0.75rem]">
											{item.category_name_en} · updated{" "}
											{new Intl.DateTimeFormat("en-PK", { day: "numeric", month: "short" }).format(
												new Date(item.updated_at),
											)}
										</p>
									</div>
								</div>
								<div>
									<StatusPill status={item.status} />
								</div>
								<p className="text-ink-muted text-[0.8125rem]">
									{item.inventory_mode === "one_of_one"
										? item.quantity_available
											? "Available"
											: "0 left"
										: `${item.quantity_available} / ${item.quantity_total}`}
								</p>
								<p className="text-ink text-right font-mono text-[0.8125rem]">
									PKR {(item.price_paisa / 100).toLocaleString("en-PK")}
								</p>
							</Link>
						))}
					</div>
				)}
			</div>
		</main>
	);
}

function EmptyState() {
	return (
		<div className="border-line bg-surface rounded-card shadow-raised mt-7 border p-10 text-center">
			<div className="bg-accent-quiet text-accent rounded-pill mx-auto flex size-11 items-center justify-center text-xl">
				+
			</div>
			<h2 className="text-ink mt-4 font-semibold">Create your first listing</h2>
			<p className="text-ink-muted mx-auto mt-2 max-w-sm">
				Add photos and item details now. Your draft stays private until you submit it for review.
			</p>
			<Link href="/listings/new" className={buttonVariants({ className: "mt-6" })}>
				Create listing
			</Link>
		</div>
	);
}
function StatusPill({ status }: { readonly status: keyof typeof STATUS_LABELS }) {
	const tone =
		status === "published"
			? "bg-positive-quiet text-positive"
			: status === "rejected"
				? "bg-critical-quiet text-critical"
				: status === "pending_moderation"
					? "bg-caution-quiet text-caution"
					: "bg-sunken text-ink-muted";
	return (
		<span className={`rounded-pill inline-flex px-2 py-1 text-[0.6875rem] font-medium ${tone}`}>
			{STATUS_LABELS[status]}
		</span>
	);
}
