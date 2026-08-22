import { redirect } from "next/navigation";
import { operationsURL } from "@/lib/operations-url";

export default function MaintenanceRedirect(): never {
	redirect(operationsURL("/orders"));
}
