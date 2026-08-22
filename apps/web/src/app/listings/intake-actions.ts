"use server";

import {
	createListingIntakeSession,
	createListingIntakeTurn,
	fetchListingIntakeSession,
} from "@/lib/preloved/client.server";
import { getUserMessage } from "@/lib/preloved/result";
import { readSessionToken } from "@/lib/preloved/session.server";
import type { ListingIntakeSession, ListingIntakeTurn } from "@/lib/preloved/types";

export type ListingIntakeActionResult =
	| { readonly ok: true; readonly sessionId: string; readonly turn: ListingIntakeTurn }
	| { readonly ok: false; readonly sessionId?: string; readonly message: string };

export interface ListingIntakeActionInput {
	readonly categoryId: string;
	readonly sessionId?: string;
	readonly turnSeq: number;
	readonly messageId: string;
	readonly text: string;
	readonly mediaIds: readonly string[];
	readonly confirmFields: readonly string[];
}

export type ResumeListingIntakeResult =
	| { readonly ok: true; readonly session: ListingIntakeSession }
	| { readonly ok: false };

/** Restore canonical state only when the stored session still belongs to this seller. */
export async function resumeListingIntake(sessionId: string): Promise<ResumeListingIntakeResult> {
	const sessionToken = await readSessionToken();
	if (!sessionToken) return { ok: false };
	const result = await fetchListingIntakeSession(sessionToken, sessionId);
	return result.ok ? { ok: true, session: result.data } : { ok: false };
}

/** Start when necessary and process one seller message through the Go API. */
export async function processListingIntake(
	input: ListingIntakeActionInput,
): Promise<ListingIntakeActionResult> {
	const sessionToken = await readSessionToken();
	if (!sessionToken) return { ok: false, message: "Sign in again to continue." };

	let sessionId = input.sessionId;
	if (!sessionId) {
		const started = await createListingIntakeSession(sessionToken, input.categoryId);
		if (!started.ok) return { ok: false, message: getUserMessage(started.error) };
		sessionId = started.data.id;
	}

	const processed = await createListingIntakeTurn(sessionToken, sessionId, {
		turn_seq: input.turnSeq,
		message_id: input.messageId,
		text: input.text,
		media_ids: [...input.mediaIds],
		confirm_fields: [...input.confirmFields],
	});
	if (!processed.ok) {
		return { ok: false, sessionId, message: getUserMessage(processed.error) };
	}
	return { ok: true, sessionId, turn: processed.data };
}
