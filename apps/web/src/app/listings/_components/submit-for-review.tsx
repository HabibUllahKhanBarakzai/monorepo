"use client";

import { useRef } from "react";
import type { SubmissionReadiness } from "@/lib/listing/submission";
import { Button } from "@/ui/button";
import { SubmitButton } from "@/ui/submit-button";
import { transitionListing } from "../actions";

export function SubmitForReview({
	listingId,
	readiness,
	isResubmission = false,
}: {
	readonly listingId: string;
	readonly readiness: SubmissionReadiness;
	readonly isResubmission?: boolean;
}) {
	const dialog = useRef<HTMLDialogElement>(null);
	const label = isResubmission ? "Resubmit for review" : "Submit for review";

	return (
		<>
			<Button type="button" variant="secondary" size="sm" onClick={() => dialog.current?.showModal()}>
				{label}
			</Button>
			<dialog
				ref={dialog}
				aria-labelledby="submission-title"
				className="rounded-card border-line bg-raised text-ink shadow-float backdrop:bg-canvas/80 m-auto w-[calc(100%-2rem)] max-w-lg border p-0 backdrop:backdrop-blur-sm"
			>
				<div className="border-line flex items-start justify-between gap-4 border-b px-5 py-4 sm:px-6">
					<div>
						<p className="text-accent font-mono text-[0.6875rem] tracking-[0.12em] uppercase">Final check</p>
						<h2 id="submission-title" className="mt-1 text-xl font-semibold tracking-[-0.02em]">
							{readiness.ready ? "Ready for review" : "A few things are still needed"}
						</h2>
					</div>
					<Button type="button" variant="ghost" size="sm" onClick={() => dialog.current?.close()}>
						Close
					</Button>
				</div>

				<div className="space-y-5 px-5 py-5 sm:px-6">
					<ul className="space-y-3">
						{readiness.checks.map((check) => (
							<li key={check.key} className="border-line rounded-control bg-surface flex gap-3 border p-3.5">
								<span
									aria-hidden="true"
									className={
										check.complete
											? "bg-positive-quiet text-positive rounded-pill flex size-6 shrink-0 items-center justify-center font-semibold"
											: "bg-caution-quiet text-caution rounded-pill flex size-6 shrink-0 items-center justify-center font-semibold"
									}
								>
									{check.complete ? "✓" : "!"}
								</span>
								<div>
									<p className="text-sm font-medium">{check.label}</p>
									<p className="text-ink-muted mt-0.5 text-[0.8125rem]">{check.detail}</p>
								</div>
							</li>
						))}
					</ul>

					{readiness.ready ? (
						<>
							<p className="text-ink-muted text-sm leading-6">
								Your listing will stay private while the Preloved team reviews it. You will see its status
								here.
							</p>
							<form action={transitionListing}>
								<input type="hidden" name="listing_id" value={listingId} />
								<input type="hidden" name="action" value="submit" />
								<SubmitButton block pendingLabel="Submitting for review">
									{label}
								</SubmitButton>
							</form>
						</>
					) : (
						<p className="text-ink-muted text-sm leading-6">
							Close this check, add the missing details, and save the draft before submitting.
						</p>
					)}
				</div>
			</dialog>
		</>
	);
}
