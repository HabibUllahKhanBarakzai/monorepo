"use client";

import { useActionState } from "react";
import { IDLE_REVIEW_STATE, submitReviewAction } from "./review-actions";

export function ReviewForm({ orderId }: { readonly orderId: string }) {
	const [state, action, pending] = useActionState(submitReviewAction, IDLE_REVIEW_STATE);
	return (
		<section className="border-line bg-surface rounded-card border p-6">
			<h2 className="text-ink font-semibold">Review this seller</h2>
			<p className="text-ink-muted mt-2 text-sm">Only completed purchases can create a verified review.</p>
			<form action={action} className="mt-5 grid gap-4">
				<input type="hidden" name="order_id" value={orderId} />
				<fieldset>
					<legend className="text-ink text-sm font-medium">Rating</legend>
					<div className="mt-2 flex gap-2">
						{[1, 2, 3, 4, 5].map((rating) => (
							<label key={rating} className="cursor-pointer">
								<input className="peer sr-only" type="radio" name="rating" value={rating} required />
								<span className="border-line peer-checked:border-accent peer-checked:bg-accent-quiet peer-checked:text-accent inline-flex size-10 items-center justify-center rounded-full border">
									{rating}
								</span>
							</label>
						))}
					</div>
				</fieldset>
				<label className="text-ink text-sm font-medium">
					Comment (optional)
					<textarea
						name="comment"
						maxLength={1000}
						className="border-line bg-canvas mt-2 min-h-24 w-full rounded-lg border p-3 font-normal"
						placeholder="What should another buyer know?"
					/>
				</label>
				<label className="text-ink-muted flex items-center gap-2 text-sm">
					<input type="checkbox" name="show_handle" /> Show my username with this review
				</label>
				{state.message ? (
					<p
						role="status"
						className={`text-sm ${state.status === "error" ? "text-critical" : "text-positive"}`}
					>
						{state.message}
					</p>
				) : null}
				<button
					disabled={pending}
					className="bg-accent text-on-accent rounded-lg px-5 py-3 text-sm font-semibold disabled:opacity-60"
				>
					{pending ? "Publishing…" : "Publish verified review"}
				</button>
			</form>
		</section>
	);
}
