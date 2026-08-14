"use client";

import { useActionState } from "react";
import type { City, SellerKind } from "@/lib/preloved/types";
import { Callout } from "@/ui/callout";
import { ChoiceCard } from "@/ui/choice-card";
import { Divider } from "@/ui/surface";
import { SubmitButton } from "@/ui/submit-button";
import { TermToggle } from "@/ui/term-toggle";
import { IDLE_ACTION_STATE, problemFor } from "@/lib/signup/action-state";
import { FBR_OPTIONS, SELLER_TERM_ORDER, SELLER_TERMS } from "@/lib/signup/registry";
import { registerSeller } from "../actions";
import { CityPicker } from "./city-picker";
import { StorefrontFields } from "./storefront-fields";

/**
 * Stage 2b and 2c on one screen.
 *
 * One page rather than a wizard: everything here is short, and each extra step
 * is another chance for a dropped connection to lose the flow. The API returns
 * every problem at once, so a rejection lands on all the wrong fields together
 * rather than one per round trip.
 */
export function SellerForm({
	kind,
	cities,
	handle,
}: {
	readonly kind: SellerKind;
	readonly cities: readonly City[];
	readonly handle: string;
}) {
	const [state, submit] = useActionState(registerSeller, IDLE_ACTION_STATE);
	const isBoutique = kind === "boutique";

	return (
		<form action={submit} className="space-y-8" noValidate>
			<input type="hidden" name="kind" value={kind} />

			{isBoutique ? (
				<>
					<section className="space-y-4">
						<SectionHeading
							title="Your storefront"
							blurb="Buyers browse this page and search engines index it, so the address should not change later."
						/>
						<StorefrontFields
							nameProblem={problemFor(state, "storefront.name")}
							slugProblem={problemFor(state, "storefront.slug")}
							bioProblem={problemFor(state, "storefront.bio")}
						/>
					</section>
					<Divider />
				</>
			) : null}

			<section className="space-y-4">
				<SectionHeading
					title="Where you ship from"
					blurb="This sets the courier rate and the pickup window. You can sell anywhere in Pakistan from either."
				/>
				<CityPicker cities={cities} problem={problemFor(state, "city")} />
			</section>

			<Divider />

			<section className="space-y-4">
				<SectionHeading
					title="Three things to agree to"
					blurb="Separate on purpose. Each one costs something different if it is broken."
				/>
				<div className="space-y-2.5">
					{SELLER_TERM_ORDER.map((key) => (
						<TermToggle
							key={key}
							term={SELLER_TERMS[key]}
							problem={problemFor(state, SELLER_TERMS[key].field)}
						/>
					))}
				</div>
			</section>

			{isBoutique ? (
				<>
					<Divider />
					<section className="space-y-4">
						<SectionHeading
							title="Tax status"
							blurb="Filer status changes what we withhold. Not sure is a real answer — we will ask again before your first payout."
						/>
						<div className="grid gap-2 sm:grid-cols-3">
							{FBR_OPTIONS.map((option) => (
								<ChoiceCard
									key={option.value}
									name="fbr_status"
									value={option.value}
									label={option.label}
									description={option.hint}
									defaultChecked={option.value === "unsure"}
								/>
							))}
						</div>
					</section>
				</>
			) : null}

			{state.message ? <Callout tone="critical">{state.message}</Callout> : null}

			{state.status === "error" && state.problems && Object.keys(state.problems).length > 1 ? (
				<Callout tone="critical">
					{Object.keys(state.problems).length} things need fixing. They are marked above.
				</Callout>
			) : null}

			<div className="space-y-3">
				<SubmitButton block size="lg" pendingLabel="Setting up selling">
					{isBoutique ? "Open my storefront" : "Start selling"}
				</SubmitButton>
				<p className="text-ink-subtle text-center text-[0.8125rem]">
					You are doing this as <span className="text-ink-muted font-mono">@{handle}</span>. No CNIC or bank
					details yet — those come after your first sale.
				</p>
			</div>
		</form>
	);
}

function SectionHeading({ title, blurb }: { readonly title: string; readonly blurb: string }) {
	return (
		<div className="space-y-1">
			<h2 className="text-ink font-semibold tracking-[-0.01em]">{title}</h2>
			<p className="text-ink-muted">{blurb}</p>
		</div>
	);
}
