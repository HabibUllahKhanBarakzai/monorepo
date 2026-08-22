import { ORDER_STATUS, orderStatusClass } from "@/lib/order/registry";
import type { OrderStatus as Status } from "@/lib/preloved/types";

export function OrderStatus({ status }: { readonly status: Status }) {
	return (
		<span className={`${orderStatusClass(status)} rounded-full px-2.5 py-1 text-xs font-semibold`}>
			{ORDER_STATUS[status].label}
		</span>
	);
}
