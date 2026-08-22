"use server";

import { revalidatePath } from "next/cache";
import { redirect } from "next/navigation";
import { planNotificationDestination } from "@/lib/notification/planners";
import { markAllNotificationsRead, markNotificationRead } from "@/lib/preloved/client.server";
import { readSessionToken } from "@/lib/preloved/session.server";

export async function openNotification(form: FormData): Promise<never> {
	const id = String(form.get("notification_id") ?? "").trim();
	const destination = planNotificationDestination(String(form.get("destination") ?? ""));
	if (destination.action === "refuse") redirect("/notifications?error=invalid_destination");
	const session = await readSessionToken();
	if (!session) redirect("/signup?next=browse");
	const result = await markNotificationRead(session, id);
	if (!result.ok) redirect("/notifications?error=mark_failed");
	revalidatePath("/notifications");
	redirect(destination.destination);
}

export async function readAllNotifications(): Promise<never> {
	const session = await readSessionToken();
	if (!session) redirect("/signup?next=browse");
	const result = await markAllNotificationsRead(session);
	if (!result.ok) redirect("/notifications?error=mark_failed");
	revalidatePath("/notifications");
	redirect("/notifications?saved=1");
}
