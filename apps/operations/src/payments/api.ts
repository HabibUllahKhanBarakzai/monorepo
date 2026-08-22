import { request } from "@/api/client";
import type {
	BuyerRefund,
	MaintenanceSellerPayout,
	ManualPaymentDecision,
	ManualPaymentQueues,
} from "@/api/types";

export function listManualPayments() {
	return request<ManualPaymentQueues>({ method: "GET", path: "/v1/maintenance/payments", retryable: true });
}

export function decidePayout(id: string, decision: ManualPaymentDecision) {
	return request<MaintenanceSellerPayout>({
		method: "POST",
		path: `/v1/maintenance/payouts/${encodeURIComponent(id)}`,
		body: decision,
	});
}

export function decideRefund(id: string, decision: ManualPaymentDecision) {
	return request<BuyerRefund>({
		method: "POST",
		path: `/v1/maintenance/refunds/${encodeURIComponent(id)}`,
		body: decision,
	});
}
