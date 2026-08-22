import type { OrderStatus } from "@/api/types";
import { ORDER_STATUS } from "@/orders/registry";

export function StatusBadge({ status }: { readonly status: OrderStatus }) {
	const definition = ORDER_STATUS[status];
	return <span className={`status-badge ${definition.tone}`}>{definition.label}</span>;
}
