import { useState, type FormEvent } from "react";
import { userMessage } from "@/api/result";
import type { Review } from "@/api/types";
import { formatDateTime } from "@/core/format";
import { useRemoteData } from "@/core/use-remote-data";
import { FailurePanel, LoadingPanel } from "@/ui/remote-panel";
import { listReviews, moderateReview } from "./api";
import { planReviewModeration } from "./planners";

export function ReviewsPage() {
	const { remote, reload } = useRemoteData(listReviews, []);
	if (remote.state === "loading")
		return (
			<main className="page">
				<LoadingPanel label="Loading reviews…" />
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
					<p className="eyebrow">Trust & safety</p>
					<h1>Transaction reviews</h1>
					<p>Every review is tied to one completed purchase. Hide only policy-breaking content.</p>
				</div>
				<span className="count-pill">{remote.data.length} reviews</span>
			</header>
			<div className="form-stack">
				{remote.data.length === 0 ? (
					<section className="empty-state">
						<h2>No reviews yet</h2>
					</section>
				) : (
					remote.data.map((review) => <ReviewCard key={review.id} review={review} reload={reload} />)
				)}
			</div>
		</main>
	);
}

function ReviewCard({ review, reload }: { readonly review: Review; readonly reload: () => void }) {
	const [message, setMessage] = useState<string | null>(null);
	const [pending, setPending] = useState(false);
	async function submit(event: FormEvent<HTMLFormElement>) {
		event.preventDefault();
		const data = new FormData(event.currentTarget);
		const plan = planReviewModeration(
			review.status === "published" ? "hide" : "restore",
			String(data.get("note") ?? ""),
		);
		if (!plan.ok) {
			setMessage(plan.message);
			return;
		}
		setPending(true);
		setMessage(null);
		const result = await moderateReview(review.id, plan.decision);
		setPending(false);
		if (!result.ok) {
			setMessage(userMessage(result.error));
			return;
		}
		reload();
	}
	return (
		<article className="panel">
			<div className="panel-heading">
				<div>
					<p className="eyebrow">
						{review.rating} / 5 · {review.status}
					</p>
					<h2>{review.item_title}</h2>
					<p>
						@{review.reviewer_handle} → @{review.seller_handle} · {formatDateTime(review.created_at)}
					</p>
				</div>
			</div>
			<p>{review.comment || "Rating only"}</p>
			<form className="form-stack compact" onSubmit={submit}>
				<label>
					Moderation reason
					<textarea
						name="note"
						minLength={5}
						maxLength={500}
						required
						placeholder={
							review.status === "published"
								? "Why this review violates policy"
								: "Why this review can be restored"
						}
					/>
				</label>
				{message ? <div className="callout critical">{message}</div> : null}
				<button
					className={`button ${review.status === "published" ? "danger" : "primary"}`}
					disabled={pending}
				>
					{pending ? "Saving…" : review.status === "published" ? "Hide review" : "Restore review"}
				</button>
			</form>
		</article>
	);
}
