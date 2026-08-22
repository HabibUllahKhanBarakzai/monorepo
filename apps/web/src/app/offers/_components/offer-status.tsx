import type { NegotiationStatus } from "@/lib/preloved/types";
import { NEGOTIATION_STATUS } from "@/lib/negotiation/registry";

export function OfferStatus({ status }: { readonly status: NegotiationStatus }) {
	const tone =
		status === "accepted" || status === "purchased"
			? "bg-positive-quiet text-positive"
			: status === "active"
				? "bg-caution-quiet text-caution"
				: status === "rejected" || status === "unavailable"
					? "bg-critical-quiet text-critical"
					: "bg-sunken text-ink-muted";
	return (
		<span className={`rounded-pill inline-flex px-2.5 py-1 text-xs font-medium ${tone}`}>
			{NEGOTIATION_STATUS[status].label}
		</span>
	);
}
