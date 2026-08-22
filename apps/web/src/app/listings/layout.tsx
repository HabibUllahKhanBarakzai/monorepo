import Link from "next/link";
import { redirect } from "next/navigation";
import { currentAccount } from "@/app/signup/actions";
import { Wordmark } from "@/ui/wordmark";
import { SellerNav } from "./_components/seller-nav";
import { NotificationBell } from "@/app/_components/notification-bell";
import { fetchUnreadNotificationCount } from "@/lib/preloved/client.server";
import { readSessionToken } from "@/lib/preloved/session.server";

export default async function ListingsLayout({ children }: { readonly children: React.ReactNode }) {
	const account = await currentAccount();
	if (!account) redirect("/signup?next=listings");
	if (!account.seller) redirect("/sell");
	const session = await readSessionToken();
	const unreadResult = session ? await fetchUnreadNotificationCount(session) : null;
	const unreadCount = unreadResult?.ok ? unreadResult.data : 0;
	return (
		<div className="bg-canvas min-h-dvh lg:grid lg:grid-cols-[15rem_minmax(0,1fr)]">
			<aside className="border-line bg-sunken hidden border-r p-5 lg:flex lg:flex-col">
				<Wordmark />
				<SellerNav />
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
					<div className="flex items-center gap-2">
						<NotificationBell key={unreadCount} initialUnreadCount={unreadCount} />
						<Link
							href="/listings/new"
							className="bg-accent hover:bg-accent-hover text-accent-ink rounded-control px-3 py-2 text-[0.8125rem] font-medium transition-colors"
						>
							New listing
						</Link>
					</div>
				</header>
				{children}
			</div>
		</div>
	);
}
