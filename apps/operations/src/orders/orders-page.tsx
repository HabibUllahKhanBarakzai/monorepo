import { Link, useSearchParams } from "react-router-dom";
import { formatDateTime, formatPaisa } from "@/core/format";
import { useRemoteData } from "@/core/use-remote-data";
import { FailurePanel, LoadingPanel } from "@/ui/remote-panel";
import { StatusBadge } from "@/ui/status-badge";
import { listOperationsOrders } from "./api";
import { planOrderFilter } from "./planners";
import { ORDER_FILTERS, orderNumber } from "./registry";

export function OrdersPage() {
	const [searchParams] = useSearchParams();
	const status = planOrderFilter(searchParams.get("status"));
	const { remote, reload } = useRemoteData(() => listOperationsOrders(status), [status]);
	return (
		<main className="page">
			<header className="page-heading">
				<div>
					<p className="eyebrow">Order operations</p>
					<h1>Order queue</h1>
					<p>Courier handoffs, delivery confirmations, and protected disputes.</p>
				</div>
				{remote.state === "success" ? <span className="count-pill">{remote.data.length} orders</span> : null}
			</header>
			<nav className="filter-row" aria-label="Order status filters">
				{ORDER_FILTERS.map((filter) => (
					<Link
						key={filter.value || "all"}
						className={`filter-pill${(status ?? "") === filter.value ? " active" : ""}`}
						to={filter.value ? `/orders?status=${filter.value}` : "/orders"}
					>
						{filter.label}
					</Link>
				))}
			</nav>
			{remote.state === "loading" ? (
				<LoadingPanel />
			) : remote.state === "failure" ? (
				<FailurePanel error={remote.error} retry={reload} />
			) : (
				<section className="data-card">
					<div className="table-head orders-grid">
						<span>Order</span>
						<span>Status</span>
						<span>Updated</span>
						<span>Total</span>
					</div>
					{remote.data.length === 0 ? (
						<div className="empty-state">
							<div className="empty-icon">✓</div>
							<h2>Queue clear</h2>
							<p>No orders match this filter.</p>
						</div>
					) : (
						remote.data.map((order) => (
							<Link key={order.id} to={`/orders/${order.id}`} className="table-row orders-grid">
								<div className="record-title">
									<span className="record-avatar">{order.item_title.slice(0, 1).toUpperCase()}</span>
									<span>
										<strong>{order.item_title}</strong>
										<small>
											{orderNumber(order.id)} · {order.variant_name}
										</small>
									</span>
								</div>
								<StatusBadge status={order.status} />
								<span className="table-muted">{formatDateTime(order.updated_at)}</span>
								<strong className="money">{formatPaisa(order.total_paisa)}</strong>
							</Link>
						))
					)}
				</section>
			)}
		</main>
	);
}
