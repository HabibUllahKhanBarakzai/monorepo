import { NextResponse } from "next/server";
import { uploadListingImage } from "@/lib/preloved/client.server";
import { readSessionToken } from "@/lib/preloved/session.server";

export async function POST(request: Request) {
	const session = await readSessionToken();
	if (!session) return NextResponse.json({ message: "Sign in to upload." }, { status: 401 });
	const form = await request.formData();
	const file = form.get("file");
	if (!(file instanceof File)) return NextResponse.json({ message: "Choose an image." }, { status: 422 });
	const result = await uploadListingImage(session, file);
	if (!result.ok) {
		return NextResponse.json(
			{ message: result.error.problems?.[0]?.message ?? result.error.message },
			{ status: result.error.statusCode ?? 502 },
		);
	}
	return NextResponse.json(result.data, { status: 201 });
}
