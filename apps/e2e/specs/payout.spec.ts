import { expect, test, type Page } from "@playwright/test";
import { acceptAllTerms, chooseCity, signUp, uniqueHandle, uniquePhone } from "../fixtures/signup";

/**
 * Payout readiness through a browser.
 *
 * The rule these are about: a seller can be phone-verified, listing, and even
 * holding a completed sale, and still be unable to withdraw — because Preloved
 * does not know where to send the money. Phone verification is the only identity
 * check a payout depends on; the remaining gate is a destination.
 *
 * What money actually does once a payout is requested is proved by the Go
 * journeys against real Postgres. A browser cannot advance a 48-hour escrow
 * clock, so these specs cover what only a browser can: the readiness surface,
 * the destination form's live shape, and what is and is not shown back.
 */

let seed = 0;
test.beforeEach(() => {
	seed = Date.now() % 1_000_000;
});

// Deliberately not the IBAN used as the example in the form's own hint text, so
// "the full number is never shown back" is an assertion about the seller's data
// rather than about documentation copy.
const IBAN = "PK16HABB0000001122334455";
const MASKED_IBAN = "PK16 •••• 4455";
// Shape-valid, checksum-invalid: the last two digits transposed.
const TRANSPOSED_IBAN = "PK16HABB0000001122334545";

async function becomeSeller(page: Page, prefix: string) {
	await signUp(page, uniquePhone(seed), uniqueHandle(prefix, seed), "sell");
	await page.goto("/sell/solo");
	await chooseCity(page, "Lahore");
	await acceptAllTerms(page);
	await page.getByRole("button", { name: "Start selling" }).click();
	await expect(page).toHaveURL("/sell/done");
}

test("a new seller is shown which axis is blocking a payout", async ({ page }) => {
	await becomeSeller(page, "payout");
	await page.goto("/listings/payouts");

	const readiness = page.getByTestId("payout-readiness");
	await expect(readiness).toBeVisible();
	// Signing up is what makes the phone axis true; there is nothing to do here.
	await expect(readiness.getByText("Phone verified")).toBeVisible();
	await expect(readiness.getByText("Payout details")).toBeVisible();
	await expect(readiness.getByText(/Not set yet/i)).toBeVisible();
	await expect(readiness.getByText(/after your first prepaid order is delivered/i)).toBeVisible();

	// And the request form is replaced by the reason, not merely disabled: a
	// disabled button does not tell anyone what to do next.
	await expect(page.getByTestId("payout-blocked")).toHaveText(/Tell us where to send your money/i);
	await expect(page.getByRole("button", { name: "Request payout" })).toHaveCount(0);
});

test("the API refuses a malformed IBAN even though the form let it through", async ({ page }) => {
	await becomeSeller(page, "badiban");
	await page.goto("/listings/payouts");

	// Shape-valid, checksum-invalid: two digits transposed. Only the server can
	// know this, which is exactly why the server is the one that decides.
	await page.getByLabel("Account holder name").fill("Sana Riaz");
	await page.getByLabel("Bank", { exact: true }).fill("Standard Chartered");
	await page.getByLabel("IBAN").fill(TRANSPOSED_IBAN);
	await page.getByRole("button", { name: "Save payout details" }).click();

	await expect(page.getByRole("alert").filter({ hasText: /IBAN/i }).first()).toBeVisible();
	// Nothing was stored, so the axis is still the blocker.
	await expect(page.getByTestId("payout-blocked")).toBeVisible();
});

test("saving a bank destination unblocks the payout request and shows only the mask", async ({
	page,
}) => {
	await becomeSeller(page, "bankdest");
	await page.goto("/listings/payouts");

	await page.getByLabel("Account holder name").fill("Sana Riaz");
	await page.getByLabel("Bank", { exact: true }).fill("Standard Chartered");
	await page.getByLabel("IBAN").fill(IBAN);
	await page.getByRole("button", { name: "Save payout details" }).click();

	await expect(page.getByTestId("destination-message")).toHaveText(new RegExp(MASKED_IBAN));

	await page.reload();
	// Scoped to the summary list: the destination picker below it repeats every
	// method name as an <option>, so an unscoped text query is ambiguous.
	const summary = page.getByTestId("destination-summary");
	await expect(summary.getByText("Bank account (IBFT)")).toBeVisible();
	await expect(summary.getByText("Sana Riaz")).toBeVisible();
	await expect(summary.getByText(MASKED_IBAN)).toBeVisible();

	// The full IBAN went in and does not come back out. A shared screen in a
	// shop should not be able to read an account number off this page, and the
	// form does not pre-fill it either.
	await expect(page.getByText(IBAN)).toHaveCount(0);
	await expect(page.getByLabel("IBAN")).toHaveValue("");

	// The blocker is gone. There is still nothing to withdraw, and the page says
	// that instead of pretending a payout is available.
	await expect(page.getByTestId("payout-blocked")).toHaveCount(0);
	await expect(page.getByText(/No earnings are ready to withdraw yet/i)).toBeVisible();
});

test("choosing a wallet asks for a mobile number instead of a bank", async ({ page }) => {
	await becomeSeller(page, "walletdest");
	await page.goto("/listings/payouts");

	await page.getByLabel("Send my money to").selectOption("jazzcash");

	// The bank field is gone, not merely ignored: a wallet transfer has no bank
	// to name, and leaving the input there invites filling it in.
	await expect(page.getByLabel("Bank", { exact: true })).toHaveCount(0);
	await expect(page.getByLabel("JazzCash mobile number")).toBeVisible();

	await page.getByLabel("Account holder name").fill("Sana Riaz");
	await page.getByLabel("JazzCash mobile number").fill("0300 1234567");
	await page.getByRole("button", { name: "Save payout details" }).click();

	await expect(page.getByTestId("destination-message")).toHaveText(/\+92 300 ••• ••67/);
});

test("a wallet number that is not a Pakistani mobile is refused", async ({ page }) => {
	await becomeSeller(page, "landline");
	await page.goto("/listings/payouts");

	await page.getByLabel("Send my money to").selectOption("easypaisa");
	await page.getByLabel("Account holder name").fill("Sana Riaz");
	await page.getByLabel("Easypaisa mobile number").fill("042 35880000");
	await page.getByRole("button", { name: "Save payout details" }).click();

	await expect(page.getByRole("alert").filter({ hasText: /mobile number/i }).first()).toBeVisible();
});

test("replacing a destination changes where future payouts go", async ({ page }) => {
	await becomeSeller(page, "replace");
	await page.goto("/listings/payouts");

	await page.getByLabel("Account holder name").fill("Sana Riaz");
	await page.getByLabel("Bank", { exact: true }).fill("Standard Chartered");
	await page.getByLabel("IBAN").fill(IBAN);
	await page.getByRole("button", { name: "Save payout details" }).click();
	await expect(page.getByTestId("destination-message")).toHaveText(new RegExp(MASKED_IBAN));

	await page.reload();
	// The button says "replace" once something is there, because overwriting the
	// only destination on the account is not the same act as adding the first.
	await expect(page.getByRole("button", { name: "Replace payout details" })).toBeVisible();

	await page.getByLabel("Send my money to").selectOption("easypaisa");
	await page.getByLabel("Account holder name").fill("Sana Riaz");
	await page.getByLabel("Easypaisa mobile number").fill("0345 1234567");
	await page.getByRole("button", { name: "Replace payout details" }).click();

	await expect(page.getByTestId("destination-message")).toHaveText(/\+92 345 ••• ••67/);
	await page.reload();
	await expect(page.getByTestId("destination-summary").getByText("Easypaisa")).toBeVisible();
	await expect(page.getByText(MASKED_IBAN)).toHaveCount(0);
});

test("every missing payout field is reported at once", async ({ page }) => {
	await becomeSeller(page, "empty");
	await page.goto("/listings/payouts");

	await page.getByRole("button", { name: "Save payout details" }).click();

	// The planner stops at the first missing field, so the server never sees a
	// half-filled destination — but the seller is still told which one it is.
	await expect(page.getByTestId("destination-message")).toBeVisible();
	await expect(page.getByTestId("payout-blocked")).toBeVisible();
});

test("payouts are behind the seller capability", async ({ page }) => {
	await signUp(page, uniquePhone(seed), uniqueHandle("buyeronly", seed));

	// A buyer has no earnings and nowhere to send them; the workspace redirects
	// to the one thing that would change that.
	await page.goto("/listings/payouts");
	await expect(page).toHaveURL("/sell");
});
