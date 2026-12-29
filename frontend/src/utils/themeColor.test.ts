import { afterEach, describe, expect, it } from "vitest";
import { isCustomThemeColor, toHexColor } from "./themeColor.ts";

afterEach(() => document.documentElement.removeAttribute("style"));

describe("theme color", () => {
  it("tells custom colors from presets", () => {
    expect(isCustomThemeColor("#12ab34")).toBe(true);
    expect(isCustomThemeColor("var(--red)")).toBe(false);
    expect(isCustomThemeColor("")).toBe(false);
  });

  it("gives the hex value of colors and variables", () => {
    document.documentElement.style.setProperty("--red", "#F44336");
    expect(toHexColor("#12AB34")).toBe("#12ab34");
    expect(toHexColor("var(--red)")).toBe("#f44336");
  });
});
