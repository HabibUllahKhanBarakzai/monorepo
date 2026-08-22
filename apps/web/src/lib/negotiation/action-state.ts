import type { FieldProblem } from "@/lib/preloved/result";

export interface OfferActionState {
	readonly status: "idle" | "failed";
	readonly attempt: number;
	readonly message?: string;
	readonly problems?: Readonly<Record<string, FieldProblem>>;
}

export const IDLE_OFFER_ACTION_STATE: OfferActionState = { status: "idle", attempt: 0 };
