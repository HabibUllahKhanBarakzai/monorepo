import { useState, type FormEvent } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";
import { userMessage } from "@/api/result";
import { formatDateTime, formatPaisa, humanize } from "@/core/format";
import { useRemoteData } from "@/core/use-remote-data";
import { FailurePanel, LoadingPanel } from "@/ui/remote-panel";
import { decideListingReview, fetchListingReview } from "./api";
import { planModerationDecision, safeMediaURL } from "./planners";
import { conditionLabel } from "./registry";

export function ListingDetailPage() {
	const { listingId = "" } = useParams();
	const navigate = useNavigate();
	const { remote, reload } = useRemoteData(() => fetchListingReview(listingId), [listingId]);
	const [message, setMessage] = useState<string | null>(null);
	const [pending, setPending] = useState(false);
	if (remote.state === "loading")
		return (
			<main className="page">
				<LoadingPanel label="Loading listing review…" />
			</main>
		);
	if (remote.state === "failure")
		return (
			<main className="page">
				<FailurePanel error={remote.error} retry={reload} />
			</main>
		);
	const review = remote.data;
	const listing = review.listing;

	async function decide(rawDecision: string, rawNote: string) {
		const plan = planModerationDecision(rawDecision, rawNote);
		if (!plan.ok) {
			setMessage(plan.message);
			return;
		}
		setPending(true);
		setMessage(null);
		const result = await decideListingReview(listing.id, plan.decision);
		setPending(false);
		if (!result.ok) {
			setMessage(userMessage(result.error));
			return;
		}
		navigate("/listings", { replace: true });
	}

	function reject(event: FormEvent<HTMLFormElement>) {
		event.preventDefault();
		const form = new FormData(event.currentTarget);
		void decide("reject", String(form.get("note") ?? ""));
	}

	return (
		<main className="page">
			<Link to="/listings" className="back-link">
				← Review queue
			</Link>
			<div className="review-grid">
				<div className="review-content">
					<header className="detail-heading">
						<div>
							<div className="heading-meta">
								<span className="status-badge warning">In review</span>
								<span>Submitted {formatDateTime(review.submitted_at)}</span>
							</div>
							<h1>{listing.title}</h1>
							<p>
								{listing.category_name_en} · seller @{review.seller_handle}
							</p>
						</div>
					</header>
					{message ? <div className="callout critical">{message}</div> : null}
					<section>
						<div className="section-heading">
							<h2>Photos</h2>
							<span>{listing.media.length} total</span>
						</div>
						<div className="photo-grid">
							{listing.media.map((photo, index) => {
								const src = safeMediaURL(photo.url);
								return (
									<figure key={photo.id}>
										{src ? (
											<img src={src} alt={photo.alt_text || `${listing.title}, photo ${index + 1}`} />
										) : (
											<div className="photo-unavailable">Image unavailable</div>
										)}
										{index === 0 ? <figcaption>Cover</figcaption> : null}
									</figure>
								);
							})}
						</div>
					</section>
					<section className="panel">
						<div className="panel-heading">
							<h2>Listing details</h2>
						</div>
						<dl className="listing-details">
							<Detail label="Price" value={formatPaisa(listing.price_pkr * 100)} />
							<Detail label="Condition" value={conditionLabel(listing.condition)} />
							<Detail label="City" value={humanize(listing.city)} />
							<Detail
								label="Inventory"
								value={
									listing.inventory_mode === "one_of_one"
										? "One of one"
										: `${listing.quantity_total} available`
								}
							/>
							{Object.entries(listing.attributes).map(([key, value]) => (
								<Detail key={key} label={humanize(key)} value={displayValue(value)} />
							))}
						</dl>
						<div className="long-details">
							<Detail label="Description" value={listing.description} />
							<Detail label="Flaws and condition notes" value={listing.flaws || "None disclosed"} />
						</div>
					</section>
				</div>
				<aside className="decision-panel panel">
					<div className="panel-heading">
						<h2>Decision</h2>
						<p>Check photos, description, condition, price, and required item details.</p>
					</div>
					<button
						className="button primary full"
						disabled={pending}
						onClick={() => void decide("approve", "")}
					>
						{pending ? "Saving…" : "Approve and publish"}
					</button>
					<div className="divider" />
					<form onSubmit={reject} className="form-stack compact">
						<label>
							Changes required
							<textarea
								name="note"
								required
								minLength={10}
								maxLength={1000}
								rows={6}
								placeholder="For example: Add a clear photo of the fabric label."
							/>
							<small>The seller sees this message.</small>
						</label>
						<button className="button danger full" disabled={pending}>
							{pending ? "Saving…" : "Reject with feedback"}
						</button>
					</form>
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
function displayValue(value: unknown): string {
	if (Array.isArray(value)) return value.map(String).join(", ");
	if (typeof value === "boolean") return value ? "Yes" : "No";
	if (value === null || value === undefined || value === "") return "—";
	return String(value);
}
