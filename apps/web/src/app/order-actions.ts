"use server";

import { revalidatePath } from "next/cache";
import { redirect } from "next/navigation";
import { planOrderAction, type OrderActor } from "@/lib/order/planners";
import { actOnBuyerOrder, actOnSellerOrder } from "@/lib/preloved/client.server";
import { readSessionToken } from "@/lib/preloved/session.server";

export async function buyerOrderAction(form: FormData): Promise<never> {
	return run("buyer", form);
}

export async function sellerOrderAction(form: FormData): Promise<never> {
	return run("seller", form);
}

async function run(actor: OrderActor, form: FormData): Promise<never> {
	const plan = planOrderAction(actor, form);
	const base = actor === "buyer" ? "/purchases" : "/listings/orders";
	if (!plan.ok) redirect(`${base}?error=${encodeURIComponent(plan.message)}`);
	const session = await readSessionToken();
	if (!session) redirect(`/signup?next=${encodeURIComponent(base)}`);

	const result =
		actor === "buyer"
			? await actOnBuyerOrder(session, plan.orderId, plan.action)
			: await actOnSellerOrder(session, plan.orderId, plan.action);
	if (!result.ok)
		redirect(`${base}/${encodeURIComponent(plan.orderId)}?error=${encodeURIComponent(result.error.message)}`);
	revalidatePath(base);
	revalidatePath(`${base}/${plan.orderId}`);
	redirect(`${base}/${encodeURIComponent(plan.orderId)}?saved=1`);
}
