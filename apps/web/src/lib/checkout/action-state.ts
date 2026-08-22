import type { FieldProblem } from "@/lib/preloved/result";

export interface CheckoutActionState {
	readonly status: "idle" | "failed";
	readonly attempt: number;
	readonly message?: string;
	readonly problems?: Readonly<Record<string, FieldProblem>>;
}

export const IDLE_CHECKOUT_ACTION_STATE: CheckoutActionState = { status: "idle", attempt: 0 };
