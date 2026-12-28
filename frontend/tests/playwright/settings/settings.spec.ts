import { checkForNotification, expect, openProfileSettings, selectExpandDropdownOption, test } from "../test-setup.ts"
import type { Page } from '@playwright/test';

async function openSystemAdminSettings(page: Page) {
  await page.locator("#sidebar").getByRole("link", { name: "Settings", exact: true }).click();
  await expect(page).toHaveTitle("Graham's Filebrowser - Settings");
  await page.locator('#systemAdmin-main-sidebar').click();
}

test("adjusting theme colors", async({ page, checkForErrors }) => {
  await page.goto("/files/playwright%20+%20files/");
  const originalPrimaryColor = await page.evaluate(() => {
    return getComputedStyle(document.documentElement).getPropertyValue('--primaryColor').trim();
  });
  expect(originalPrimaryColor).toBe('#1976d2');

  // Verify the page title
  await expect(page).toHaveTitle("Graham's Filebrowser - Files - playwright-files");
  await openProfileSettings(page);
  await page.getByRole('button', { name: 'violet' }).click();
  await checkForNotification(page, 'Settings updated!');
  const newPrimaryColor = await page.evaluate(() => {
    return getComputedStyle(document.documentElement).getPropertyValue('--primaryColor').trim();
  });
  expect(newPrimaryColor).toBe('#9b59b6');
  // Check for console errors
  checkForErrors();
});

test("choose custom theme", async({ page, checkForErrors }) => {
  await page.goto("/files/playwright%20+%20files/");
  await expect(page).toHaveTitle("Graham's Filebrowser - Files - playwright-files");
  await openProfileSettings(page);
  // a custom no-rounded.css theme file added to docker that should exist and be selectable
  await selectExpandDropdownOption(page, 'Theme', /^no-rounded/);
  await checkForNotification(page, 'Settings updated!');
  // Check for console errors
  checkForErrors();
});

test("switching language loads translations", async({ page, checkForErrors }) => {
  await page.goto("/files/playwright%20+%20files/");
  await expect(page).toHaveTitle("Graham's Filebrowser - Files - playwright-files");
  await openProfileSettings(page);

  const userPatches: string[] = [];
  page.on("request", (request) => {
    if (request.method() === "PATCH" && new URL(request.url()).pathname.endsWith("/api/users")) {
      userPatches.push(request.url());
    }
  });
  try {
    await selectExpandDropdownOption(page, "Language", /^Español/);
    await checkForNotification(page, "¡Ajustes actualizados!");
    // the UI should actually switch and not just the stored setting
    await expect(page.locator('button[aria-label="Idioma"]')).toBeVisible();
    await expect(page.locator("html")).toHaveAttribute("lang", "es");
    expect(userPatches).toHaveLength(1);
  } finally {
    await selectExpandDropdownOption(page, "Idioma", /^English/);
    await expect(page.locator('button[aria-label="Language"]')).toBeVisible();
  }
  checkForErrors();
});

test("view config", async({ page, checkForErrors }) => {
  await page.goto("/files/playwright%20+%20files/");
  await expect(page).toHaveTitle("Graham's Filebrowser - Files - playwright-files");
  await openSystemAdminSettings(page);

  const configResponse = page.waitForResponse(
    (response) => response.url().includes("/api/settings/config") && response.ok(),
  );
  await page.getByRole("button", { name: "View configuration" }).click();
  await configResponse;
  await expect(page.locator(".ace_text-layer .ace_line").first()).toContainText("server:");
  checkForErrors();
});

test("view logs", async({ page, checkForErrors }) => {
  await page.goto("/files/playwright%20+%20files/");
  await expect(page).toHaveTitle("Graham's Filebrowser - Files - playwright-files");
  await page.locator("#sidebar").getByRole("link", { name: "Settings", exact: true }).click();
  await page.locator("#logs-main-sidebar").click();

  const entries = page.locator(".log-entry");
  await expect(entries.filter({ hasText: "Running at" })).toBeVisible();
  await page.getByRole("searchbox").fill("no such entry");
  await expect(entries).toHaveCount(0);
  checkForErrors();
});
