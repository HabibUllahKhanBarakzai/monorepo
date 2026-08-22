import "server-only";

import { httpError, networkError, success, type Result } from "@/lib/preloved/result";
import { SESSION_COOKIE } from "@/lib/preloved/client.server";

const API_URL = process.env.PRELOVED_API_URL ?? "http://localhost:8080";

/** Open the authenticated upstream stream without exposing the session token to browser code. */
export async function openNotificationStream(
	sessionToken: string,
	signal: AbortSignal,
): Promise<Result<ReadableStream<Uint8Array>>> {
	let response: Response;
	try {
		response = await fetch(`${API_URL}/v1/me/notifications/stream`, {
			headers: {
				Accept: "text/event-stream",
				Cookie: `${SESSION_COOKIE}=${sessionToken}`,
			},
			cache: "no-store",
			signal,
		});
	} catch (cause) {
		return networkError("Could not open notification stream", cause);
	}
	if (!response.ok) return httpError(response.status, "Notification stream was refused");
	if (!response.body) return httpError(502, "Notification stream had no body");
	return success(response.body);
}
