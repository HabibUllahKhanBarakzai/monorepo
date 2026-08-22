import { useState, type FormEvent } from "react";
import { Navigate, useLocation } from "react-router-dom";
import { userMessage } from "@/api/result";
import type { OtpChallenge } from "@/api/types";
import { requestStaffCode, verifyStaffCode } from "./api";
import { useAuth } from "./auth-store";
import { planCode, planPhone } from "./planners";

export function LoginPage() {
	const { auth, refresh } = useAuth();
	const location = useLocation();
	const destination = readDestination(location.state);
	const [phone, setPhone] = useState("");
	const [code, setCode] = useState("");
	const [challenge, setChallenge] = useState<OtpChallenge | null>(null);
	const [message, setMessage] = useState<string | null>(null);
	const [pending, setPending] = useState(false);

	if (auth.state === "authenticated") return <Navigate to={destination} replace />;

	async function submitPhone(event: FormEvent) {
		event.preventDefault();
		const plan = planPhone(phone);
		if (!plan.ok) {
			setMessage(plan.message);
			return;
		}
		setPending(true);
		setMessage(null);
		const result = await requestStaffCode(plan.phone);
		setPending(false);
		if (!result.ok) {
			setMessage(userMessage(result.error));
			return;
		}
		setChallenge(result.data);
		if (result.data.dev_code) setCode(result.data.dev_code);
	}

	async function submitCode(event: FormEvent) {
		event.preventDefault();
		if (!challenge) return;
		const plan = planCode(code);
		if (!plan.ok) {
			setMessage(plan.message);
			return;
		}
		setPending(true);
		setMessage(null);
		const result = await verifyStaffCode(challenge.challenge_id, plan.code);
		if (!result.ok) {
			setPending(false);
			setMessage(userMessage(result.error));
			return;
		}
		await refresh();
		setPending(false);
	}

	return (
		<main className="login-shell">
			<section className="login-panel">
				<div className="brand-mark">P</div>
				<p className="eyebrow">Internal systems</p>
				<h1>Preloved Operations</h1>
				<p className="muted">Review marketplace activity and resolve protected orders.</p>
				{message ? <div className="callout critical">{message}</div> : null}
				{challenge ? (
					<form onSubmit={submitCode} className="form-stack">
						<label>
							Six-digit code
							<input
								value={code}
								onChange={(event) => setCode(event.target.value)}
								inputMode="numeric"
								autoComplete="one-time-code"
								maxLength={6}
								autoFocus
							/>
						</label>
						<p className="hint">Sent to {challenge.masked_phone}</p>
						<button className="button primary" disabled={pending}>
							{pending ? "Verifying…" : "Enter operations"}
						</button>
						<button
							type="button"
							className="button quiet"
							onClick={() => {
								setChallenge(null);
								setMessage(null);
							}}
						>
							Use another number
						</button>
					</form>
				) : (
					<form onSubmit={submitPhone} className="form-stack">
						<label>
							Staff mobile number
							<input
								value={phone}
								onChange={(event) => setPhone(event.target.value)}
								inputMode="tel"
								autoComplete="tel"
								placeholder="0300 1234567"
								autoFocus
							/>
						</label>
						<button className="button primary" disabled={pending}>
							{pending ? "Sending code…" : "Continue securely"}
						</button>
					</form>
				)}
				<p className="security-note">Access is checked again by the API for every read and decision.</p>
			</section>
		</main>
	);
}

function readDestination(state: unknown): string {
	if (!state || typeof state !== "object" || !("from" in state)) return "/orders";
	const from = (state as { from?: unknown }).from;
	return typeof from === "string" && from.startsWith("/") && !from.startsWith("//") ? from : "/orders";
}
