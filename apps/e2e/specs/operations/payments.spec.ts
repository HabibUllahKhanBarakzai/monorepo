import { expect, test } from "@playwright/test";
import { grantStaffRole, signInToOperations } from "../../fixtures/operations";
import { uniquePhone } from "../../fixtures/signup";

/**
 * The internal operations app, on its own origin.
 *
 * Two things are worth proving in a browser here. The staff gate is real —
 * signing in successfully is not the same as being allowed in. And the manual
 * payments queue is where somebody reads an account number and moves real money
 * by hand, so it has to load and it has to be legible.
 *
 * What a payout's destination snapshot contains is proved by the Go journeys
 * against Postgres and by the operations planner tests; a browser cannot get a
 * payout into the queue without advancing a 48-hour escrow clock.
 */

let seed = 0;
test.beforeEach(() => {
	seed = Date.now() % 1_000_000;
});

test("signing in is not the same as being allowed in", async ({ page }) => {
	await signInToOperations(page, uniquePhone(seed));

	// Authenticated, and refused. Client-side gating is cosmetic — the API checks
	// the role again on every read — but the refusal names the account, so a staff
	// member who signed in with a personal number can see the mistake.
	await expect(page.getByRole("heading", { name: "Operations access required" })).toBeVisible();
	await expect(page.getByText(/is not an administrator/i)).toBeVisible();
});

test("an administrator reaches the manual payments queue", async ({ page }) => {
	const phone = uniquePhone(seed + 1);
	await signInToOperations(page, phone);
	await expect(page.getByRole("heading", { name: "Operations access required" })).toBeVisible();

	// The same session, one role later. Nothing about the sign-in changes.
	await grantStaffRole(phone);
	await page.reload();

	await expect(page.getByRole("heading", { name: "Order queue" })).toBeVisible();

	await page.getByRole("link", { name: "Manual payments" }).click();
	await expect(page.getByRole("heading", { name: "Manual payments" })).toBeVisible();
	// The standing promise of this screen: Preloved records the transfer, it does
	// not hold the credentials that would let it make one.
	await expect(page.getByText(/No bank or wallet credentials are stored here/i)).toBeVisible();
	await expect(page.getByRole("heading", { name: "Seller payouts" })).toBeVisible();
	await expect(page.getByRole("heading", { name: "Buyer refunds" })).toBeVisible();
});

test("the operations app refuses an anonymous visitor", async ({ page }) => {
	await page.goto("/payments");
	await expect(page).toHaveURL(/\/login$/);
	await expect(page.getByRole("heading", { name: "Preloved Operations" })).toBeVisible();
});
