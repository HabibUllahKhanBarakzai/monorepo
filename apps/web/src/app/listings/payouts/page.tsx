import { redirect } from "next/navigation";
import { formatPaisa } from "@/lib/checkout/planners";
import { fetchSellerPayments } from "@/lib/preloved/client.server";
import { readSessionToken } from "@/lib/preloved/session.server";
import { PayoutForm } from "./payout-form";

export default async function SellerPayoutsPage() {
	const session = await readSessionToken();
	if (!session) redirect("/signup?next=listings%2Fpayouts");
	const result = await fetchSellerPayments(session);
	if (!result.ok) throw new Error("Could not load seller payments");
	const summary = result.data;
	return (
		<main className="mx-auto max-w-5xl px-5 py-10 lg:px-8">
			<p className="text-accent font-mono text-xs tracking-[0.14em] uppercase">Seller workspace</p>
			<h1 className="text-ink mt-2 text-3xl font-semibold tracking-[-0.04em]">Earnings & payouts</h1>
			<p className="text-ink-muted mt-2">Transfers are completed manually and recorded by operations.</p>
			<div className="mt-8 grid gap-4 sm:grid-cols-4">
				<Balance label="Available" value={summary.available_paisa} />
				<Balance label="Held" value={summary.held_paisa} />
				<Balance label="Requested" value={summary.requested_paisa} />
				<Balance label="Paid out" value={summary.paid_paisa} />
			</div>
			<section className="border-line bg-surface rounded-card mt-6 border p-5">
				<h2 className="text-ink font-semibold">Request a payout</h2>
				<p className="text-ink-muted mt-1 text-sm">
					Operations will contact you using your verified phone and record the transfer reference.
				</p>
				<PayoutForm availablePaisa={summary.available_paisa} />
			</section>
			<section className="mt-8">
				<h2 className="text-ink text-xl font-semibold">Payout history</h2>
				<div className="mt-3 grid gap-3">
					{summary.payouts.length === 0 ? (
						<p className="border-line bg-surface rounded-card text-ink-muted border p-8 text-center text-sm">
							No payout requests yet.
						</p>
					) : (
						summary.payouts.map((payout) => (
							<div
								key={payout.id}
								className="border-line bg-surface rounded-card flex items-center justify-between gap-4 border p-4"
							>
								<div>
									<strong className="text-ink font-mono">{formatPaisa(payout.amount_paisa)}</strong>
									<p className="text-ink-muted mt-1 text-xs">
										{new Date(payout.requested_at).toLocaleString("en-PK")}
										{payout.manual_reference ? ` · ${payout.manual_reference}` : ""}
									</p>
								</div>
								<span className="bg-sunken text-ink-muted rounded-full px-3 py-1 text-xs font-semibold capitalize">
									{payout.status}
								</span>
							</div>
						))
					)}
				</div>
			</section>
		</main>
	);
}

function Balance({ label, value }: { readonly label: string; readonly value: number }) {
	return (
		<div className="border-line bg-surface rounded-card border p-4">
			<p className="text-ink-muted text-xs tracking-wide uppercase">{label}</p>
			<strong className="text-ink mt-2 block font-mono text-lg">{formatPaisa(value)}</strong>
		</div>
	);
}
