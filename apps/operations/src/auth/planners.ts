export type PhonePlan =
	| { readonly ok: true; readonly phone: string }
	| { readonly ok: false; readonly message: string };

export type CodePlan =
	| { readonly ok: true; readonly code: string }
	| { readonly ok: false; readonly message: string };

export function planPhone(rawPhone: string): PhonePlan {
	const phone = rawPhone.trim();
	if (phone.length < 10) return { ok: false, message: "Enter a valid Pakistani mobile number." };
	return { ok: true, phone };
}

export function planCode(rawCode: string): CodePlan {
	const code = rawCode.replace(/\D/g, "");
	if (code.length !== 6) return { ok: false, message: "Enter all six digits." };
	return { ok: true, code };
}
