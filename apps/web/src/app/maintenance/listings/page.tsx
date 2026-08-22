import { redirect } from "next/navigation";
import { operationsURL } from "@/lib/operations-url";

export default function MaintenanceListingsRedirect(): never {
	redirect(operationsURL("/listings"));
}
