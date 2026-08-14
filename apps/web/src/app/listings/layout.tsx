import Link from "next/link";
import { redirect } from "next/navigation";
import { currentAccount } from "@/app/signup/actions";
import { Wordmark } from "@/ui/wordmark";

export default async function ListingsLayout({ children }: { readonly children: React.ReactNode }) {
	const account = await currentAccount();
	if (!account) redirect("/signup?next=listings");
	if (!account.seller) redirect("/sell");
	return (
		<div className="bg-canvas min-h-dvh lg:grid lg:grid-cols-[15rem_minmax(0,1fr)]">
			<aside className="border-line bg-sunken hidden border-r p-5 lg:flex lg:flex-col">
				<Wordmark />
				<nav className="mt-10 space-y-1">
					<NavLink href="/listings" label="Listings" active />
					<NavLink href="/" label="Orders" />
					<NavLink href="/" label="Payouts" />
				</nav>
				<div className="border-line mt-auto border-t pt-4">
					<p className="text-ink text-[0.8125rem] font-medium">@{account.handle}</p>
					<p className="text-ink-subtle mt-0.5 text-[0.75rem]">
						{account.seller.storefront?.name ?? "Individual seller"}
					</p>
				</div>
			</aside>
			<div className="min-w-0">
				<header className="border-line bg-canvas/90 sticky top-0 z-20 flex h-16 items-center justify-between border-b px-5 backdrop-blur lg:px-8">
					<div className="lg:hidden">
						<Wordmark />
					</div>
					<p className="text-ink-muted hidden text-[0.8125rem] lg:block">Seller workspace</p>
					<Link
						href="/listings/new"
						className="bg-accent hover:bg-accent-hover text-accent-ink rounded-control px-3 py-2 text-[0.8125rem] font-medium transition-colors"
					>
						New listing
					</Link>
				</header>
				{children}
			</div>
		</div>
	);
}

function NavLink({
	href,
	label,
	active = false,
}: {
	readonly href: string;
	readonly label: string;
	readonly active?: boolean;
}) {
	return (
		<Link
			href={href}
			className={`rounded-control block px-3 py-2 text-[0.8125rem] ${active ? "bg-surface text-ink" : "text-ink-muted hover:bg-surface hover:text-ink"}`}
		>
			{label}
		</Link>
	);
}
