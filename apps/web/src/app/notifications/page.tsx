import { redirect } from "next/navigation";
import { MarketplaceShell } from "@/app/_components/marketplace-shell";
import { currentAccount } from "@/app/signup/actions";
import { listListingCategories, listNotifications } from "@/lib/preloved/client.server";
import { readSessionToken } from "@/lib/preloved/session.server";
import { Callout } from "@/ui/callout";
import { openNotification, readAllNotifications } from "./actions";

export default async function NotificationsPage({
	searchParams,
}: {
	readonly searchParams: Promise<{ error?: string; saved?: string }>;
}) {
	const [session, account, categoriesResult, query] = await Promise.all([
		readSessionToken(),
		currentAccount(),
		listListingCategories(),
		searchParams,
	]);
	if (!session || !account) redirect("/signup?next=browse");
	const result = await listNotifications(session);
	return (
		<MarketplaceShell account={account} categories={categoriesResult.ok ? categoriesResult.data : []}>
			<main className="mx-auto max-w-3xl px-5 py-10">
				<header className="flex flex-wrap items-end justify-between gap-4">
					<div>
						<p className="text-accent font-mono text-xs tracking-[0.14em] uppercase">Updates</p>
						<h1 className="text-ink mt-2 text-3xl font-semibold tracking-[-0.04em]">Notifications</h1>
					</div>
					{result.ok && result.data.unread_count > 0 ? (
						<form action={readAllNotifications}>
							<button className="text-accent text-sm font-medium">Mark all as read</button>
						</form>
					) : null}
				</header>
				{query.error ? (
					<Callout tone="critical" className="mt-5">
						That notification could not be opened.
					</Callout>
				) : null}
				{query.saved ? (
					<Callout tone="positive" className="mt-5">
						All notifications marked as read.
					</Callout>
				) : null}
				{!result.ok ? (
					<Callout tone="critical" className="mt-7">
						Notifications could not be loaded.
					</Callout>
				) : result.data.notifications.length === 0 ? (
					<div className="border-line bg-surface rounded-card mt-7 border p-10 text-center">
						<h2 className="text-ink font-semibold">Nothing new yet</h2>
						<p className="text-ink-muted mt-2 text-sm">Offer and order updates will appear here.</p>
					</div>
				) : (
					<div className="border-line bg-surface rounded-card shadow-raised mt-7 overflow-hidden border">
						{result.data.notifications.map((item) => (
							<form key={item.id} action={openNotification} className="border-line border-b last:border-b-0">
								<input type="hidden" name="notification_id" value={item.id} />
								<input type="hidden" name="destination" value={item.destination} />
								<button className="hover:bg-raised flex w-full items-start gap-3 p-5 text-left transition-colors">
									<span
										className={`mt-1.5 size-2 shrink-0 rounded-full ${item.read_at ? "bg-line-strong" : "bg-accent"}`}
									/>
									<span className="min-w-0 flex-1">
										<strong className="text-ink block text-sm">{item.title}</strong>
										<span className="text-ink-muted mt-1 block text-sm leading-6">{item.body}</span>
										<time className="text-ink-subtle mt-2 block text-xs" dateTime={item.created_at}>
											{new Intl.DateTimeFormat("en-PK", { dateStyle: "medium", timeStyle: "short" }).format(
												new Date(item.created_at),
											)}
										</time>
									</span>
								</button>
							</form>
						))}
					</div>
				)}
			</main>
		</MarketplaceShell>
	);
}
