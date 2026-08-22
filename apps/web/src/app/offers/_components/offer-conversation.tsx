import Link from "next/link";
import type { Negotiation } from "@/lib/preloved/types";
import { formatPKR } from "@/lib/marketplace/planners";
import { formatOfferExpiry, resolveNegotiationActions } from "@/lib/negotiation/planners";
import { buttonVariants } from "@/ui/button";
import { Callout } from "@/ui/callout";
import { inputClassName } from "@/ui/field";
import { OfferStatus } from "./offer-status";

type OfferAction = (form: FormData) => Promise<never>;

export function OfferConversation({
	thread,
	actor,
	action,
	error,
	saved,
}: {
	readonly thread: Negotiation;
	readonly actor: "buyer" | "seller";
	readonly action: OfferAction;
	readonly error?: string;
	readonly saved?: boolean;
}) {
	const plan = resolveNegotiationActions(thread, actor);
	const current = plan.current;
	const back = actor === "buyer" ? "/offers" : "/listings/offers";
	const counterparty = actor === "buyer" ? thread.seller_handle : thread.buyer_handle;
	return (
		<main className={actor === "buyer" ? "mx-auto max-w-4xl px-4 py-10 sm:px-6" : "p-5 lg:p-8"}>
			<div className="mx-auto max-w-4xl">
				<Link href={back} className="text-ink-muted hover:text-ink text-sm">
					← Offers
				</Link>
				<header className="mt-6 flex flex-wrap items-start justify-between gap-4">
					<div>
						<p className="text-accent font-mono text-xs tracking-[0.12em] uppercase">Offer conversation</p>
						<h1 className="text-ink mt-2 text-3xl font-semibold">{thread.title}</h1>
						<p className="text-ink-muted mt-1">
							With @{counterparty} · asking {formatPKR(thread.current_list_price_pkr)}
						</p>
					</div>
					<OfferStatus status={thread.status} />
				</header>
				{error ? (
					<Callout tone="critical" className="mt-5">
						{error}
					</Callout>
				) : null}
				{saved ? (
					<Callout tone="positive" className="mt-5">
						Offer updated.
					</Callout>
				) : null}
				{thread.status === "unavailable" ? (
					<Callout tone="neutral" className="mt-5">
						This item sold to another buyer, so this offer conversation is closed.
					</Callout>
				) : !thread.listing_available && (thread.status === "active" || thread.status === "accepted") ? (
					<Callout tone="neutral" className="mt-5">
						Another buyer is currently checking out. Actions are paused and will return automatically if
						payment is not completed.
					</Callout>
				) : null}

				<div className="mt-7 grid gap-5 lg:grid-cols-[minmax(0,1fr)_20rem] lg:items-start">
					<section className="border-line bg-surface rounded-card border p-5 sm:p-6">
						<h2 className="text-ink font-semibold">Proposal history</h2>
						<div className="mt-5 space-y-4">
							{thread.proposals.map((proposal) => {
								const own = proposal.proposed_by === actor;
								return (
									<div
										key={proposal.id}
										className={`rounded-card max-w-[85%] border p-4 ${
											own ? "border-accent-line bg-accent-quiet ml-auto" : "border-line bg-sunken"
										}`}
									>
										<p className="text-ink-subtle text-xs">
											{own ? "You offered" : `@${counterparty} offered`}
										</p>
										<strong className="text-ink mt-1 block text-xl">{formatPKR(proposal.amount_pkr)}</strong>
										<p className="text-ink-muted mt-2 text-xs capitalize">
											{proposal.status.replaceAll("_", " ")}
											{proposal.status === "pending" ? ` · ${formatOfferExpiry(proposal.expires_at)}` : ""}
										</p>
									</div>
								);
							})}
						</div>
					</section>

					<aside className="space-y-4 lg:sticky lg:top-6">
						{plan.canCheckout && current && thread.accepted_offer_id ? (
							<section className="border-positive/30 bg-positive-quiet rounded-card border p-5">
								<h2 className="text-positive font-semibold">Your price was accepted</h2>
								<p className="text-ink-muted mt-2 text-sm">
									Complete checkout before the accepted price expires.
								</p>
								<Link
									href={`/checkout/${thread.listing_id}?negotiation=${encodeURIComponent(thread.id)}`}
									className={buttonVariants({ size: "lg", block: true, className: "mt-4" })}
								>
									Buy for {formatPKR(current.amount_pkr)}
								</Link>
							</section>
						) : null}
						{current && (plan.canAccept || plan.canReject || plan.canWithdraw) ? (
							<section className="border-line bg-surface rounded-card border p-5">
								<h2 className="text-ink font-semibold">
									{plan.canWithdraw ? "Waiting for a response" : "Respond to this offer"}
								</h2>
								<p className="text-ink-muted mt-2 text-sm">
									Current proposal: {formatPKR(current.amount_pkr)}
								</p>
								<div className="mt-4 grid gap-2">
									{plan.canAccept ? (
										<ActionForm
											action={action}
											thread={thread}
											proposalId={current.id}
											kind="accept"
											label="Accept offer"
										/>
									) : null}
									{plan.canReject ? (
										<ActionForm
											action={action}
											thread={thread}
											proposalId={current.id}
											kind="reject"
											label="Decline"
											secondary
										/>
									) : null}
									{plan.canWithdraw ? (
										<ActionForm
											action={action}
											thread={thread}
											proposalId={current.id}
											kind="withdraw"
											label="Withdraw offer"
											secondary
										/>
									) : null}
								</div>
							</section>
						) : null}
						{current && plan.canCounter ? (
							<form action={action} className="border-line bg-surface rounded-card border p-5">
								<input type="hidden" name="negotiation_id" value={thread.id} />
								<input type="hidden" name="expected_offer_id" value={current.id} />
								<input type="hidden" name="action" value="counter" />
								<input type="hidden" name="list_price_pkr" value={thread.current_list_price_pkr} />
								<label htmlFor="counter-amount" className="text-ink text-sm font-medium">
									Counter offer
								</label>
								<input
									id="counter-amount"
									name="amount_pkr"
									inputMode="numeric"
									required
									placeholder="Amount in PKR"
									className={`${inputClassName} mt-2`}
								/>
								<button className={buttonVariants({ variant: "secondary", block: true, className: "mt-3" })}>
									Send counter
								</button>
							</form>
						) : null}
						<section className="border-line bg-sunken rounded-card border p-4">
							<p className="text-ink-subtle text-xs leading-5">
								Offers expire automatically. Contact details stay hidden; checkout and buyer protection remain
								on Preloved.
							</p>
						</section>
					</aside>
				</div>
			</div>
		</main>
	);
}

function ActionForm({
	action,
	thread,
	proposalId,
	kind,
	label,
	secondary,
}: {
	readonly action: OfferAction;
	readonly thread: Negotiation;
	readonly proposalId: string;
	readonly kind: "accept" | "reject" | "withdraw";
	readonly label: string;
	readonly secondary?: boolean;
}) {
	return (
		<form action={action}>
			<input type="hidden" name="negotiation_id" value={thread.id} />
			<input type="hidden" name="expected_offer_id" value={proposalId} />
			<input type="hidden" name="action" value={kind} />
			<input type="hidden" name="list_price_pkr" value={thread.current_list_price_pkr} />
			<button className={buttonVariants({ variant: secondary ? "secondary" : "primary", block: true })}>
				{label}
			</button>
		</form>
	);
}
