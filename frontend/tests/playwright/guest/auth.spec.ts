import type { Page } from "@playwright/test";
import {
  fillPlaywrightAdminLogin,
  loginPlaywrightAdmin,
  PLAYWRIGHT_ADMIN_USERNAME,
} from "../playwright-auth.ts";
import { expect, test } from "../test-setup.ts";

const SESSION_COOKIE = "filebrowser_quantum_jwt";
const FOLDER_URL = "/files/playwright%20+%20files/myfolder/";
const FOLDER_TITLE = "Graham's Filebrowser - Files - myfolder";

async function sessionToken(page: Page): Promise<string | undefined> {
  return (await page.context().cookies()).find((c) => c.name === SESSION_COOKIE)?.value;
}

/** The user the server sees for the session of the page */
async function sessionUsername(page: Page): Promise<string> {
  const response = await page.request.get("/api/users?username=self");
  expect(response.status()).toBe(200);
  return (await response.json()).username;
}

async function openUserMenu(page: Page): Promise<void> {
  await page.locator(".user-menu button").click();
  await expect(page.locator('.pick-item[data-id="settings"]')).toBeVisible();
}

async function expectGuest(page: Page): Promise<void> {
  await expect(page.locator(".user-avatar--guest")).toBeVisible();
  expect(await sessionUsername(page)).toBe("guest");
}

async function openLoginFromMenu(page: Page): Promise<void> {
  await openUserMenu(page);
  await page.locator('.pick-item[data-id="login"]').click();
  await expect(page).toHaveURL(/\/login\?redirect=/);
}

async function loginFromFolder(page: Page): Promise<void> {
  await page.goto(FOLDER_URL);
  await expect(page).toHaveTitle(FOLDER_TITLE);
  await openLoginFromMenu(page);
  await loginPlaywrightAdmin(page);
  await expect(page).toHaveTitle(FOLDER_TITLE);
}

test("opens the files as guest without a login", async ({ page }) => {
  await page.goto("/");
  await expect(page).toHaveURL(/\/files\//);
  await expect(page.locator('a[aria-label="myfolder"]')).toBeVisible();
  await expectGuest(page);
});

test("opens a linked folder as guest without a login", async ({ page }) => {
  await page.goto(FOLDER_URL);
  await expect(page).toHaveTitle(FOLDER_TITLE);
  await expect(page).toHaveURL(/\/myfolder\/$/);
  await expectGuest(page);
});

test("guest menu offers a login but no logout", async ({ page }) => {
  await page.goto("/");
  await openUserMenu(page);
  await expect(page.locator('.pick-item[data-id="login"]')).toBeVisible();
  await expect(page.locator('.pick-item[data-id="logout"]')).toHaveCount(0);
});

test("login from the user menu returns to the open folder", async ({ page }) => {
  await loginFromFolder(page);
  await expect(page).toHaveURL(/\/myfolder\/$/);
  expect(await sessionUsername(page)).toBe(PLAYWRIGHT_ADMIN_USERNAME);

  await expect(page.locator(".user-avatar--guest")).toHaveCount(0);
  await openUserMenu(page);
  await expect(page.locator('.pick-item[data-id="logout"]')).toBeVisible();
  await expect(page.locator('.pick-item[data-id="login"]')).toHaveCount(0);
});

test("login survives a reload", async ({ page }) => {
  await loginFromFolder(page);
  await page.reload();
  await expect(page).toHaveTitle(FOLDER_TITLE);
  await expect(page.locator(".user-avatar")).toBeVisible();
  await expect(page.locator(".user-avatar--guest")).toHaveCount(0);
  expect(await sessionUsername(page)).toBe(PLAYWRIGHT_ADMIN_USERNAME);
});

test("failed login keeps the guest session", async ({ page }) => {
  await page.goto(FOLDER_URL);
  await expect(page).toHaveTitle(FOLDER_TITLE);
  await openLoginFromMenu(page);
  await fillPlaywrightAdminLogin(page);
  await page.getByPlaceholder("Password").fill("wrong-password");
  await page.getByRole("button", { name: "Login" }).click();
  await expect(page.locator(".wrong-login")).toBeVisible();
  await expect(page).toHaveURL(/\/login/);

  await page.goto(FOLDER_URL);
  await expect(page).toHaveTitle(FOLDER_TITLE);
  await expectGuest(page);
});

test("logout returns to the files as guest", async ({ page }) => {
  await loginFromFolder(page);
  const adminToken = await sessionToken(page);
  expect(adminToken).toBeDefined();

  await openUserMenu(page);
  await page.locator('.pick-item[data-id="logout"]').click();
  await expect(page.locator(".user-avatar--guest")).toBeVisible();
  await expect(page).toHaveURL(/\/files\//);
  await expectGuest(page);

  // The session of the user has ended on the server too
  const response = await page.request.get("/api/users?username=self", {
    headers: { Cookie: `${SESSION_COOKIE}=${adminToken}` },
  });
  expect(response.status()).toBe(401);
});

test("invalid session continues as guest", async ({ page, baseURL }) => {
  await page.context().addCookies([{ name: SESSION_COOKIE, value: "not.a.token", url: baseURL }]);
  await page.goto(FOLDER_URL);
  await expect(page).toHaveTitle(FOLDER_TITLE);
  await expectGuest(page);
});

test("settings of the guest do not carry over to the user", async ({ page }) => {
  const singleClick = page.locator(".item", { hasText: "Single-click to open files" }).last();
  await page.goto("/settings#profile-listingOptions");
  await expect(singleClick.locator("input")).not.toBeChecked();
  await singleClick.locator("label.switch").click();
  await page.reload();
  await expect(singleClick.locator("input")).toBeChecked();

  await loginFromFolder(page);
  await page.goto("/settings#profile-listingOptions");
  await expect(singleClick.locator("input")).not.toBeChecked();
});

test("admins switch guest mode on the user page without a restart", async ({ page, browser, baseURL }) => {
  const visitor = await browser.newContext({ baseURL });
  try {
    await loginFromFolder(page);
    await page.goto("/settings#users-main");
    const guestMode = page.locator(".item", { hasText: "Guest mode" });
    await expect(guestMode.locator("input")).toBeChecked();

    await guestMode.locator("label.switch").click();
    await expect(guestMode.locator("input")).toBeEnabled();
    await expect(guestMode.locator("input")).not.toBeChecked();
    const visitorPage = await visitor.newPage();
    await visitorPage.goto("/");
    await expect(visitorPage).toHaveURL(/\/login/);

    await guestMode.locator("label.switch").click();
    await expect(guestMode.locator("input")).toBeEnabled();
    await expect(guestMode.locator("input")).toBeChecked();
    await visitorPage.goto("/");
    await expectGuest(visitorPage);
  } finally {
    await visitor.close();
    // The other tests need guest mode
    await page.request.patch("/api/settings/config-file", {
      data: { auth: { methods: { guest: { enabled: true } } } },
    });
  }
});
