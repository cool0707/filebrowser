import { expect, test } from "../test-setup.ts";

test("recently updated files of all sources", async ({ page, checkForErrors }) => {
  await page.goto("/files/");
  await page.locator('.sidebar-item[data-link="recent"]').click();
  await expect(page).toHaveURL(/\/recent$/);
  await expect(page).toHaveTitle("Graham's Filebrowser - Recently updated");
  await expect(page.locator('.sidebar-item[data-link="recent"]')).toHaveClass(/active/);

  const files = page.locator(".listing-item");
  await expect(files.first()).toBeVisible();
  await expect(page.locator('.listing-item[data-dir="true"]')).toHaveCount(0);

  const times = await page.locator(".listing-item .modified time").evaluateAll((all) =>
    all.map((time) => Date.parse(time.getAttribute("datetime") ?? "")),
  );
  expect(times.length).toBeGreaterThan(1);
  expect(times).toEqual([...times].sort((a, b) => b - a));

  // Only one source
  await page.locator(".recent-bar .pick-chip button").click();
  await page.getByRole("menuitemradio", { name: "playwright + files", exact: true }).click();
  await expect(page).toHaveURL(/\/recent\?source=playwright/);
  await expect(files.first()).toBeVisible();

  // Closing a file leads back to the list, where it is selected
  const file = page.locator('.listing-item[aria-label="file.tar.gz"], .listing-item[aria-label="copyme.txt"]').first();
  const name = await file.getAttribute("aria-label");
  await file.dblclick();
  await expect(page).toHaveURL(/\/files\/playwright/);
  await page.locator('button[aria-label="Close"]').first().click();
  await expect(page).toHaveURL(/\/recent\?source=playwright/);
  await expect(page.locator(`.listing-item[aria-label="${name}"][aria-selected="true"]`).first()).toBeVisible();
  checkForErrors();
});
