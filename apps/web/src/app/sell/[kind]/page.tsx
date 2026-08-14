import type { Metadata } from "next";
import Link from "next/link";
import { notFound, redirect } from "next/navigation";
import { listCities } from "@/lib/preloved/client.server";
import { isSellerKind, SELLER_KINDS, SELLER_KIND_ORDER } from "@/lib/signup/registry";
import { Callout } from "@/ui/callout";
import { Panel, PanelHeader } from "@/ui/surface";
import { currentAccount } from "../../signup/actions";
import { SellerForm } from "../_components/seller-form";

/** Both kinds are known at build time, so neither page waits on a dynamic segment. */
export function generateStaticParams() {
	return SELLER_KIND_ORDER.map((kind) => ({ kind }));
}

export async function generateMetadata({
	params,
}: {
	readonly params: Promise<{ kind: string }>;
}): Promise<Metadata> {
	const { kind } = await params;
	return { title: isSellerKind(kind) ? SELLER_KINDS[kind].label : "Start selling" };
}

export default async function SellerRegistrationPage({
	params,
}: {
	readonly params: Promise<{ kind: string }>;
}) {
	const { kind } = await params;
	if (!isSellerKind(kind)) {
		notFound();
	}

	const account = await currentAccount();
	if (!account) {
		redirect("/signup?next=sell");
	}
	if (account.handle === null) {
		redirect("/signup/handle?next=sell");
	}
	if (account.seller !== null) {
		redirect("/sell/done");
	}

	// Fetched on the server so the city list is in the first HTML payload. A
	// client-side fetch here would leave the longest control on the page empty
	// for a second on a 3G connection.
	const cities = await listCities();
	if (!cities.ok) {
		// Failing closed: the city drives courier serviceability, and a form that
		// cannot offer a valid city can only produce a 422.
		return (
			<Panel>
				<PanelHeader
					title="We could not load the city list"
					blurb="Selling needs a city to quote courier rates against. Try again in a moment."
				/>
				<Callout tone="critical">
					<Link href={SELLER_KINDS[kind].path} className="font-medium underline underline-offset-4">
						Reload this page
					</Link>
				</Callout>
			</Panel>
		);
	}

	const profile = SELLER_KINDS[kind];

	return (
		<div className="space-y-6">
			<Panel>
				<PanelHeader
					title={kind === "boutique" ? "Set up your boutique" : "Start selling"}
					blurb={profile.tagline}
				/>
				<SellerForm kind={kind} cities={cities.data} handle={account.handle} />
			</Panel>

			<p className="text-ink-subtle text-center text-[0.8125rem]">
				<Link
					href="/sell"
					className="rounded-control text-ink-muted hover:text-ink focus-visible:ring-ring underline-offset-4 transition-colors hover:underline focus-visible:ring-2 focus-visible:outline-none"
				>
					{kind === "boutique" ? "I am selling as an individual" : "I am a boutique"}
				</Link>
			</p>
		</div>
	);
}
