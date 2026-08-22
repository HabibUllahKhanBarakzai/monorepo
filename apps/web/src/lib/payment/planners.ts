import type { Result } from "@/lib/preloved/result";
import { invalidError, success } from "@/lib/preloved/result";

export function planPayoutAmount(value: string): Result<number> {
	const amountPkr = Number(value.replaceAll(",", "").trim());
	if (!Number.isSafeInteger(amountPkr) || amountPkr <= 0) {
		return invalidError(
			[{ field: "amount_pkr", code: "invalid", message: "Enter a whole PKR amount greater than zero." }],
			"Enter a whole PKR amount greater than zero.",
		);
	}
	return success(amountPkr * 100);
}
