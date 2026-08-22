import { redirect } from "next/navigation";
import { formatPaisa } from "@/lib/checkout/planners";
import { PAYOUT_DESTINATIONS, payoutBlockerMessage } from "@/lib/payment/registry";
import { fetchPayoutReadiness, fetchSellerPayments } from "@/lib/preloved/client.server";
import { readSessionToken } from "@/lib/preloved/session.server";
import type { PayoutReadiness } from "@/lib/preloved/types";
import { DestinationForm } from "./destination-form";
import { PayoutForm } from "./payout-form";

export default async function SellerPayoutsPage() {
	const session = await readSessionToken();
	if (!session) redirect("/signup?next=listings%2Fpayouts");
	// Two reads, because they answer two different questions: what the seller has
	// earned, and whether anything still stands in the way of withdrawing it.
	const [payments, readiness] = await Promise.all([
		fetchSellerPayments(session),
		fetchPayoutReadiness(session),
	]);
	if (!payments.ok) throw new Error("Could not load seller payments");
	if (!readiness.ok) throw new Error("Could not load payout readiness");
	const summary = payments.data;
	const ready = readiness.data;

	return (
		<main className="mx-auto max-w-5xl px-5 py-10 lg:px-8">
			<p className="text-accent font-mono text-xs tracking-[0.14em] uppercase">Seller workspace</p>
			<h1 className="text-ink mt-2 text-3xl font-semibold tracking-[-0.04em]">Earnings &amp; payouts</h1>
			<p className="text-ink-muted mt-2">Transfers are completed manually and recorded by operations.</p>
			<div className="mt-8 grid gap-4 sm:grid-cols-4">
				<Balance label="Available" value={summary.available_paisa} />
				<Balance label="Held" value={summary.held_paisa} />
				<Balance label="Requested" value={summary.requested_paisa} />
				<Balance label="Paid out" value={summary.paid_paisa} />
			</div>

			<PayoutReadinessPanel readiness={ready} />

			<section
				className="border-line bg-surface rounded-card mt-6 border p-5"
				data-testid="payout-destination"
			>
				<h2 className="text-ink font-semibold">Payout details</h2>
				<p className="text-ink-muted mt-1 text-sm">
					{ready.payout_destination
						? "Replacing these details changes where future payouts go. Payouts you have already requested keep the details they were requested with."
						: "Tell us where to send your money. We never see your bank or wallet password — only the account number you give us here."}
				</p>
				{ready.payout_destination ? (
					<dl
						className="border-line bg-sunken rounded-card mt-4 grid gap-2 border p-4 text-sm"
						data-testid="destination-summary"
					>
						<Row label="Method" value={PAYOUT_DESTINATIONS[ready.payout_destination.kind].label} />
						<Row label="Account holder" value={ready.payout_destination.account_holder_name} />
						{ready.payout_destination.bank_name ? (
							<Row label="Bank" value={ready.payout_destination.bank_name} />
						) : null}
						<Row label="Account" value={ready.payout_destination.masked_identifier} mono />
					</dl>
				) : null}
				<DestinationForm current={ready.payout_destination} />
			</section>

			<section className="border-line bg-surface rounded-card mt-6 border p-5">
				<h2 className="text-ink font-semibold">Request a payout</h2>
				<p className="text-ink-muted mt-1 text-sm">
					Operations will contact you using your verified phone and record the transfer reference.
				</p>
				{ready.can_request_payout ? (
					<PayoutForm availablePaisa={summary.available_paisa} />
				) : (
					<p className="text-ink-muted mt-4 text-sm" data-testid="payout-blocked">
						{ready.blockers.map(payoutBlockerMessage).join(" ")}
					</p>
				)}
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
									<p className="text-ink-subtle mt-1 font-mono text-xs">
										{PAYOUT_DESTINATIONS[payout.destination_kind].label} ·{" "}
										{payout.destination_masked_identifier}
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

/**
 * The axes are shown separately on purpose. Collapsing them into one "verified"
 * badge loses the only thing a blocked seller needs to know: which of them is
 * the one still in the way.
 */
function PayoutReadinessPanel({ readiness }: { readonly readiness: PayoutReadiness }) {
	return (
		<section className="border-line bg-surface rounded-card mt-6 border p-5" data-testid="payout-readiness">
			<h2 className="text-ink font-semibold">Payout readiness</h2>
			<dl className="mt-4 grid gap-3 sm:grid-cols-3">
				<Axis label="Phone verified" met={readiness.phone_verified} detail="Confirmed when you signed up." />
				<Axis
					label="Payout details"
					met={readiness.payout_destination !== null}
					detail={
						readiness.payout_destination
							? readiness.payout_destination.masked_identifier
							: "Not set yet — add them below."
					}
				/>
				<Axis
					label="Cash on delivery"
					met={readiness.cod_eligible}
					detail={
						readiness.cod_eligible
							? "Available on your listings."
							: "Unlocks after your first prepaid order is delivered."
					}
				/>
			</dl>
		</section>
	);
}

function Axis({
	label,
	met,
	detail,
}: {
	readonly label: string;
	readonly met: boolean;
	readonly detail: string;
}) {
	return (
		<div className="border-line bg-sunken rounded-card border p-4">
			<dt className="flex items-center gap-2">
				<span
					aria-hidden
					className={`inline-block h-2 w-2 rounded-full ${met ? "bg-positive" : "bg-caution"}`}
				/>
				<span className="text-ink text-sm font-medium">{label}</span>
				<span className="sr-only">{met ? "done" : "pending"}</span>
			</dt>
			<dd className="text-ink-subtle mt-1 text-xs">{detail}</dd>
		</div>
	);
}

function Row({
	label,
	value,
	mono,
}: {
	readonly label: string;
	readonly value: string;
	readonly mono?: boolean;
}) {
	return (
		<div className="flex justify-between gap-4">
			<dt className="text-ink-muted">{label}</dt>
			<dd className={`text-ink ${mono ? "font-mono" : ""}`}>{value}</dd>
		</div>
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
