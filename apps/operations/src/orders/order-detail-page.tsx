import { useState, type FormEvent } from "react";
import { Link, useParams } from "react-router-dom";
import { userMessage } from "@/api/result";
import { formatDateTime, formatPaisa, humanize } from "@/core/format";
import { useRemoteData } from "@/core/use-remote-data";
import { FailurePanel, LoadingPanel } from "@/ui/remote-panel";
import { StatusBadge } from "@/ui/status-badge";
import { fetchOperationsOrder, updateOperationsOrder } from "./api";
import { planCODCollection, planCODReturn, planCourierAction, planDisputeResolution } from "./planners";
import { orderNumber } from "./registry";

export function OrderDetailPage() {
	const { orderId = "" } = useParams();
	const { remote, reload } = useRemoteData(() => fetchOperationsOrder(orderId), [orderId]);
	const [actionMessage, setActionMessage] = useState<string | null>(null);
	const [pending, setPending] = useState(false);
	if (remote.state === "loading")
		return (
			<main className="page">
				<LoadingPanel label="Loading order…" />
			</main>
		);
	if (remote.state === "failure")
		return (
			<main className="page">
				<FailurePanel error={remote.error} retry={reload} />
			</main>
		);
	const order = remote.data;

	async function runCourierAction() {
		const plan = planCourierAction(order);
		if (!plan.ok) {
			setActionMessage(plan.message);
			return;
		}
		setPending(true);
		setActionMessage(null);
		const result = await updateOperationsOrder(order.id, plan.action);
		setPending(false);
		if (!result.ok) {
			setActionMessage(userMessage(result.error));
			return;
		}
		reload();
	}

	async function recordCOD(event: FormEvent<HTMLFormElement>, kind: "collection" | "return") {
		event.preventDefault();
		const data = new FormData(event.currentTarget);
		const plan =
			kind === "collection"
				? planCODCollection(String(data.get("collection_reference") ?? ""))
				: planCODReturn(String(data.get("return_reason") ?? ""));
		if (!plan.ok) {
			setActionMessage(plan.message);
			return;
		}
		setPending(true);
		setActionMessage(null);
		const result = await updateOperationsOrder(order.id, plan.action);
		setPending(false);
		if (!result.ok) {
			setActionMessage(userMessage(result.error));
			return;
		}
		reload();
	}

	async function resolveDispute(event: FormEvent<HTMLFormElement>) {
		event.preventDefault();
		const data = new FormData(event.currentTarget);
		const plan = planDisputeResolution(String(data.get("resolution") ?? ""), String(data.get("note") ?? ""));
		if (!plan.ok) {
			setActionMessage(plan.message);
			return;
		}
		setPending(true);
		setActionMessage(null);
		const result = await updateOperationsOrder(order.id, plan.action);
		setPending(false);
		if (!result.ok) {
			setActionMessage(userMessage(result.error));
			return;
		}
		reload();
	}

	const courierLabel =
		order.status === "fulfilment_planned"
			? "Mark in transit"
			: order.status === "in_transit" && (order.payment_method !== "cod" || order.cod?.status === "collected")
				? "Confirm delivered"
				: null;
	return (
		<main className="page">
			<Link to="/orders" className="back-link">
				← Order queue
			</Link>
			<header className="detail-heading">
				<div>
					<p className="eyebrow">{orderNumber(order.id)}</p>
					<h1>{order.item_title}</h1>
					<p>
						{order.variant_name} · {formatPaisa(order.total_paisa)}
					</p>
				</div>
				<StatusBadge status={order.status} />
			</header>
			{actionMessage ? <div className="callout critical">{actionMessage}</div> : null}
			<div className="detail-grid">
				<div className="detail-main">
					<section className="panel">
						<div className="panel-heading">
							<h2>Operational actions</h2>
							<p>Only transitions valid for the current order are shown.</p>
						</div>
						{courierLabel ? (
							<button className="button primary" disabled={pending} onClick={() => void runCourierAction()}>
								{pending ? "Saving…" : courierLabel}
							</button>
						) : (
							<p className="muted">No courier transition is available at this stage.</p>
						)}
					</section>
					{order.payment_method === "cod" && order.cod ? (
						<section className="panel">
							<div className="panel-heading">
								<p className="eyebrow">Manual courier money</p>
								<h2>Cash on delivery</h2>
							</div>
							<dl className="detail-list">
								<Detail label="Shipping advance" value={formatPaisa(order.cod.advance_paisa)} />
								<Detail label="Due at door" value={formatPaisa(order.cod.amount_due_paisa)} />
								<Detail label="Collection status" value={humanize(order.cod.status)} />
								{order.cod.collection_reference ? (
									<Detail label="Reference" value={order.cod.collection_reference} />
								) : null}
							</dl>
							{order.status === "in_transit" && order.cod.status === "confirmed" ? (
								<div className="form-stack compact">
									<form
										onSubmit={(event) => void recordCOD(event, "collection")}
										className="form-stack compact"
									>
										<label>
											Courier collection reference
											<input name="collection_reference" minLength={3} maxLength={120} required />
										</label>
										<button className="button primary" disabled={pending}>
											Record cash collected
										</button>
									</form>
									<form onSubmit={(event) => void recordCOD(event, "return")} className="form-stack compact">
										<label>
											Return reason
											<textarea name="return_reason" minLength={10} maxLength={500} required />
										</label>
										<button className="button danger" disabled={pending}>
											Mark returned to seller
										</button>
									</form>
								</div>
							) : null}
							{order.cod.return_reason ? (
								<div className="callout neutral">{order.cod.return_reason}</div>
							) : null}
						</section>
					) : null}
					{order.fulfilment ? (
						<section className="panel">
							<div className="panel-heading">
								<h2>Fulfilment</h2>
							</div>
							<dl className="detail-list">
								<Detail label="Method" value={humanize(order.fulfilment.method)} />
								<Detail label="Handover reference" value={order.fulfilment.handover_reference} />
								{order.fulfilment.tracking_number ? (
									<Detail
										label="Tracking"
										value={`${order.fulfilment.carrier ?? "Carrier"} · ${order.fulfilment.tracking_number}`}
									/>
								) : null}
								<Detail label="Delivery code" value={order.fulfilment.delivery_code ?? "—"} />
								{order.fulfilment.inspection_expires_at ? (
									<Detail
										label="Protected until"
										value={formatDateTime(order.fulfilment.inspection_expires_at)}
									/>
								) : null}
							</dl>
						</section>
					) : null}
					{order.dispute ? (
						<section className="panel dispute-panel">
							<div className="panel-heading">
								<p className="eyebrow">Funds held</p>
								<h2>Dispute review</h2>
							</div>
							<Detail label="Reason" value={humanize(order.dispute.reason)} />
							<p className="dispute-copy">{order.dispute.explanation}</p>
							{order.status === "disputed" ? (
								<form onSubmit={resolveDispute} className="form-stack compact">
									<label>
										Decision
										<select name="resolution" defaultValue="refund_buyer">
											<option value="refund_buyer">Refund buyer</option>
											<option value="release_seller">Release seller payment</option>
										</select>
									</label>
									<label>
										Decision record
										<textarea
											name="note"
											minLength={10}
											maxLength={1000}
											required
											placeholder="Record the evidence and reason for this decision"
										/>
									</label>
									<button className="button danger" disabled={pending}>
										{pending ? "Resolving…" : "Resolve dispute"}
									</button>
								</form>
							) : order.dispute.resolution_note ? (
								<div className="callout neutral">
									<strong>Decision record</strong>
									<br />
									{order.dispute.resolution_note}
								</div>
							) : null}
						</section>
					) : null}
					{order.refund ? (
						<section className="panel">
							<div className="panel-heading">
								<h2>Refund payment</h2>
								<p>Complete the transfer from the Manual payments queue.</p>
							</div>
							<dl className="detail-list">
								<Detail label="Amount" value={formatPaisa(order.refund.amount_paisa)} />
								<Detail label="Status" value={humanize(order.refund.status)} />
								{order.refund.manual_reference ? (
									<Detail label="Reference" value={order.refund.manual_reference} />
								) : null}
							</dl>
							<Link to="/payments" className="button secondary">
								Open manual payments
							</Link>
						</section>
					) : null}
				</div>
				<aside className="detail-side">
					<section className="panel">
						<div className="panel-heading">
							<h2>Delivery details</h2>
						</div>
						{order.address ? (
							<address>
								{order.address.first_name} {order.address.last_name}
								<br />
								{order.address.line}
								<br />
								{order.address.city}
								<br />
								{order.address.phone}
							</address>
						) : (
							<p className="muted">No delivery address.</p>
						)}
					</section>
					<section className="panel">
						<div className="panel-heading">
							<h2>Payment</h2>
						</div>
						<dl className="detail-list">
							<Detail label="Item" value={formatPaisa(order.item_price_paisa)} />
							<Detail label="Delivery" value={formatPaisa(order.delivery_fee_paisa)} />
							<Detail label="Protection" value={formatPaisa(order.buyer_protection_paisa)} />
							<Detail label="Total" value={formatPaisa(order.total_paisa)} />
						</dl>
					</section>
					<section className="panel">
						<div className="panel-heading">
							<h2>Audit trail</h2>
						</div>
						<ol className="timeline">
							{[...order.events].reverse().map((event, index) => (
								<li key={`${event.created_at}-${index}`}>
									<span />
									<div>
										<strong>{humanize(event.to)}</strong>
										<small>
											{humanize(event.source)} · {formatDateTime(event.created_at)}
										</small>
									</div>
								</li>
							))}
						</ol>
					</section>
				</aside>
			</div>
		</main>
	);
}

function Detail({ label, value }: { readonly label: string; readonly value: string }) {
	return (
		<div>
			<dt>{label}</dt>
			<dd>{value}</dd>
		</div>
	);
}
