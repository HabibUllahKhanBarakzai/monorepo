import type { Metadata } from "next";
import Link from "next/link";
import { redirect } from "next/navigation";
import { storefrontUrl } from "@/lib/signup/planners";
import { Callout } from "@/ui/callout";
import { Divider, Panel, PanelHeader } from "@/ui/surface";
import { buttonVariants } from "@/ui/button";
import { currentAccount } from "../../signup/actions";

export const metadata: Metadata = {
	title: "You can sell now",
};

/**
 * What is unlocked, and what is not.
 *
 * The four verification axes are independent, and this is the screen where that
 * stops being an implementation detail: a seller who can list but cannot
 * withdraw needs to know that now, not on the Friday she makes her first sale.
 */
export default async function SellingReadyPage() {
	const account = await currentAccount();
	if (!account) {
		redirect("/signup?next=sell");
	}
	if (account.seller === null) {
		redirect("/sell");
	}

	const seller = account.seller;
	const storefront = seller.storefront;

	return (
		<div className="space-y-6">
			<Panel>
				<div className="rounded-pill bg-positive-quiet mb-6 flex size-10 items-center justify-center">
					<svg viewBox="0 0 16 16" fill="none" aria-hidden="true" className="text-positive size-5">
						<path
							d="M3.5 8.4 6.6 11.5 12.5 5"
							stroke="currentColor"
							strokeWidth="2"
							strokeLinecap="round"
							strokeLinejoin="round"
						/>
					</svg>
				</div>

				<PanelHeader
					title={storefront ? `${storefront.name} is live` : "You can start listing"}
					blurb={
						storefront
							? "Your storefront is published. Listings go through a quick review before they appear."
							: "Listings go through a quick review before they appear in search."
					}
				/>

				{storefront ? (
					<Callout tone="accent" className="mb-6">
						<span className="font-mono">{storefrontUrl(storefront.slug)}</span>
					</Callout>
				) : null}

				<dl className="space-y-3">
					<Unlocked label="Create and publish listings" />
					<Unlocked label={`Ship from ${seller.city}`} />
					<Pending label="Cash on delivery" detail="Unlocks after your first prepaid order is delivered." />
					<Pending
						label="Withdraw your earnings"
						detail="Add your payout details after your first sale and operations sends the transfer."
					/>
				</dl>

				<Divider className="my-6" />

				<Link href="/listings/new" className={buttonVariants({ block: true, size: "lg" })}>
					Create your first listing
				</Link>
			</Panel>
		</div>
	);
}

function Unlocked({ label }: { readonly label: string }) {
	return (
		<div className="flex items-start gap-2.5">
			<svg viewBox="0 0 16 16" fill="none" aria-hidden="true" className="text-positive mt-0.5 size-4">
				<path
					d="M3.5 8.4 6.6 11.5 12.5 5"
					stroke="currentColor"
					strokeWidth="1.8"
					strokeLinecap="round"
					strokeLinejoin="round"
				/>
			</svg>
			<dt className="text-ink">{label}</dt>
		</div>
	);
}

function Pending({ label, detail }: { readonly label: string; readonly detail: string }) {
	return (
		<div className="flex items-start gap-2.5">
			<svg viewBox="0 0 16 16" fill="none" aria-hidden="true" className="text-ink-subtle mt-0.5 size-4">
				<circle cx="8" cy="8" r="6" stroke="currentColor" strokeWidth="1.6" />
				<path d="M8 5v3.2l2 1.3" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" />
			</svg>
			<div className="min-w-0">
				<dt className="text-ink-muted">{label}</dt>
				<dd className="text-ink-subtle text-[0.8125rem]">{detail}</dd>
			</div>
		</div>
	);
}
