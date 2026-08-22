import type { ModerationDecision } from "@/api/types";

export type ModerationPlan =
	| { readonly ok: true; readonly decision: ModerationDecision }
	| { readonly ok: false; readonly message: string };

export function planModerationDecision(rawDecision: string, rawNote: string): ModerationPlan {
	const note = rawNote.trim().replace(/\s+/g, " ");
	if (rawDecision === "approve") return { ok: true, decision: { decision: "approve", note: "" } };
	if (rawDecision !== "reject") return { ok: false, message: "Choose approve or reject." };
	if (note.length < 10 || note.length > 1000)
		return { ok: false, message: "Explain the required changes in 10 to 1,000 characters." };
	return { ok: true, decision: { decision: "reject", note } };
}

export function safeMediaURL(rawURL: string): string | null {
	try {
		const url = new URL(rawURL, window.location.origin);
		return url.protocol === "http:" || url.protocol === "https:" ? url.href : null;
	} catch {
		return null;
	}
}
