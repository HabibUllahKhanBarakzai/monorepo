import { redirect } from "next/navigation";
import { operationsURL } from "@/lib/operations-url";

export default async function MaintenanceOrderRedirect({
	params,
}: {
	readonly params: Promise<{ id: string }>;
}): Promise<never> {
	const { id } = await params;
	redirect(operationsURL(`/orders/${encodeURIComponent(id)}`));
}
