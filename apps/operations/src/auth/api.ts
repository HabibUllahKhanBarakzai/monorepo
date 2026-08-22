import { request } from "@/api/client";
import type { Authentication, OtpChallenge, SelfUser } from "@/api/types";

export function fetchCurrentStaff() {
	return request<SelfUser>({ method: "GET", path: "/v1/me", retryable: true });
}

export function requestStaffCode(phone: string) {
	return request<OtpChallenge>({ method: "POST", path: "/v1/auth/otp/request", body: { phone } });
}

export function verifyStaffCode(challengeId: string, code: string) {
	return request<Authentication>({
		method: "POST",
		path: "/v1/auth/otp/verify",
		body: { challenge_id: challengeId, code },
	});
}

export function signOutStaff() {
	return request<void>({ method: "DELETE", path: "/v1/auth/session" });
}
