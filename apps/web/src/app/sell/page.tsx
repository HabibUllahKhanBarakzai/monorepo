import type { Metadata } from "next";
import Link from "next/link";
import { redirect } from "next/navigation";
import { currentAccount } from "../signup/actions";
import { SELLER_KINDS, SELLER_KIND_ORDER } from "@/lib/signup/registry";
import { Callout } from "@/ui/callout";
import { Panel, PanelHeader } from "@/ui/surface";

export const metadata: Metadata = {
	title: "Start selling",
};

/**
 * The one fork in the seller flow.
 *
 * Presented as a choice about how you sell, not as an account type — the
 * distinction is presentation and a few limits, and a boutique and a solo seller
 * share every rule that touches money.
 */
export default async function SellerKindPage() {
	const account = await currentAccount();

	// Signup is never forked at Stage 1: someone who arrives here signed out goes
	// through the ordinary account flow and comes back with the intent intact.
	if (!account) {
		redirect("/signup?next=sell");
	}
	if (account.handle === null) {
		redirect("/signup/handle?next=sell");
	}
	if (account.seller !== null) {
		redirect("/sell/done");
	}

	return (
		<div className="space-y-6">
			<Panel>
				<PanelHeader
					title="How do you want to sell?"
					blurb="You can change this later, and either way it stays the same account."
				/>

				<div className="space-y-3">
					{SELLER_KIND_ORDER.map((key) => {
						const profile = SELLER_KINDS[key];

						return (
							<Link
								key={key}
								href={profile.path}
								className="group rounded-card border-line bg-surface hover:border-accent-line hover:bg-raised hover:shadow-accent focus-visible:ring-ring focus-visible:ring-offset-canvas block border p-5 transition-[border-color,background-color,box-shadow] duration-[var(--tempo-quick)] ease-[var(--ease-out)] focus-visible:ring-2 focus-visible:ring-offset-2 focus-visible:outline-none"
							>
								<div className="flex items-start justify-between gap-4">
									<div className="min-w-0">
										<h2 className="text-ink font-semibold tracking-[-0.01em]">{profile.label}</h2>
										<p className="text-ink-muted mt-0.5">{profile.tagline}</p>
									</div>
									<svg
										viewBox="0 0 16 16"
										fill="none"
										aria-hidden="true"
										className="text-ink-subtle group-hover:text-accent mt-1 size-4 shrink-0 transition-transform duration-[var(--tempo-quick)] ease-[var(--ease-out)] group-hover:translate-x-0.5"
									>
										<path
											d="m6 3.5 4.5 4.5L6 12.5"
											stroke="currentColor"
											strokeWidth="1.8"
											strokeLinecap="round"
											strokeLinejoin="round"
										/>
									</svg>
								</div>

								<ul className="mt-3 space-y-1.5">
									{profile.points.map((point) => (
										<li key={point} className="text-ink-muted flex gap-2 text-[0.8125rem]">
											<svg
												viewBox="0 0 12 12"
												fill="none"
												aria-hidden="true"
												className="text-accent mt-1 size-3 shrink-0"
											>
												<path
													d="M2.5 6.2 4.8 8.5 9.5 3.8"
													stroke="currentColor"
													strokeWidth="1.8"
													strokeLinecap="round"
													strokeLinejoin="round"
												/>
											</svg>
											{point}
										</li>
									))}
								</ul>
							</Link>
						);
					})}
				</div>
			</Panel>

			<Callout tone="neutral">
				Nothing about payouts yet. We ask for your CNIC and where to send money after your first sale, not
				before.
			</Callout>
		</div>
	);
}
