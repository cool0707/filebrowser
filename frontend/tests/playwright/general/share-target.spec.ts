import type { Page } from "@playwright/test";
import { expect, test } from "../test-setup.ts";

/** What the system does when the user picks the installed app in the share sheet */
async function shareFromOtherApp(page: Page, files: { name: string; mimeType: string; buffer: Buffer }[]) {
  await page.evaluate(() => {
    const form = document.createElement("form");
    form.id = "share-sheet";
    form.method = "POST";
    form.enctype = "multipart/form-data";
    form.action = "/share-target";
    const input = document.createElement("input");
    input.type = "file";
    input.name = "files";
    input.multiple = true;
    form.append(input);
    document.body.append(form);
  });
  await page.locator("#share-sheet input").setInputFiles(files);
  await page.evaluate(() => (document.querySelector("#share-sheet") as HTMLFormElement).submit());
}

async function waitForWorker(page: Page) {
  await page.waitForFunction(async () => {
    const registration = await navigator.serviceWorker.getRegistration("/share-target");
    return registration?.active?.state === "activated";
  });
}

test("saves files shared from another app in the picked folder", async ({ page }) => {
  await page.goto("/files/");
  await waitForWorker(page);
  await shareFromOtherApp(page, [
    { name: "共有 #1.txt", mimeType: "text/plain", buffer: Buffer.from("shared one") },
    { name: "shared-2.txt", mimeType: "text/plain", buffer: Buffer.from("shared two") },
  ]);

  const dialog = page.locator("div[aria-label='save-shared-prompt']");
  await expect(dialog).toContainText("2 Files");
  await dialog.locator(".listing-item", { hasText: "myfolder" }).dblclick();
  await expect(dialog.locator(".unified-path-picker")).toContainText("/myfolder/");
  await dialog.getByRole("button", { name: "Upload", exact: true }).click();

  await expect(page).toHaveURL(/\/myfolder\/?$/);
  const upload = page.locator("div[aria-label='upload-prompt']");
  await expect(upload.locator(".upload-item")).toHaveCount(2);
  const content = async (name: string) =>
    (await page.request.get(`/api/resources/download?source=${encodeURIComponent("playwright + files")}&file=${encodeURIComponent(`/myfolder/${name}`)}`)).text();
  await expect.poll(() => content("共有 #1.txt")).toBe("shared one");
  await expect.poll(() => content("shared-2.txt")).toBe("shared two");
});

test("says so when the service worker did not get the files", async ({ page }) => {
  await page.goto("/files/");
  await waitForWorker(page);
  await page.evaluate(async () => {
    await (await navigator.serviceWorker.getRegistration("/share-target"))?.unregister();
  });
  await shareFromOtherApp(page, [{ name: "lost.txt", mimeType: "text/plain", buffer: Buffer.from("lost") }]);
  await expect(page.getByText("The shared files could not be received.").first()).toBeVisible();
  await expect(page.locator("div[aria-label='save-shared-prompt']")).toHaveCount(0);
});
