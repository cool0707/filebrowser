// import { Page } from "@playwright/test";
import { ensureUserDarkMode, test } from "../test-setup.ts";

//const jpgQuality = 85;

// this file has playwright tests that create screenshots of the UI
test("setup theme", async ({ page, theme }) => {
  if (theme === 'light') {
    await ensureUserDarkMode(page, false);
  }
});
