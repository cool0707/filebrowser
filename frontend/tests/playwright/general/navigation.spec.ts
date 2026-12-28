import type { Page } from "@playwright/test";
import { expect, test } from "../test-setup.ts";

test("home lists the sources like folders", async ({ page, checkForErrors }) => {
  await page.goto("/files/");
  await expect(page).toHaveTitle("Graham's Filebrowser - Files - Home");
  const sources = page.locator(".listing-item");
  await expect(sources).toHaveCount(2);

  // Nothing can be changed there
  await expect(page.locator('[data-testid="file-actions-ready"]')).toHaveCount(0);

  await page.locator('.listing-item[aria-label="playwright + files"]').click();
  await expect(page).toHaveTitle("Graham's Filebrowser - Files - playwright-files");
  await page.locator('a[aria-label="myfolder"]').dblclick();
  await expect(page).toHaveTitle("Graham's Filebrowser - Files - myfolder");
  await page.locator('#breadcrumbs a[aria-label="Home"]').click();
  await expect(page).toHaveTitle("Graham's Filebrowser - Files - Home");
  await expect(sources).toHaveCount(2);
  checkForErrors();
});

test("navigate with hash in file name", async({ page, checkForErrors }) => {
  await page.goto("/files/playwright%20+%20files/");
  await expect(page).toHaveTitle("Graham's Filebrowser - Files - playwright-files");
  await page.locator('a[aria-label="folder#hash"]').waitFor({ state: 'visible' });
  await page.locator('a[aria-label="folder#hash"]').dblclick();
  await expect(page).toHaveTitle("Graham's Filebrowser - Files - folder#hash");
  await page.locator('a[aria-label="file#.sh"]').waitFor({ state: 'visible' });
  await page.locator('a[aria-label="file#.sh"]').dblclick();
  await expect(page).toHaveTitle("Graham's Filebrowser - Files - file#.sh");
  await expect(page.locator('.topTitle')).toHaveText('file#.sh');
  checkForErrors()
})

test("breadcrumbs navigation checks", async({ page, checkForErrors }) => {
  await page.goto("/files/playwright%20+%20files/myfolder");
  await page.locator('#breadcrumbs').waitFor();
  let spanChildrenCount = await page.locator('#breadcrumbs > ul > li.item').count();
  expect(spanChildrenCount).toBe(2); // the source and the folder
  let breadCrumbLink = page.locator('a[aria-label="breadcrumb-link-myfolder"]')
  await expect(breadCrumbLink.locator('.breadcrumb-text')).toHaveText("myfolder");

  await page.goto("/files/playwright%20+%20files/myfolder/testdata");
  await page.locator('#breadcrumbs').waitFor();
  spanChildrenCount = await page.locator('#breadcrumbs > ul > li.item').count();
  expect(spanChildrenCount).toBe(3);
  breadCrumbLink = page.locator('a[aria-label="breadcrumb-link-testdata"]')
  await expect(breadCrumbLink.locator('.breadcrumb-text')).toHaveText("testdata");

  await page.goto("/files/playwright%20+%20files/files");
  await page.locator('#breadcrumbs').waitFor();
  spanChildrenCount = await page.locator('#breadcrumbs > ul > li.item').count();
  expect(spanChildrenCount).toBe(2); // the source and the folder
  breadCrumbLink = page.locator('a[aria-label="breadcrumb-link-files"]')
  await expect(breadCrumbLink.locator('.breadcrumb-text')).toHaveText("files");
  checkForErrors();
});

test("navigate from search item", async({ page, checkForErrors }) => {
  await page.goto("/files/playwright%20+%20files/");
  await expect(page).toHaveTitle("Graham's Filebrowser - Files - playwright-files");
  await page.locator('#search-bar-input').click()
  await page.locator('#search-input').fill('for testing');
  await expect(page.locator('#result-list')).toHaveCount(1);
  await page.locator('li[aria-label="for testing.md"]').click();
  await expect(page).toHaveTitle("Graham's Filebrowser - Files - for testing.md");
  await expect(page.locator('.topTitle')).toHaveText('for testing.md');
  checkForErrors()
});

test("use quick jump", async({ page, checkForErrors }) => {
  await page.goto("/files/playwright%20%2B%20files/myfolder/testdata/gray-sample.jpg");
  await expect(page).toHaveTitle("Graham's Filebrowser - Files - gray-sample.jpg");

  // drag next button to the left to open quick jump list
  const nextButton = page.locator('button[aria-label="Next"]');
  await nextButton.waitFor({ state: "visible" });
  const box = await nextButton.boundingBox();
  if (!box) throw new Error("Could not get bounding box of Next button");
  const startX = box.x + box.width / 2;
  const startY = box.y + box.height / 2;
  await page.mouse.move(startX, startY);
  await page.mouse.down();
  await page.mouse.move(startX - 200, startY);
  await page.mouse.up();

  const quickJumpWindow = page.locator('div.floating-window[aria-label="file-list-prompt"]');
  await expect(quickJumpWindow).toBeVisible();
  await page.locator('div[aria-label="20130612_142406.jpg"]').click();
  await expect(page).toHaveTitle("Graham's Filebrowser - Files - 20130612_142406.jpg");
  await expect(page.locator('.topTitle')).toHaveText('20130612_142406.jpg');
  await expect(quickJumpWindow).toBeHidden();
  checkForErrors();
})

const TEST_PATH = "/files/playwright%20%2B%20files/myfolder/testdata";

test("next/previous follow the name order of the folder", async({ page, checkForErrors }) => {
  const next = page.locator('button[aria-label="Next"]');
  const previous = page.locator('button[aria-label="Previous"]');

  await page.goto(`${TEST_PATH}/20130612_142406.jpg`);
  await expect(page).toHaveTitle("Graham's Filebrowser - Files - 20130612_142406.jpg");
  await next.waitFor({ state: "visible" });
  await expect(previous).toBeHidden();

  await next.click();
  await expect(page).toHaveTitle("Graham's Filebrowser - Files - clip-a.webm");
  await next.click();
  await expect(page).toHaveTitle("Graham's Filebrowser - Files - clip-b.webm");
  await next.click();
  await expect(page).toHaveTitle("Graham's Filebrowser - Files - file_example_WMV_480_1_2MB.wmv");
  await next.click();
  await expect(page).toHaveTitle("Graham's Filebrowser - Files - gray-sample.jpg");
  await next.click();
  await expect(page).toHaveTitle("Graham's Filebrowser - Files - gray-sample.webp");

  await previous.click();
  await expect(page).toHaveTitle("Graham's Filebrowser - Files - gray-sample.jpg");
  await previous.click();
  await expect(page).toHaveTitle("Graham's Filebrowser - Files - file_example_WMV_480_1_2MB.wmv");
  await previous.click();
  await expect(page).toHaveTitle("Graham's Filebrowser - Files - clip-b.webm");
  await previous.click();
  await expect(page).toHaveTitle("Graham's Filebrowser - Files - clip-a.webm");
  await previous.click();
  await expect(page).toHaveTitle("Graham's Filebrowser - Files - 20130612_142406.jpg");
  await expect(previous).toBeHidden();
  checkForErrors();
});

test("the last breadcrumb opens the menu of the folder", async({ page, checkForErrors }) => {
  await page.goto(`${TEST_PATH}/`);
  await page.locator('#breadcrumbs > ul > li.item').last().locator('a').click();
  await expect(page.locator('#context-menu button[aria-label="Info"]')).toBeVisible();
  await expect(page).toHaveTitle("Graham's Filebrowser - Files - testdata");
  checkForErrors();
});

test("next/previous follow the listing sort order", async({ page, checkForErrors }) => {
  await page.goto(`${TEST_PATH}/`);
  await expect(page).toHaveTitle("Graham's Filebrowser - Files - testdata");
  const items = page.locator('.listing-items a.listing-item');
  await expect(items.first()).toHaveAttribute("aria-label", "20130612_142406.jpg");

  // reverse name sorting
  await page.locator('.listing-item-header .name').click();
  await expect(items.first()).toHaveAttribute("aria-label", "sample-640x480.mp4");
  const names = await items.evaluateAll((els) => els.map((el) => el.getAttribute("aria-label")));
  expect(names).toEqual([
    "sample-640x480.mp4",
    "IMG_2578.JPG",
    "gray-sample.webp",
    "gray-sample.jpg",
    "file_example_WMV_480_1_2MB.wmv",
    "clip-b.webm",
    "clip-a.webm",
    "20130612_142406.jpg",
  ]);

  // open the second item
  await page.locator('a[aria-label="IMG_2578.JPG"]').dblclick();
  await expect(page).toHaveTitle("Graham's Filebrowser - Files - IMG_2578.JPG");
  await page.locator('button[aria-label="Next"]').click();
  await expect(page).toHaveTitle("Graham's Filebrowser - Files - gray-sample.webp");
  await page.locator('button[aria-label="Previous"]').click();
  await expect(page).toHaveTitle("Graham's Filebrowser - Files - IMG_2578.JPG");
  checkForErrors();
});

test("listing highlights the item we navigated with next/previous after closing", async({ page, checkForErrors }) => {
  await page.goto(`${TEST_PATH}/`);
  await expect(page).toHaveTitle("Graham's Filebrowser - Files - testdata");
  await page.locator('a[aria-label="gray-sample.jpg"]').dblclick();
  await expect(page).toHaveTitle("Graham's Filebrowser - Files - gray-sample.jpg");

  await page.locator('button[aria-label="Next"]').click();
  await expect(page).toHaveTitle("Graham's Filebrowser - Files - gray-sample.webp");

  await page.locator('button[aria-label="Close"]').click();
  await expect(page).toHaveTitle("Graham's Filebrowser - Files - testdata");
  // the item we ended on, not the one we opened, is selected
  await expect(page.locator('a[aria-label="gray-sample.webp"]')).toHaveAttribute("aria-selected", "true");
  await expect(page.locator('a[aria-label="gray-sample.jpg"]')).not.toHaveAttribute("aria-selected", "true");
  checkForErrors();
});

async function quickSearch(page: Page, term: string) {
  await page.goto("/files/playwright%20+%20files/");
  await page.locator('#search-bar-input').click();
  await page.locator('#search-input').fill(term);
  const entries = page.locator('#result-list li.search-entry');
  await expect(entries.first()).toBeVisible();
  await expect(page.locator('#search')).not.toHaveClass(/ongoing/);
  return entries;
}

test("the search options narrow the search and open all results", async({ page, checkForErrors }) => {
  const entries = await quickSearch(page, "sample");
  await page.locator('.search-chip[data-chip="type"] button').click();
  await page.locator('.pick-item[data-id="type:video"]').click();
  await expect(page.locator('#result-list li[aria-label="sample-640x480.mp4"]')).toBeVisible();
  await expect(page.locator('#result-list li[aria-label="gray-sample.jpg"]')).toHaveCount(0);

  // the options have the same type, and a reset clears it
  await page.locator('.search-options-button').click();
  const options = page.locator('form.search-options');
  await expect(options.locator('button[aria-label="All File Types"]')).toHaveText(/Videos/);
  await options.locator('button[aria-label="Reset"]').click();
  await expect(options.locator('button[aria-label="All File Types"]')).toHaveText(/All File Types/);
  await expect(options.locator('button[aria-label="Search"]')).toBeDisabled();

  await page.keyboard.press("Escape");
  await expect(options).toHaveCount(0);
  await page.locator('#search-input').fill("gray-sample");
  await expect(entries.first()).toBeVisible();
  await page.locator('#search-input').press("Enter");
  await expect(page).toHaveURL(/tools\/advancedSearch\?.*term=gray-sample/);
  await expect(page.locator('a.listing-item[aria-label="gray-sample.jpg"]')).toBeVisible();
  checkForErrors();
});

test("recent searches can be used again and removed", async({ page, checkForErrors }) => {
  await quickSearch(page, "gray-sample");
  await page.locator('#search-input').press("Enter");
  await expect(page).toHaveURL(/tools\/advancedSearch/);
  const entries = await quickSearch(page, "for testing");
  await entries.first().locator("a").click();
  await expect(page).toHaveTitle("Graham's Filebrowser - Files - for testing.md");

  await page.goto("/files/playwright%20+%20files/");
  await page.locator('#search-bar-input').click();
  const recent = page.locator('.recent-search__term span');
  await expect(recent).toHaveText(["for testing", "gray-sample"]);
  await recent.last().click();
  await expect(page.locator('#search-input')).toHaveValue("gray-sample");
  await expect(page.locator('#result-list li[aria-label="gray-sample.jpg"]')).toBeVisible();
  await expect(recent).toHaveCount(0);

  await page.locator('#search-input').fill("");
  await page.locator('.recent-search').last().hover();
  await page.locator('.recent-search__remove').last().click();
  await expect(recent).toHaveText(["for testing"]);
  await page.locator('.recent-searches__title button').click();
  await expect(recent).toHaveCount(0);
  await expect(page.locator('.searchPrompt')).toBeVisible();
  checkForErrors();
});

test("next/previous follow the quick search result order", async({ page, checkForErrors }) => {
  const entries = await quickSearch(page, "jpg");
  const names = await entries.evaluateAll((els) => els.map((el) => el.getAttribute("aria-label")));
  // natural/alphabetical order, not the raw order that came from the api
  expect(names).toEqual([
    "20130612_142406.jpg",
    "gray-sample.jpg",
    "HAND_C.jpg",
    "HAND_N .jpg",
    "HAND_S.jpg",
    "IMG_2578.JPG",
  ]);

  await entries.nth(1).locator("a").click();
  await expect(page).toHaveTitle("Graham's Filebrowser - Files - gray-sample.jpg");

  const next = page.locator('button[aria-label="Next"]');
  const previous = page.locator('button[aria-label="Previous"]');
  await next.waitFor({ state: "visible" });
  await next.click();
  await expect(page).toHaveTitle("Graham's Filebrowser - Files - HAND_C.jpg");
  await previous.click();
  await expect(page).toHaveTitle("Graham's Filebrowser - Files - gray-sample.jpg");
  await previous.click();
  await expect(page).toHaveTitle("Graham's Filebrowser - Files - 20130612_142406.jpg");
  await expect(previous).toBeHidden();
  checkForErrors();
});

test("closing a quick search result returns and scrolls to it in the panel", async({ page, checkForErrors }) => {
  const entries = await quickSearch(page, "jpg");
  const names = await entries.evaluateAll((els) => els.map((el) => el.getAttribute("aria-label")));
  const last = names.at(-1);
  const beforeLast = names.at(-2);

  await entries.last().locator("a").click();
  await expect(page).toHaveTitle(`Graham's Filebrowser - Files - ${last}`);
  await page.locator('button[aria-label="Previous"]').click();
  await expect(page).toHaveTitle(`Graham's Filebrowser - Files - ${beforeLast}`);

  await page.locator('button[aria-label="Close"]').click();
  await expect(page).toHaveTitle("Graham's Filebrowser - Files - playwright-files");
  await expect(page.locator('#search-input')).toHaveValue("jpg");

  const returned = page.locator(`#result-list li.search-entry[aria-label="${beforeLast}"]`);
  await expect(returned).toHaveClass(/current-item/);
  await expect(returned).toBeInViewport();
  checkForErrors();
});
