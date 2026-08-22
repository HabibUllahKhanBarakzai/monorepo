import { openNotificationStream } from "@/lib/notification/stream.server";
import { readSessionToken } from "@/lib/preloved/session.server";

export const dynamic = "force-dynamic";

export async function GET(request: Request): Promise<Response> {
	const session = await readSessionToken();
	if (!session) return new Response("Sign in to continue", { status: 401 });
	const stream = await openNotificationStream(session, request.signal);
	if (!stream.ok) {
		return new Response("Notifications are temporarily unavailable", {
			status: stream.error.type === "unauthenticated" ? 401 : 503,
		});
	}
	return new Response(stream.data, {
		headers: {
			"Content-Type": "text/event-stream",
			"Cache-Control": "no-cache, no-transform",
			"X-Accel-Buffering": "no",
		},
	});
}
