"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { planNotificationStreamEvent } from "@/lib/notification/planners";

export function NotificationBell({ initialUnreadCount }: { readonly initialUnreadCount: number }) {
	const [unreadCount, setUnreadCount] = useState(initialUnreadCount);
	useEffect(() => {
		const stream = new EventSource("/api/notifications/stream");
		const update = (event: MessageEvent<string>) => {
			const plan = planNotificationStreamEvent(event.data);
			if (plan.action === "update") setUnreadCount(plan.unreadCount);
		};
		stream.addEventListener("sync", update as EventListener);
		stream.addEventListener("notification", update as EventListener);
		return () => stream.close();
	}, []);
	return (
		<Link
			href="/notifications"
			className="text-ink-muted hover:bg-surface hover:text-ink focus-visible:ring-ring relative grid size-9 place-items-center rounded-full transition-colors focus-visible:ring-2 focus-visible:outline-none"
			aria-label={unreadCount > 0 ? `${unreadCount} unread notifications` : "Notifications"}
		>
			<svg viewBox="0 0 24 24" fill="none" className="size-5" aria-hidden="true">
				<path
					d="M6.5 9a5.5 5.5 0 0 1 11 0c0 6 2.5 6 2.5 7.5H4C4 15 6.5 15 6.5 9Z"
					stroke="currentColor"
					strokeWidth="1.7"
				/>
				<path d="M10 19a2.25 2.25 0 0 0 4 0" stroke="currentColor" strokeWidth="1.7" strokeLinecap="round" />
			</svg>
			{unreadCount > 0 ? (
				<span className="bg-critical text-accent-ink absolute -top-0.5 -right-0.5 grid min-w-4 place-items-center rounded-full px-1 font-mono text-[0.625rem] leading-4">
					{unreadCount > 99 ? "99+" : unreadCount}
				</span>
			) : null}
		</Link>
	);
}
