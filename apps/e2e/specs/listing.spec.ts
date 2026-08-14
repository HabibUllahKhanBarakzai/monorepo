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

  await page.locator('input[type="file"]').setInputFiles(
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
  await page.getByRole("button", { name: "Submit for review" }).click();
  await expect(page.getByText("In review")).toBeVisible();
  await page.goto("/listings");
  await expect(page.getByText("Available")).toBeVisible();
});

test("a seller saves independently priced and stocked options", async ({ page }) => {
  const seed = (Date.now() + 17) % 1_000_000;
  await signUp(page, uniquePhone(seed), uniqueHandle("options", seed), "sell");
  await page.getByRole("link", { name: /Just me/ }).click();
  await chooseCity(page, "Lahore");
  await acceptAllTerms(page);
  await page.getByRole("button", { name: "Start selling" }).click();
  await page.getByRole("link", { name: "Create your first listing" }).click();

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
