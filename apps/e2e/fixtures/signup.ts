import { expect, type Page } from "@playwright/test";

/**
 * Helpers for driving Stage 1 and Stage 2.
 *
 * The OTP is read off the development callout the code page renders. That is
 * the same path a developer uses by hand, so if it breaks, the specs break for
 * the same reason a person would be stuck — which is the behaviour worth having.
 */

/** A number nothing else in the run will claim. */
export function uniquePhone(seed: number): string {
	// 03NN NNNNNNN, derived from the seed so a failure names the account it used.
	const suffix = String(300_000_000 + seed).padStart(9, "0");
	return `03${suffix}`;
}

export function uniqueHandle(prefix: string, seed: number): string {
	return `${prefix}.${seed}`;
}

export async function requestCode(page: Page, phone: string, intent?: "sell") {
	await page.goto(intent === "sell" ? "/signup?next=sell" : "/signup");
	await page.getByLabel("Mobile number").fill(phone);
	await page.getByRole("button", { name: "Send code" }).click();
	await page.waitForURL(/\/signup\/code/);
}

export async function readDevCode(page: Page): Promise<string> {
	const code = page.getByTestId("dev-otp");
	await expect(code).toBeVisible();
	return (await code.innerText()).trim();
}

/** Type a code into the six boxes. The last digit submits the form. */
export async function enterCode(page: Page, code: string) {
	const boxes = page.getByRole("textbox", { name: /^Digit / });
	await boxes.first().click();
	for (let index = 0; index < code.length; index++) {
		await boxes.nth(index).fill(code[index] ?? "");
	}
}

/**
 * Run Stage 1. Pass an empty handle to stop on the handle step, for specs that
 * are about that step rather than about getting past it.
 */
export async function signUp(page: Page, phone: string, handle: string, intent?: "sell") {
	await requestCode(page, phone, intent);
	await enterCode(page, await readDevCode(page));
	await page.waitForURL(/\/signup\/handle/);

	if (handle === "") return;

	await page.getByLabel("Handle").fill(handle);
	await page.getByRole("button", { name: "Create account" }).click();
}

/**
 * Alerts inside the page's own content.
 *
 * Next's route announcer is a `role="alert"` live region on every page, so an
 * unscoped alert query is always ambiguous.
 */
export function contentAlert(page: Page) {
	return page.locator("main").getByRole("alert");
}

export async function acceptAllTerms(page: Page) {
	await page.getByText("Label replicas as replicas").click();
	await page.getByText("Show the condition honestly").click();
	await page.getByText("Keep the deal on Preloved").click();
}

export async function chooseCity(page: Page, city: string) {
	await page.getByRole("searchbox", { name: "City" }).fill(city);

	// Click the row, not the input. The radio is `sr-only` — present for the
	// platform's semantics and keyboard handling, covered by the visible label —
	// so clicking the row is both what a person does and what actually works.
	const group = page.getByRole("radiogroup", { name: "Choose your city" });
	await group.getByText(city, { exact: true }).first().click();

	await expect(page.getByRole("radio", { name: new RegExp(city, "i") }).first()).toBeChecked();
}
