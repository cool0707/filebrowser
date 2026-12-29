import { expect, test } from "../test-setup.ts";

test("change the config file", async ({ page, checkForErrors }) => {
  await page.goto("/settings#systemAdmin-main");
  const search = page.getByRole("searchbox", { name: "Search" });
  const save = page.getByRole("button", { name: "Save", exact: true });
  const pending = page.getByText("Saved changes are waiting for a restart of the server.");

  // Applies at once
  await search.fill("server.maxArchiveSize");
  const archiveSize = page.getByLabel("Max archive size", { exact: true });
  await archiveSize.fill("21");
  await archiveSize.blur();
  await save.click();
  await expect(save).toBeHidden();
  await expect(archiveSize).toHaveValue("21");
  await expect(pending).toBeHidden();

  // Needs a restart
  await search.fill("server.numImageProcessors");
  const processors = page.getByLabel("Num image processors", { exact: true });
  await processors.fill("3");
  await processors.blur();
  await save.click();
  await expect(pending).toBeVisible();
  await expect(page.getByRole("button", { name: "Restart", exact: true })).toBeEnabled();

  // Back to the defaults
  await processors.fill("");
  await processors.blur();
  await search.fill("server.maxArchiveSize");
  await archiveSize.fill("");
  await archiveSize.blur();
  await save.click();
  await expect(pending).toBeHidden();
  checkForErrors();
});

test("the server refuses a config it could not start with", async ({ page, checkForErrors }) => {
  await page.goto("/settings#systemAdmin-main");
  await page.getByRole("searchbox", { name: "Search" }).fill("server.numImageProcessors");
  const processors = page.getByLabel("Num image processors", { exact: true });
  await processors.fill("0");
  await processors.blur();
  await page.getByRole("button", { name: "Save", exact: true }).click();
  await expect(page.getByRole("alert")).toContainText("server.numImageProcessors must be at least 1");
  await page.getByRole("button", { name: "Cancel", exact: true }).click();
  await expect(page.getByRole("alert")).toBeHidden();
  checkForErrors(0, 1);
});
