export type NotificationStreamPlan =
	| { readonly action: "update"; readonly unreadCount: number }
	| { readonly action: "ignore"; readonly reason: "malformed" | "invalid_count" };

/** Normalize an untrusted SSE payload before it reaches React state. */
export function planNotificationStreamEvent(raw: string): NotificationStreamPlan {
	let value: unknown;
	try {
		value = JSON.parse(raw);
	} catch {
		return { action: "ignore", reason: "malformed" };
	}
	if (typeof value !== "object" || value === null) return { action: "ignore", reason: "malformed" };
	const count = (value as Record<string, unknown>).unread_count;
	if (typeof count !== "number" || !Number.isSafeInteger(count) || count < 0) {
		return { action: "ignore", reason: "invalid_count" };
	}
	return { action: "update", unreadCount: count };
}

export type NotificationDestinationPlan =
	| { readonly action: "redirect"; readonly destination: string }
	| { readonly action: "refuse"; readonly reason: "unsafe_destination" };

/** Accept only application-authored resource routes; notification data is still network input. */
export function planNotificationDestination(raw: string): NotificationDestinationPlan {
	const destination = raw.trim();
	if (!/^\/(offers|listings\/offers|purchases|listings\/orders)\/[0-9a-f-]{36}$/.test(destination)) {
		return { action: "refuse", reason: "unsafe_destination" };
	}
	return { action: "redirect", destination };
}
