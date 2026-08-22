import { request } from "@/api/client";
import type { Order, OrderAction, OrderStatus } from "@/api/types";

export async function listOperationsOrders(status?: OrderStatus) {
	const query = status ? `?status=${encodeURIComponent(status)}` : "";
	const result = await request<{ orders: readonly Order[] }>({
		method: "GET",
		path: `/v1/maintenance/orders${query}`,
		retryable: true,
	});
	return result.ok ? { ok: true as const, data: result.data.orders } : result;
}

export function fetchOperationsOrder(orderId: string) {
	return request<Order>({
		method: "GET",
		path: `/v1/maintenance/orders/${encodeURIComponent(orderId)}`,
		retryable: true,
	});
}

export function updateOperationsOrder(orderId: string, action: OrderAction) {
	return request<Order>({
		method: "POST",
		path: `/v1/maintenance/orders/${encodeURIComponent(orderId)}`,
		body: action,
	});
}
