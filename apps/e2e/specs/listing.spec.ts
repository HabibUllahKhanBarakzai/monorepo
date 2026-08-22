import { expect, test } from "@playwright/test";
import {
  acceptAllTerms,
  chooseCity,
  signUp,
  uniqueHandle,
  uniquePhone,
} from "../fixtures/signup";

const pixel = Buffer.from(
  "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=",
  "base64",
);

test("a seller creates and submits a one-of-one listing", async ({ page }) => {
  const seed = Date.now() % 1_000_000;
  await signUp(page, uniquePhone(seed), uniqueHandle("listing", seed), "sell");
  await page.getByRole("link", { name: /Just me/ }).click();
  await chooseCity(page, "Lahore");
  await acceptAllTerms(page);
  await page.getByRole("button", { name: "Start selling" }).click();
  await page.getByRole("link", { name: "Create your first listing" }).click();
  await page.getByRole("button", { name: "Manual entry" }).click();

  // Drive the detailed editor's photo controls deliberately.
  await page
    .locator('input[type="file"]')
    .last()
    .setInputFiles(
      Array.from({ length: 5 }, (_, index) => ({
        name: `photo-${index + 1}.png`,
        mimeType: "image/png",
        buffer: pixel,
      })),
    );
  await expect(page.locator('input[name="media_id"]')).toHaveCount(5, {
    timeout: 30_000,
  });
  await page.getByRole("button", { name: "Move photo 2 earlier" }).click();
  await page.getByLabel("Title").fill("x");
  await page
    .getByLabel("Description")
    .fill(
      "A three piece embroidered formal suit, worn once and stored carefully.",
    );
  await page.getByText("More details", { exact: true }).click();
  await page
    .getByLabel("Flaws or condition notes")
    .fill("None noticed in daylight.");
  await page.getByLabel(/Stitched or unstitched/).fill("stitched");
  await page.getByLabel(/Fabric/).fill("silk");
  await page.getByLabel(/Colour/).fill("emerald");
  await page.getByLabel("Price (PKR)").fill("12500");
  await page.getByRole("button", { name: "Save draft" }).click();

  await expect(page.getByText("Use 5 to 120 characters.")).toBeVisible();
  await expect(page.getByLabel("Description")).toHaveValue(
    "A three piece embroidered formal suit, worn once and stored carefully.",
  );
  await expect(page.getByLabel(/Fabric/)).toHaveValue("silk");
  await expect(page.getByLabel("Price (PKR)")).toHaveValue("12500");
  await expect(page.locator('input[name="media_id"]')).toHaveCount(5);

  await page.getByLabel("Title").fill("Emerald embroidered formal suit");
  await page.getByRole("button", { name: "Save draft" }).click();

  await expect(page).toHaveURL(/\/listings\/.+\/edit\?saved=1/);
  await expect(page.getByText("Draft saved.")).toBeVisible();
  // Submitting is two deliberate steps: the button opens a final-check dialog,
  // and the confirmation lives inside it. Publishing to the marketplace is not
  // something to do on a mis-tap.
  await page.getByRole("button", { name: "Submit for review" }).click();
  const finalCheck = page.getByRole("dialog", { name: "Ready for review" });
  await expect(finalCheck.getByText("5 photos added")).toBeVisible();
  await finalCheck.getByRole("button", { name: "Submit for review" }).click();

  // Generous, because the first request to the review route compiles it in dev.
  await expect(page.getByText("In review").first()).toBeVisible({ timeout: 30_000 });
  await page.goto("/listings");
  await expect(page.getByText("In review").first()).toBeVisible({ timeout: 30_000 });
});

test("the assistant accepts a city name, survives refresh, and creates a listing", async ({
  page,
}) => {
  test.setTimeout(90_000);
  const seed = (Date.now() + 31) % 1_000_000;
  await signUp(
    page,
    uniquePhone(seed),
    uniqueHandle("assistant", seed),
    "sell",
  );
  await page.getByRole("link", { name: /Just me/ }).click();
  await chooseCity(page, "Lahore");
  await acceptAllTerms(page);
  await page.getByRole("button", { name: "Start selling" }).click();
  await page.getByRole("link", { name: "Create your first listing" }).click();
  await page.getByRole("button", { name: "Manual entry" }).click();
  await page
    .getByLabel("Category")
    .selectOption({ label: "Formal & occasion wear" });
  await page.getByRole("button", { name: "AI entry" }).click();

  const sellerText =
    "Orange Adidas XXL stitched cotton shirt in good condition, no flaws, for 1,200 PKR. I will ship from Karachi.";
  const assistantInput = page.locator("#listing-assistant-message");
  await assistantInput.fill(sellerText);
  await page.getByRole("button", { name: "Send" }).click();

  await expect(assistantInput).toHaveValue("", { timeout: 40_000 });
  const sellerMessage = page
    .locator("div.rounded-tr-sm")
    .filter({ hasText: sellerText });
  await expect(sellerMessage).toBeVisible({ timeout: 40_000 });
  await page.getByRole("button", { name: "Manual entry" }).click();
  await expect(page.getByLabel("Ships from")).toHaveValue("karachi");
  await expect(page).toHaveURL(/\?intake=[0-9a-f-]+$/);

  await page.reload();
  await expect(sellerMessage).toBeVisible({ timeout: 15_000 });
  await page.getByRole("button", { name: "Manual entry" }).click();
  await expect(page.getByLabel("Ships from")).toHaveValue("karachi");

  await page.locator("#title").fill("Orange Adidas XXL cotton shirt");
  await page
    .locator("#description")
    .fill(
      "Orange stitched cotton Adidas shirt in XXL, in good condition with no flaws.",
    );
  await page.locator("#condition").selectOption("good");
  await page.locator('[name="attribute.construction"]').fill("stitched");
  await page.locator('[name="attribute.material"]').fill("cotton");
  await page.locator('[name="attribute.color"]').fill("orange");
  await page.locator("#price_rupees").fill("1200");
  const saveDraft = page.getByRole("button", { name: "Save draft" });
  await saveDraft.press("Enter");

  await expect(page).toHaveURL(/\/listings\/.+\/edit\?saved=1/);
  await expect(page.getByText("Draft saved.")).toBeVisible();
});

test("a seller saves independently priced and stocked options", async ({
  page,
}) => {
  const seed = (Date.now() + 17) % 1_000_000;
  await signUp(page, uniquePhone(seed), uniqueHandle("options", seed), "sell");
  await page.getByRole("link", { name: /Just me/ }).click();
  await chooseCity(page, "Lahore");
  await acceptAllTerms(page);
  await page.getByRole("button", { name: "Start selling" }).click();
  await page.getByRole("link", { name: "Create your first listing" }).click();
  await page.getByRole("button", { name: "Manual entry" }).click();

  await page.getByLabel("Title").fill("x");
  await page
    .getByLabel("Description")
    .fill("Two sizes of the same formal suit, packed and ready to dispatch.");
  await page.getByLabel(/Stitched or unstitched/).fill("stitched");
  await page.getByLabel(/Fabric/).fill("silk");
  await page.getByLabel("This item has options").check();

  const first = page.getByRole("group", { name: "Option 1" });
  const second = page.getByRole("group", { name: "Option 2" });
  await first.getByLabel(/Colour/).fill("emerald");
  await first.getByLabel("Price (PKR)").fill("12500");
  await first.getByLabel("Units available").fill("2");
  await second.getByLabel(/Colour/).fill("ruby");
  await second.getByLabel("Price (PKR)").fill("13500");
  await second.getByLabel("Units available").fill("3");

  await page.getByRole("button", { name: "Save draft" }).click();
  await expect(page.getByText("Use 5 to 120 characters.")).toBeVisible();
  await expect(second.getByLabel("Price (PKR)")).toHaveValue("13500");

  await page.getByLabel("Title").fill("Formal suit in two colours");
  await page.getByRole("button", { name: "Save draft" }).click();
  await expect(page).toHaveURL(/\/listings\/.+\/edit\?saved=1/);
  await expect(page.getByRole("group", { name: /^Option / })).toHaveCount(2);
  await expect(second.getByLabel("Units available")).toHaveValue("3");
});
