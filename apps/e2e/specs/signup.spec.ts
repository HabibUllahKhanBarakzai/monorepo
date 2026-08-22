import { expect, test } from "@playwright/test";
import {
	contentAlert,
	enterCode,
	readDevCode,
	requestCode,
	signUp,
	uniqueHandle,
	uniquePhone,
} from "../fixtures/signup";

/**
 * Stage 1 through a browser.
 *
 * These cover what the Go journey tests structurally cannot: that the challenge
 * survives a navigation, that six inputs submit as one code, and that a
 * rejection lands somewhere a person can see it.
 */

let seed = 0;
test.beforeEach(() => {
	// Distinct per test, and distinct across the two device projects, so one
	// account per number never becomes a cross-test collision.
	seed = Date.now() % 1_000_000;
});

test("a buyer signs up with a phone number and a handle", async ({ page }) => {
	const phone = uniquePhone(seed);

	await signUp(page, phone, uniqueHandle("sana", seed));

	await expect(page).toHaveURL("/");
	// Signed in: the header stops offering a way in and starts offering the
	// account's own destinations.
	const accountNav = page.getByRole("navigation", { name: "Account" });
	await expect(accountNav.getByRole("link", { name: "Offers" })).toBeVisible();
	await expect(page.getByRole("link", { name: "Sign in" })).toHaveCount(0);
	// The handle chip is desktop-only (`hidden md:block`), so assert that it is
	// rendered rather than that it is on screen. Asserting visibility here passes
	// on a laptop and fails on the phone most people actually use.
	await expect(page.getByText(`@sana.${seed}`)).toHaveCount(1);
});

test("the code screen never shows the full number", async ({ page }) => {
	const phone = uniquePhone(seed);

	await requestCode(page, phone);

	// The mask is the point: on a shared phone, the OTP screen must not disclose
	// which SIM the code went to.
	await expect(page.getByText(/•••/)).toBeVisible();
	await expect(page.locator("body")).not.toContainText(phone.replace(/^0/, "+92 "));
});

test("a wrong code is rejected, clears the boxes, and lets you retry", async ({ page }) => {
	await requestCode(page, uniquePhone(seed));
	const realCode = await readDevCode(page);

	await enterCode(page, "000000");
	await expect(page.getByText(/not right/i)).toBeVisible();

	// Cleared and refocused, so the retry does not start with six backspaces.
	const boxes = page.getByRole("textbox", { name: /^Digit / });
	await expect(boxes.first()).toHaveValue("");
	await expect(boxes.first()).toBeFocused();

	await enterCode(page, realCode);
	await expect(page).toHaveURL(/\/signup\/handle/);
});

test("three wrong codes exhaust the challenge", async ({ page }) => {
	await requestCode(page, uniquePhone(seed));

	for (const wrong of ["111111", "222222", "333333"]) {
		await enterCode(page, wrong);
		await expect(contentAlert(page).first()).toBeVisible();
	}

	await enterCode(page, "444444");
	await expect(page.getByText(/too many wrong codes/i)).toBeVisible();
});

test("pasting a code fills every box", async ({ page }) => {
	await requestCode(page, uniquePhone(seed));
	const code = await readDevCode(page);

	// A real paste event, not `fill`: the first box has maxLength 1, so setting
	// its value directly would truncate and prove nothing. Android's SMS autofill
	// arrives through this same handler.
	const boxes = page.getByRole("textbox", { name: /^Digit / });
	await boxes.first().click();
	await boxes.first().evaluate((element, pasted) => {
		const event = new ClipboardEvent("paste", {
			clipboardData: new DataTransfer(),
			bubbles: true,
			cancelable: true,
		});
		event.clipboardData?.setData("text", pasted);
		element.dispatchEvent(event);
	}, code);

	await expect(page).toHaveURL(/\/signup\/handle/, { timeout: 15_000 });
});

test("the challenge survives a reload", async ({ page }) => {
	await requestCode(page, uniquePhone(seed));

	await page.reload();

	// Held in an HttpOnly cookie rather than client state, because a dropped
	// connection mid-flow is routine on the connections this app targets.
	await expect(page).toHaveURL(/\/signup\/code/);
	await expect(page.getByText(/•••/)).toBeVisible();
});

test("the code step cannot be reached without requesting a code", async ({ page }) => {
	await page.goto("/signup/code");

	await expect(page).toHaveURL("/signup");
});

test("a resend is refused until the cooldown passes", async ({ page }) => {
	await requestCode(page, uniquePhone(seed));

	await expect(page.getByText(/resend in \d+s/i)).toBeVisible();
	await expect(page.getByRole("button", { name: "Send another code" })).toHaveCount(0);
});

test("a rubbish number is refused against the field", async ({ page }) => {
	await page.goto("/signup");

	// A Lahore landline: a real number, and one that cannot receive an SMS.
	await page.getByLabel("Mobile number").fill("0421234567");
	await page.getByRole("button", { name: "Send code" }).click();

	await expect(contentAlert(page).first()).toContainText(/Pakistani mobile/i);
	await expect(page).toHaveURL("/signup");
});

test("a taken handle is reported before submit, with alternatives", async ({ page }) => {
	const taken = uniqueHandle("zohra", seed);
	await signUp(page, uniquePhone(seed), taken);

	await signUp(page, uniquePhone(seed + 1), "");
	await page.getByLabel("Handle").fill(taken);

	await expect(page.getByText("That handle is taken.")).toBeVisible();
	// Suggestions are offered so the fix is one tap, not a guessing game.
	const suggestion = page.getByRole("button", { name: new RegExp(`^@${taken}`) }).first();
	await expect(suggestion).toBeVisible();

	await suggestion.click();
	await expect(page.getByText("Available")).toBeVisible();
});

test("a reserved handle is refused", async ({ page }) => {
	await signUp(page, uniquePhone(seed), "");

	await page.getByLabel("Handle").fill("admin");

	await expect(page.getByText("That handle is reserved.")).toBeVisible();
});
