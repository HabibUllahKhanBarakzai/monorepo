import { useState, type FormEvent } from "react";
import { userMessage } from "@/api/result";
import type { BuyerRefund, SellerPayout } from "@/api/types";
import { formatDateTime, formatPaisa } from "@/core/format";
import { useRemoteData } from "@/core/use-remote-data";
import { FailurePanel, LoadingPanel } from "@/ui/remote-panel";
import { decidePayout, decideRefund, listManualPayments } from "./api";
import { planManualPaymentDecision } from "./planners";

export function PaymentsPage() {
	const { remote, reload } = useRemoteData(listManualPayments, []);
	if (remote.state === "loading")
		return (
			<main className="page">
				<LoadingPanel label="Loading payment queues…" />
			</main>
		);
	if (remote.state === "failure")
		return (
			<main className="page">
				<FailurePanel error={remote.error} retry={reload} />
			</main>
		);
	return (
		<main className="page">
			<header className="page-heading">
				<div>
					<p className="eyebrow">Money operations</p>
					<h1>Manual payments</h1>
					<p>Record transfers made outside Preloved. No bank or wallet credentials are stored here.</p>
				</div>
				<span className="count-pill">
					{remote.data.payouts.filter((item) => item.status === "requested").length +
						remote.data.refunds.filter((item) => item.status !== "completed").length}{" "}
					pending
				</span>
			</header>
			<Queue
				title="Seller payouts"
				empty="No seller payouts."
				items={remote.data.payouts}
				render={(item) => <PaymentCard key={item.id} item={item} kind="payout" reload={reload} />}
			/>
			<Queue
				title="Buyer refunds"
				empty="No buyer refunds."
				items={remote.data.refunds}
				render={(item) => <PaymentCard key={item.id} item={item} kind="refund" reload={reload} />}
			/>
		</main>
	);
}

function Queue<T>({
	title,
	empty,
	items,
	render,
}: {
	readonly title: string;
	readonly empty: string;
	readonly items: readonly T[];
	readonly render: (item: T) => React.ReactNode;
}) {
	return (
		<section className="panel" style={{ marginTop: "1.25rem" }}>
			<div className="panel-heading">
				<h2>{title}</h2>
				<p>{items.length} records</p>
			</div>
			{items.length === 0 ? (
				<p className="muted">{empty}</p>
			) : (
				<div className="form-stack">{items.map(render)}</div>
			)}
		</section>
	);
}

function PaymentCard({
	item,
	kind,
	reload,
}: {
	readonly item: SellerPayout | BuyerRefund;
	readonly kind: "payout" | "refund";
	readonly reload: () => void;
}) {
	const [message, setMessage] = useState<string | null>(null);
	const [pending, setPending] = useState(false);
	const actionable = kind === "payout" ? item.status === "requested" : item.status !== "completed";
	async function submit(event: FormEvent<HTMLFormElement>) {
		event.preventDefault();
		const data = new FormData(event.currentTarget);
		const plan = planManualPaymentDecision(
			String(data.get("action") ?? ""),
			String(data.get("reference") ?? ""),
			String(data.get("note") ?? ""),
		);
		if (!plan.ok) {
			setMessage(plan.message);
			return;
		}
		setPending(true);
		setMessage(null);
		const result =
			kind === "payout"
				? await decidePayout(item.id, plan.decision)
				: await decideRefund(item.id, plan.decision);
		setPending(false);
		if (!result.ok) {
			setMessage(userMessage(result.error));
			return;
		}
		reload();
	}
	return (
		<article className="callout neutral">
			<div style={{ display: "flex", justifyContent: "space-between", gap: "1rem" }}>
				<div>
					<strong>{formatPaisa(item.amount_paisa)}</strong>
					<br />
					<small className="muted">
						{kind === "payout"
							? `Seller ${(item as SellerPayout).seller_user_id.slice(0, 8)}`
							: `Order ${(item as BuyerRefund).order_id.slice(0, 8)}`}{" "}
						· {formatDateTime(item.requested_at)}
					</small>
				</div>
				<strong>{item.status.replace("_", " ")}</strong>
			</div>
			{item.manual_reference ? <p>Reference: {item.manual_reference}</p> : null}
			{actionable ? (
				<form className="form-stack compact" onSubmit={submit}>
					<label>
						Result
						<select name="action" defaultValue="mark_paid">
							<option value="mark_paid">Mark paid</option>
							<option value="mark_failed">Mark failed</option>
						</select>
					</label>
					<label>
						Transfer reference
						<input name="reference" placeholder="Bank, wallet, or cash reference" />
					</label>
					<label>
						Operations note
						<textarea name="note" maxLength={500} placeholder="Optional for paid; required when failed" />
					</label>
					{message ? <div className="callout critical">{message}</div> : null}
					<button className="button primary" disabled={pending}>
						{pending ? "Saving…" : "Save payment result"}
					</button>
				</form>
			) : null}
		</article>
	);
}
