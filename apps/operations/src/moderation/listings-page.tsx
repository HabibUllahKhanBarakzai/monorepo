import { Link } from "react-router-dom";
import { formatPaisa } from "@/core/format";
import { useRemoteData } from "@/core/use-remote-data";
import { FailurePanel, LoadingPanel } from "@/ui/remote-panel";
import { listReviewQueue } from "./api";
import { safeMediaURL } from "./planners";

export function ListingsPage() {
	const { remote, reload } = useRemoteData(listReviewQueue, []);
	return (
		<main className="page">
			<header className="page-heading">
				<div>
					<p className="eyebrow">Marketplace safety</p>
					<h1>Listing review queue</h1>
					<p>Oldest submissions appear first for consistent review times.</p>
				</div>
				{remote.state === "success" ? <span className="count-pill">{remote.data.length} waiting</span> : null}
			</header>
			{remote.state === "loading" ? (
				<LoadingPanel label="Loading reviews…" />
			) : remote.state === "failure" ? (
				<FailurePanel error={remote.error} retry={reload} />
			) : (
				<section className="data-card">
					<div className="table-head listings-grid">
						<span>Listing</span>
						<span>Seller</span>
						<span>Waiting</span>
					</div>
					{remote.data.length === 0 ? (
						<div className="empty-state">
							<div className="empty-icon">✓</div>
							<h2>Queue cleared</h2>
							<p>There are no listings waiting for review.</p>
						</div>
					) : (
						remote.data.map((item) => {
							const cover = item.cover_url ? safeMediaURL(item.cover_url) : null;
							return (
								<Link key={item.id} to={`/listings/${item.id}`} className="table-row listings-grid">
									<div className="record-title">
										{cover ? (
											<img className="listing-thumb" src={cover} alt="" />
										) : (
											<span className="listing-thumb placeholder" />
										)}
										<span>
											<strong>{item.title}</strong>
											<small>
												{item.category_name_en} · {formatPaisa(item.price_pkr * 100)}
											</small>
										</span>
									</div>
									<span className="table-muted">@{item.seller_handle}</span>
									<span className="table-muted">{waitingLabel(item.submitted_at)}</span>
								</Link>
							);
						})
					)}
				</section>
			)}
		</main>
	);
}

function waitingLabel(submittedAt: string): string {
	const minutes = Math.max(0, Math.floor((Date.now() - new Date(submittedAt).getTime()) / 60_000));
	if (minutes < 60) return `${Math.max(1, minutes)} min`;
	const hours = Math.floor(minutes / 60);
	return hours < 24 ? `${hours} hr` : `${Math.floor(hours / 24)} days`;
}
