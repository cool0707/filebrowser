// Checks that the styles use the design tokens (see DESIGN.md).
// An exception needs a comment in the line above it: /* design-allow: reason */
import { readdirSync, readFileSync } from "node:fs";
import { relative } from "node:path";
import { fileURLToPath } from "node:url";
import postcss from "postcss";

const root = fileURLToPath(new URL("../", import.meta.url));

// Not part of the design system: tokens themselves, resets, the optional
// Halloween theme and the look of third-party or user content.
const SKIPPED = /css\/(_variables|reset|fonts|halloween)\.css$|views\/files\/(Doc|Markdown|plyr|Epub)Viewer\.vue$|views\/files\/Editor\.vue$|files\/TextPreview\.vue$/;
// Sizes follow the size slider of the list, so they are relative (em).
const SCALED = /css\/(listing|mobile)\.css$|files\/(ListingItem|Icon|AudioPanel)\.vue$/;
// The file type palette.
const PALETTE = /files\/Icon\.vue$/;

const COLOR = /#[0-9a-f]{3,8}\b|\b(rgba?|hsla?)\(|(?<![\w-])(white|whitesmoke|black|gr[ae]y|lightgr[ae]y|red|green|blue|orange|yellow)(?![\w-])/i;
const LENGTH = /(?<![\w.-])(\d*\.?\d+)(px|rem|em)(?![\w-])/g;
// Longer distances are layout, not rhythm.
const MAX_SPACE = 56;

const toPx = (number, unit) => Number(number) * (unit === "px" ? 1 : 16);
const withoutFunctions = (value) => value.replace(/(var|calc|min|max|clamp|env)\((?:[^()]|\((?:[^()]|\([^()]*\))*\))*\)/g, "");

function problemOf(prop, value, file) {
  const scaled = SCALED.test(file);
  if (!prop.startsWith("--") && !(PALETTE.test(file) && prop === "color") && COLOR.test(value.replace(/url\([^)]*\)/g, ""))) {
    return "use a color token";
  }
  const plain = withoutFunctions(value);
  if (prop === "font-size" && /\d(px|rem|em)/.test(plain) && plain !== "1em" && !(scaled && /\dem$/.test(plain))) {
    return "use --text-* or --symbol-*";
  }
  if (prop === "font-weight" && /\d|bold/.test(plain)) return "use --weight-*";
  if (/^border(-\w+-\w+)?-radius$/.test(prop) && /\d(px|rem|em)/.test(plain)) return "use --radius-*";
  if (/^(box|text)-shadow$/.test(prop) && !/^(none|unset|var\(\s*--[\w-]+(, .*)?\))$/.test(value)) return "use --shadow-* or --ring";
  if (/^(padding|margin|gap|row-gap|column-gap)(-|$)/.test(prop)) {
    for (const [, number, unit] of plain.matchAll(LENGTH)) {
      const px = toPx(number, unit);
      if (px > 1 && px <= MAX_SPACE && !(scaled && unit === "em")) return "use --space-*";
    }
  }
  return null;
}

const files = readdirSync(`${root}src`, { recursive: true })
  .map((name) => `${root}src/${name}`)
  .filter((name) => /\.(vue|css)$/.test(name) && !SKIPPED.test(name));

const problems = [];
for (const file of files) {
  const source = readFileSync(file, "utf8");
  const blocks = file.endsWith(".vue")
    ? [...source.matchAll(/<style[^>]*>([\s\S]*?)<\/style>/g)].map((m) => ({ css: m[1], at: m.index + m[0].indexOf(m[1]) }))
    : [{ css: source, at: 0 }];
  for (const { css, at } of blocks) {
    const offset = source.slice(0, at).split("\n").length - 1;
    postcss.parse(css).walkDecls((decl) => {
      const before = decl.prev();
      if (before?.type === "comment" && before.text.startsWith("design-allow:")) return;
      const value = decl.value.replace(/\s+/g, " ");
      const problem = problemOf(decl.prop, value, file);
      if (problem) problems.push(`${relative(root, file)}:${offset + decl.source.start.line}  ${decl.prop}: ${value}  (${problem})`);
    });
  }
}

if (problems.length > 0) {
  console.error(`${problems.join("\n")}\n\n❌ ${problems.length} styles bypass the design tokens, see DESIGN.md`);
  process.exit(1);
}
console.log(`✅ ${files.length} files use the design tokens`);
