const FALLBACK = "#1976d2";

/** True for a color outside the presets, which are all CSS variables such as var(--red). */
export function isCustomThemeColor(color: string): boolean {
  return color !== "" && !color.startsWith("var(");
}

/** Any CSS color as #rrggbb, the only format <input type="color"> takes. */
export function toHexColor(color: string): string {
  const variable = /^var\((--[\w-]+)\)$/.exec(color.trim())?.[1];
  const value = variable
    ? getComputedStyle(document.documentElement).getPropertyValue(variable).trim()
    : color.trim();
  if (/^#[0-9a-f]{6}$/i.test(value)) {
    return value.toLowerCase();
  }
  // The canvas turns names, rgb() and the like into hex and ignores what is invalid
  const context = document.createElement("canvas").getContext("2d");
  if (!context) {
    return FALLBACK;
  }
  context.fillStyle = FALLBACK;
  context.fillStyle = value;
  const hex = String(context.fillStyle);
  return /^#[0-9a-f]{6}$/.test(hex) ? hex : FALLBACK;
}
