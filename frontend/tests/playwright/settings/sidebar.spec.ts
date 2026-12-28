import { expect, test } from "../test-setup.ts";

test("check default sidebar links are added to sidebar", async ({ page, checkForErrors }) => {
    await page.goto("/files/playwright%20+%20files/");
    await expect(page).toHaveTitle("Graham's Filebrowser - Files - playwright-files");
    const sidebarAnchors = page.locator(".sidebar-links .inner-card a.sidebar-link-button");
    await expect(sidebarAnchors).toHaveCount(4);

    const pwFiles = page.getByRole("link", { name: "playwright + files", exact: true });
    await expect(pwFiles).toBeVisible();
    await expect(sidebarAnchors.first()).toHaveAttribute("aria-label", "playwright + files");

    await page.getByRole("link", { name: "docker", exact: true }).waitFor({ state: "visible" });
    await page.getByRole("link", { name: "access", exact: true }).waitFor({ state: "visible" });
    checkForErrors();
});

test("check sidebar source links are formatted correctly", async ({ page, checkForErrors }) => {
    await page.goto("/files/playwright%20+%20files/");
    await expect(page).toHaveTitle("Graham's Filebrowser - Files - playwright-files");

    const pwFiles = page.getByRole("link", { name: "playwright + files", exact: true });

    await expect(pwFiles).toBeVisible();
    await expect(pwFiles).toHaveAttribute(
        "href",
        /playwright%20%2B%20files/,
    );
    await expect(pwFiles).toHaveClass(/source-button/);
    await expect(pwFiles).toHaveClass(/sidebar-link-button/);

    await expect(pwFiles.locator(".sidebar-item__icon")).toHaveText("hard_drive");

    // The state of the index is always there, with the details in a tooltip
    const status = page.locator(".sidebar-row", { has: pwFiles }).locator(".source-status");
    await expect(status).toHaveAttribute("data-status", "ready");
    await status.hover();
    await expect(page.locator(".floating-tooltip .index-info-table")).toBeVisible();

    checkForErrors();
});

test("storage lists one usage bar per source, below each other", async ({ page, checkForErrors }) => {
    await page.goto("/files/playwright%20+%20files/");
    const storage = page.locator(".sidebar-storage");
    const bars = storage.locator(".usage-info");
    await expect(bars.first()).toBeVisible();
    await expect(bars.first()).toHaveAttribute("data-source", "playwright + files");
    await expect(bars.first().locator(".usage-info__name")).toHaveText("playwright + files");
    await expect(bars.first().locator(".vue-simple-progress")).toBeVisible();
    await expect(bars.first().locator(".usage-info__text")).toHaveText(/^[\d.]+ \w+ of [\d.]+ \w+ used$/);

    await expect.poll(() => bars.count()).toBeGreaterThan(1);
    const [first, second] = [await bars.nth(0).boundingBox(), await bars.nth(1).boundingBox()];
    expect(second?.x).toBe(first?.x);
    expect(second?.y ?? 0).toBeGreaterThanOrEqual((first?.y ?? 0) + (first?.height ?? 0));

    checkForErrors();
});

test("source info icon shows tooltip without navigating", async ({ page, checkForErrors }) => {
    await page.goto("/files/playwright%20+%20files/");
    await expect(page).toHaveTitle("Graham's Filebrowser - Files - playwright-files");

    const infoIcon = page.locator('.usage-info[data-source="playwright + files"] .tooltip-info-icon');
    await expect(infoIcon).toBeVisible();

    const urlBefore = page.url();
    await infoIcon.click();

    await expect(page).toHaveURL(urlBefore);
    await expect(page.locator(".floating-tooltip")).toBeVisible();
    await expect(page.locator(".floating-tooltip .index-info-table")).toBeVisible();

    checkForErrors();
});

test("the arrow of a source opens its folders and stays open after a reload", async ({ page, checkForErrors }) => {
    await page.goto("/files/playwright%20+%20files/");
    await expect(page.locator(".file-tree-container")).toHaveCount(0);

    // A source that is not the open one
    const arrow = page.getByRole("button", { name: "Folders: docker", exact: true });
    await arrow.click();
    await expect(page).toHaveTitle("Graham's Filebrowser - Files - playwright-files");
    const tree = page.locator(".file-tree-container");
    await expect(tree.locator(".tree-node").first()).toBeVisible();
    await expect(tree.locator(".tree-node").first()).toHaveAttribute("href", /\/files\/docker\//);

    await page.reload();
    await expect(tree.locator(".tree-node").first()).toBeVisible();
    await arrow.click();
    await expect(tree).toHaveCount(0);

    checkForErrors();
});

test("the user menu is at the top right and has no quick toggles", async ({ page, checkForErrors }) => {
    await page.goto("/files/playwright%20+%20files/");
    await page.locator("header .user-menu button").click();
    await expect(page.locator(".pick-title")).toHaveText("admin");
    await expect(page.locator(".pick-item")).toHaveText([/Settings/, /Logout/]);
    await page.locator('.pick-item[data-id="settings"]').click();
    await expect(page).toHaveURL(/\/settings/);

    checkForErrors();
});

test("check sidebar Tools link is formatted correctly", async ({ page, checkForErrors }) => {
    await page.goto("/files/playwright%20+%20files/");
    const tools = page.getByRole("link", { name: "Tools", exact: true });

    await expect(tools).toBeVisible();
    await expect(tools).toHaveAttribute("href", /\/tools\/?$/);
    await expect(tools).toHaveClass(/sidebar-link-button/);
    await expect(tools).not.toHaveClass("active");

    await expect(tools.locator("i.material-symbols.link-icon")).toHaveText("build");
    await expect(tools.locator("span")).toHaveText("Tools");

    // Router path must match link.target "/tools" exactly (no trailing slash) or `active` is not applied.
    await page.goto("/tools");
    await expect(tools).toHaveClass(/active/);

    checkForErrors();
});

test("Edit Links opens customize prompt; Show tools in sidebar is on", async ({ page, checkForErrors }) => {
    await page.goto("/files/playwright%20+%20files/");
    await expect(page).toHaveTitle("Graham's Filebrowser - Files - playwright-files");

    await page.getByLabel("Edit Links").click();

    const prompt = page.locator('[aria-label="SidebarLinks-prompt"]');
    await expect(prompt).toBeVisible();
    await expect(prompt.locator(".prompt-title")).toHaveText("Customize Sidebar Links");
    await expect(
        prompt.getByText("Customize the links shown in your sidebar. Drag and drop to reorder."),
    ).toBeVisible();

    const showToolsToggle = prompt.locator(".toggle-container").filter({
        hasText: "Show tools",
    });
    await expect(showToolsToggle.locator('input[type="checkbox"]')).toBeChecked();

    await prompt.getByRole("button", { name: "Close" }).click();
    await expect(prompt).not.toBeVisible();

    checkForErrors();
});

test("docker source link goes to /files/docker; home lists all sources", async ({ page, checkForErrors }) => {
    await page.goto("/files/playwright%20+%20files/");
    await expect(page).toHaveTitle("Graham's Filebrowser - Files - playwright-files");

    const dockerLink = page.getByRole("link", { name: "docker", exact: true });
    await dockerLink.click();
    await expect(page).toHaveURL(/\/files\/docker\/?$/);

    await page.getByLabel("Navigate Home").click();

    await expect(page).toHaveTitle("Graham's Filebrowser - Files - Home");
    await expect(page.locator(".sidebar-link-button.active")).toHaveCount(0);
    await expect(page.locator(".listing-item")).toHaveCount(3);

    checkForErrors();
});
