import Link from "next/link";
import type { ReactNode } from "react";
import type { ListingCategory, SelfUser } from "@/lib/preloved/types";
import { operationsURL } from "@/lib/operations-url";
import { buttonVariants } from "@/ui/button";
import { Wordmark } from "@/ui/wordmark";
import { fetchUnreadNotificationCount } from "@/lib/preloved/client.server";
import { readSessionToken } from "@/lib/preloved/session.server";
import { NotificationBell } from "./notification-bell";

interface MarketplaceShellProps {
	readonly account: SelfUser | null;
	readonly categories: readonly ListingCategory[];
	readonly children: ReactNode;
}

export async function MarketplaceShell({ account, categories, children }: MarketplaceShellProps) {
	const sellHref = account?.seller ? "/listings/new" : account ? "/sell" : "/signup?next=sell";
	const session = account ? await readSessionToken() : null;
	const unreadResult = session ? await fetchUnreadNotificationCount(session) : null;
	const unreadCount = unreadResult?.ok ? unreadResult.data : 0;
	return (
		<div className="bg-canvas min-h-dvh">
			<header className="bg-canvas/95 border-line sticky top-0 z-40 border-b backdrop-blur-md">
				<div className="mx-auto flex h-16 max-w-[1440px] items-center gap-4 px-4 sm:px-6 lg:px-8">
					<Wordmark className="shrink-0" />
					<form action="/search" className="relative mx-auto hidden w-full max-w-xl sm:block">
						<label htmlFor="marketplace-search" className="sr-only">
							Search preloved fashion
						</label>
						<svg
							className="text-ink-subtle absolute top-1/2 left-3 size-4 -translate-y-1/2"
							viewBox="0 0 24 24"
							fill="none"
							aria-hidden="true"
						>
							<circle cx="11" cy="11" r="7" stroke="currentColor" strokeWidth="1.8" />
							<path d="m16 16 4 4" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" />
						</svg>
						<input
							id="marketplace-search"
							name="ai"
							placeholder="Ask AI for a piece, occasion or budget"
							className="bg-surface text-ink placeholder:text-ink-subtle focus:border-accent rounded-control border-line h-10 w-full border pr-4 pl-10 transition-colors outline-none"
						/>
					</form>
					<nav className="ml-auto flex shrink-0 items-center gap-1" aria-label="Account">
						{account?.staff_role === "admin" ? (
							<a href={operationsURL("/orders")} className={buttonVariants({ variant: "ghost", size: "sm" })}>
								Review
							</a>
						) : null}
						{account ? (
							<Link href="/offers" className={buttonVariants({ variant: "ghost", size: "sm" })}>
								Offers
							</Link>
						) : null}
						{account ? <NotificationBell key={unreadCount} initialUnreadCount={unreadCount} /> : null}
						{account ? (
							<Link
								href={account.seller ? "/listings" : "/signup"}
								className="text-ink-muted hover:text-ink hidden px-2 font-mono text-xs md:block"
							>
								@{account.handle}
							</Link>
						) : (
							<Link href="/signup" className={buttonVariants({ variant: "ghost", size: "sm" })}>
								Sign in
							</Link>
						)}
						<Link href={sellHref} className={buttonVariants({ size: "sm" })}>
							Sell item
						</Link>
					</nav>
				</div>
				<div className="border-line border-t sm:hidden">
					<form action="/search" className="relative px-4 py-2">
						<label htmlFor="marketplace-search-mobile" className="sr-only">
							Search preloved fashion
						</label>
						<input
							id="marketplace-search-mobile"
							name="ai"
							placeholder="Ask AI for preloved fashion"
							className="bg-surface rounded-control border-line h-10 w-full border px-3 outline-none"
						/>
					</form>
				</div>
				<nav
					className="mx-auto flex max-w-[1440px] gap-6 overflow-x-auto px-4 sm:px-6 lg:px-8"
					aria-label="Categories"
				>
					<Link
						href="/search"
						className="text-ink border-accent shrink-0 border-b-2 py-3 text-xs font-medium"
					>
						Browse all
					</Link>
					{categories.slice(0, 8).map((category) => (
						<Link
							key={category.id}
							href={`/search?mode=filters&category=${encodeURIComponent(category.slug)}`}
							className="text-ink-muted hover:text-ink shrink-0 border-b-2 border-transparent py-3 text-xs font-medium transition-colors"
						>
							{category.name_en}
						</Link>
					))}
				</nav>
			</header>
			{children}
			<MarketplaceFooter categories={categories} />
		</div>
	);
}

function MarketplaceFooter({ categories }: { readonly categories: readonly ListingCategory[] }) {
	return (
		<footer className="border-line bg-sunken mt-20 border-t">
			<div className="mx-auto grid max-w-[1440px] gap-10 px-4 py-12 sm:grid-cols-3 sm:px-6 lg:px-8">
				<div>
					<Wordmark />
					<p className="text-ink-muted mt-4 max-w-xs text-sm">
						Good fashion deserves another life. Buy and sell safely across Pakistan.
					</p>
				</div>
				<div>
					<p className="text-ink text-xs font-semibold tracking-[0.14em] uppercase">Browse</p>
					<div className="mt-4 flex flex-wrap gap-x-4 gap-y-2">
						{categories.slice(0, 8).map((category) => (
							<Link
								className="text-ink-muted hover:text-ink text-sm"
								key={category.id}
								href={`/search?mode=filters&category=${encodeURIComponent(category.slug)}`}
							>
								{category.name_en}
							</Link>
						))}
					</div>
				</div>
				<div>
					<p className="text-ink text-xs font-semibold tracking-[0.14em] uppercase">Preloved</p>
					<div className="text-ink-muted mt-4 flex flex-col gap-2 text-sm">
						<Link href="/signup?next=sell">Sell an item</Link>
						<Link href="/search">Browse marketplace</Link>
						<span>Protected payments</span>
						<span>Delivery across Pakistan</span>
					</div>
				</div>
			</div>
			<div className="text-ink-subtle border-line mx-auto max-w-[1440px] border-t px-4 py-5 text-xs sm:px-6 lg:px-8">
				© {new Date().getFullYear()} Preloved Pakistan
			</div>
		</footer>
	);
}
