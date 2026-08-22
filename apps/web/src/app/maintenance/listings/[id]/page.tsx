import { redirect } from "next/navigation";
import { operationsURL } from "@/lib/operations-url";

export default async function MaintenanceListingRedirect({
	params,
}: {
	readonly params: Promise<{ id: string }>;
}): Promise<never> {
	const { id } = await params;
	redirect(operationsURL(`/listings/${encodeURIComponent(id)}`));
}
