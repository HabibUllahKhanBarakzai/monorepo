import { expect, test } from "@playwright/test";
import {
	acceptAllTerms,
	chooseCity,
	contentAlert,
	signUp,
	uniqueHandle,
	uniquePhone,
} from "../fixtures/signup";

/**
 * Stage 2b and 2c through a browser.
 *
 * The rule these are really about: selling is a capability, not a user type. A
 * buyer becomes a seller on the same account, and the account is what carries
 * the escrow, the payouts and the disputes.
 */

let seed = 0;
test.beforeEach(() => {
	seed = Date.now() % 1_000_000;
});

test("a buyer becomes a solo seller on the same account", async ({ page }) => {
	await signUp(page, uniquePhone(seed), uniqueHandle("sana", seed), "sell");

	// The selling intent survives signup, so there is no "now go and find the
	// sell button" gap.
	await expect(page).toHaveURL("/sell");

	await page.getByRole("link", { name: /Just me/ }).click();
	await expect(page).toHaveURL("/sell/solo");

	await chooseCity(page, "Lahore");
	await acceptAllTerms(page);
	await page.getByRole("button", { name: "Start selling" }).click();

	await expect(page).toHaveURL("/sell/done");
	await expect(page.getByText("You can start listing")).toBeVisible();
});

test("a new seller is told what is not unlocked yet", async ({ page }) => {
	await signUp(page, uniquePhone(seed), uniqueHandle("sana", seed), "sell");
	await page.getByRole("link", { name: /Just me/ }).click();
	await chooseCity(page, "Lahore");
	await acceptAllTerms(page);
	await page.getByRole("button", { name: "Start selling" }).click();

	// The four verification axes are independent, and a seller who can list but
	// cannot withdraw needs to know that now, not on her first payout Friday.
	await expect(page.getByText("Cash on delivery")).toBeVisible();
	await expect(page.getByText(/after your first prepaid order is delivered/i)).toBeVisible();
	await expect(page.getByText(/CNIC and payout details after your first sale/i)).toBeVisible();
});

test("every unaccepted term is reported at once", async ({ page }) => {
	await signUp(page, uniquePhone(seed), uniqueHandle("sana", seed), "sell");
	await page.goto("/sell/solo");

	// Nothing ticked, no city: four problems, one screen. Reporting the first
	// only would be four round trips on a connection that drops.
	await page.getByRole("button", { name: "Start selling" }).click();

	await expect(contentAlert(page).filter({ hasText: /Accept the replica policy/ })).toBeVisible();
	await expect(contentAlert(page).filter({ hasText: /five photos/i })).toBeVisible();
	await expect(contentAlert(page).filter({ hasText: /stay on Preloved/i })).toBeVisible();
	await expect(contentAlert(page).filter({ hasText: /Choose the city/i })).toBeVisible();
});

test("one unticked term is enough to block selling", async ({ page }) => {
	await signUp(page, uniquePhone(seed), uniqueHandle("sana", seed), "sell");
	await page.goto("/sell/solo");
	await chooseCity(page, "Lahore");

	await page.getByText("Label replicas as replicas").click();
	await page.getByText("Show the condition honestly").click();
	// The third one left alone.
	await page.getByRole("button", { name: "Start selling" }).click();

	await expect(contentAlert(page).filter({ hasText: /stay on Preloved/i })).toBeVisible();
	await expect(page).toHaveURL("/sell/solo");
});

test("a boutique gets a storefront address derived from its name", async ({ page }) => {
	await signUp(page, uniquePhone(seed), uniqueHandle("zohra", seed), "sell");
	await page.getByRole("link", { name: /A boutique/ }).click();
	await expect(page).toHaveURL("/sell/boutique");

	const name = `Zohra Couture ${seed}`;
	await page.getByLabel("Boutique name").fill(name);

	// The address is the SEO surface and is effectively permanent, so it is
	// derived live and previewed as a URL rather than explained in a warning.
	const slug = `zohra-couture-${seed}`;
	await expect(page.getByLabel("Storefront address")).toHaveValue(slug);
	await expect(page.getByText(`preloved.pk/shop/${slug}`)).toBeVisible();
	await expect(page.getByText("Available")).toBeVisible();

	await chooseCity(page, "Karachi");
	await acceptAllTerms(page);
	await page.getByRole("button", { name: "Open my storefront" }).click();

	await expect(page).toHaveURL("/sell/done");
	await expect(page.getByText(`${name} is live`)).toBeVisible();
});

test("editing the address stops it tracking the name", async ({ page }) => {
	await signUp(page, uniquePhone(seed), uniqueHandle("zohra", seed), "sell");
	await page.goto("/sell/boutique");

	await page.getByLabel("Boutique name").fill("Zohra Couture");
	await page.getByLabel("Storefront address").fill("the-lawn-room");
	// Correcting the address and then fixing a typo in the name must not throw
	// the correction away.
	await page.getByLabel("Boutique name").fill("Zohra Couture Studio");

	await expect(page.getByLabel("Storefront address")).toHaveValue("the-lawn-room");
});

test("a taken storefront address is reported before submit", async ({ page }) => {
	const slug = `zohra-${seed}`;
	await signUp(page, uniquePhone(seed), uniqueHandle("zohra", seed), "sell");
	await page.goto("/sell/boutique");
	await page.getByLabel("Boutique name").fill("Zohra Couture");
	await page.getByLabel("Storefront address").fill(slug);
	await chooseCity(page, "Karachi");
	await acceptAllTerms(page);
	await page.getByRole("button", { name: "Open my storefront" }).click();
	await expect(page).toHaveURL("/sell/done");

	await signUp(page, uniquePhone(seed + 1), uniqueHandle("copy", seed), "sell");
	await page.goto("/sell/boutique");
	await page.getByLabel("Boutique name").fill("Copycat");
	await page.getByLabel("Storefront address").fill(slug);

	await expect(page.getByText("That address is taken.")).toBeVisible();
});

test("selling is offered once, then the account goes to its dashboard", async ({ page }) => {
	await signUp(page, uniquePhone(seed), uniqueHandle("sana", seed), "sell");
	await page.goto("/sell/solo");
	await chooseCity(page, "Lahore");
	await acceptAllTerms(page);
	await page.getByRole("button", { name: "Start selling" }).click();
	await expect(page).toHaveURL("/sell/done");

	// Selling is a capability: offering it again could only produce a 409.
	await page.goto("/sell");
	await expect(page).toHaveURL("/sell/done");
});

test("selling requires an account", async ({ page }) => {
	await page.goto("/sell/boutique");

	// Signup is never forked at Stage 1 — the intent is carried instead.
	await expect(page).toHaveURL("/signup?next=sell");
});

test("a seller outside the launch cities is accepted, with the slower window shown", async ({
	page,
}) => {
	await signUp(page, uniquePhone(seed), uniqueHandle("gb", seed), "sell");
	await page.goto("/sell/solo");

	await chooseCity(page, "Gilgit");
	// National from launch: an unserviceable city sets expectations rather than
	// turning the seller away.
	await expect(page.getByText("3–5 day pickup").first()).toBeVisible();

	await acceptAllTerms(page);
	await page.getByRole("button", { name: "Start selling" }).click();

	await expect(page).toHaveURL("/sell/done");
});
