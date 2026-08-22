import { execFile } from "node:child_process";
import { promisify } from "node:util";
import { expect, type Page } from "@playwright/test";

/**
 * Helpers for driving the internal operations SPA.
 *
 * Operations signs in through the same phone-OTP endpoints as the customer app;
 * what separates staff from everyone else is `users.staff_role`, and the API has
 * no route that grants it. That is deliberate — an endpoint that makes someone an
 * administrator is a privilege-escalation bug waiting to be found — so a test
 * grants it the same way `testdata.World.PromoteCurrentUserToAdmin` does, with a
 * direct write. This is the one thing here that bypasses the API, and it is the
 * one thing the API refuses to expose.
 */

const run = promisify(execFile);

const DATABASE =
	process.env.PRELOVED_DATABASE_URL ??
	"postgres://preloved:preloved@localhost:5433/preloved?sslmode=disable";

async function query(sql: string): Promise<string> {
	const { stdout } = await run("psql", [DATABASE, "-t", "-A", "-c", sql]);
	return stdout.trim();
}

/**
 * Signs in on the operations origin and stops at whatever access the account has.
 *
 * A number that has never been seen before is created by verifying its code —
 * staff are ordinary accounts — so this is also how a test gets an account to
 * grant a role to. Requesting a second code for the same number inside the resend
 * cooldown would be rate limited, which is why nothing signs up twice.
 */
export async function signInToOperations(page: Page, phone: string) {
	await page.goto("/login");
	await page.getByLabel("Staff mobile number").fill(phone);
	await page.getByRole("button", { name: "Continue securely" }).click();

	// The code input is pre-filled from `dev_code`, which the API returns only
	// when OTP_ECHO is on in development — the same affordance a developer uses.
	const code = page.getByLabel("Six-digit code");
	await expect(code).not.toHaveValue("");

	const verified = page.waitForResponse(
		(response) =>
			response.url().includes("/v1/auth/otp/verify") && response.request().method() === "POST",
	);
	await page.getByRole("button", { name: "Enter operations" }).click();
	const response = await verified;
	if (!response.ok()) throw new Error(`sign-in failed with ${response.status()}`);

	// The login screen only redirects an account it can let in, so a non-admin
	// stays here looking signed out. Going to a guarded route is what makes the
	// difference between "signed in" and "allowed in" visible.
	await page.goto("/orders");
}

/** Grants the administrator role to an already-signed-up number. */
export async function grantStaffRole(phone: string) {
	const normalised = normalisePhone(phone);
	const updated = await query(
		`update users set staff_role = 'admin' where phone = '${normalised}' returning id`,
	);
	if (updated === "") throw new Error(`no account exists for ${normalised}`);
}

/** E.164, the only form the users table accepts. */
function normalisePhone(phone: string): string {
	const digits = phone.replaceAll(/\D/gu, "");
	return `+92${digits.startsWith("0") ? digits.slice(1) : digits}`;
}
