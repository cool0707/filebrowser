
import { checkForNotification, expect, test } from "../test-setup.ts";

test.use({viewport: { width: 750, height: 750 }}); // mobile viewport
test("share download multiple files", async ({ page, checkForErrors }) => {
  await page.goto("/files/exclude/");
  await expect(page).toHaveTitle("Graham's Filebrowser - Files - playwright-files");

  const shareHash = await page.evaluate(() => localStorage.getItem('shareHash'));

  await page.goto(`/files/public/share/${shareHash}/testdata/`);
  await expect(page).toHaveTitle("Graham's Filebrowser - Share - testdata");
  await page.locator('a[aria-label="gray-sample.jpg"]').click({ button: "right" });
  await page.locator('button[aria-label="Select multiple"]').click();
  await expect(page.locator(".selection-bar")).toBeVisible();
  await page.locator('a[aria-label="20130612_142406.jpg"]').click();
  await page.locator('a[aria-label="IMG_2578.JPG"]').click();

  // On phones the actions are in the bar at the top
  await expect(page.locator(".selection-bar .selection-count")).toContainText("3");
  await page.locator('.selection-bar button[aria-label="Download"]').click();
  await page.locator('button[aria-label="Download as zip"]').click();
  await checkForNotification(page, "Downloading...");
  checkForErrors();
});
