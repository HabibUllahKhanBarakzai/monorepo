import { redirect } from "next/navigation";
import { operationsURL } from "@/lib/operations-url";

export default function MaintenanceOrdersRedirect(): never {
	// Preserve the old customer-app bookmark while operations deploys separately.
	redirect(operationsURL("/orders"));
}
