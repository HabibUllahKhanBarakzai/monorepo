"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";

const SELLER_NAVIGATION = [
	{ href: "/listings", label: "Listings", matches: (path: string) => path === "/listings" },
	{
		href: "/listings/offers",
		label: "Offers",
		matches: (path: string) => path.startsWith("/listings/offers"),
	},
	{
		href: "/listings/orders",
		label: "Orders",
		matches: (path: string) => path.startsWith("/listings/orders"),
	},
	{
		href: "/listings/payouts",
		label: "Payouts",
		matches: (path: string) => path.startsWith("/listings/payouts"),
	},
] as const;

export function SellerNav() {
	const pathname = usePathname();
	return (
		<nav className="mt-10 space-y-1">
			{SELLER_NAVIGATION.map((item) => {
				const active = item.matches(pathname);
				return (
					<Link
						key={item.href}
						href={item.href}
						aria-current={active ? "page" : undefined}
						className={`rounded-control block px-3 py-2 text-[0.8125rem] ${
							active ? "bg-surface text-ink" : "text-ink-muted hover:bg-surface hover:text-ink"
						}`}
					>
						{item.label}
					</Link>
				);
			})}
		</nav>
	);
}
