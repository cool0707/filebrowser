import { describe, expect, it } from "vitest";
import {
  memoAssetName,
  memoImageName,
  memoNameFromText,
  memoPlainText,
  newMemoName,
  numberedMemoName,
  removeMemoImage,
  setFreshMemo,
  takeFreshMemo,
} from "@/utils/memo.ts";
import { renderMemo } from "@/utils/memoRender.ts";

describe("memoPlainText", () => {
  it("leaves out Markdown signs and images", () => {
    expect(memoPlainText("![](assets/a.png)\n\n# Title\n- one\n- [ ] two\n- [x] **three**\n[link](https://x.test)")).toBe(
      "Title\n• one\n☐ two\n☑ three\nlink",
    );
  });

  it("keeps text that only looks similar", () => {
    expect(memoPlainText("a_b_c 2 * 3 * 4 #tag\n1. first")).toBe("a_b_c 2 * 3 * 4 #tag\n1. first");
  });
});

describe("memo names", () => {
  it("uses the first line, without characters some systems refuse", () => {
    expect(memoNameFromText("\n# a/b: c?\nrest")).toBe("a b c.textpack");
    expect(memoNameFromText("- [ ] 買い物")).toBe("買い物.textpack");
    expect(memoNameFromText("..")).toBe("");
    expect(memoNameFromText("![](assets/a.png)")).toBe("");
  });

  it("does not cut characters in half", () => {
    expect(memoNameFromText("😀".repeat(60))).toBe(`${"😀".repeat(40)}.textpack`);
  });

  it("numbers names that are taken", () => {
    const name = newMemoName("Memo", new Date(2026, 0, 2, 3, 4));
    expect(name).toBe("Memo 2026-01-02 0304.textpack");
    expect(numberedMemoName(name, 0)).toBe(name);
    expect(numberedMemoName(name, 2)).toBe("Memo 2026-01-02 0304 (2).textpack");
  });

  it("makes image names the server accepts", () => {
    expect(memoImageName("image/webp")).toMatch(/^img-\d{8}-[0-9a-f]{8}\.webp$/);
    expect(memoImageName("image/svg+xml")).toBeNull();
  });

  it("knows a new memo once", () => {
    setFreshMemo("s", "/a.textpack");
    expect(takeFreshMemo("s", "/a.textpack")).toBe(true);
    expect(takeFreshMemo("s", "/a.textpack")).toBe(false);
  });
});

describe("renderMemo", () => {
  const render = (text: string) => renderMemo(text, (name) => `https://files.test/asset?name=${encodeURIComponent(name)}`);

  it("points images to the memo they are in", () => {
    expect(render("![](assets/a%20b.png)")).toContain('src="https://files.test/asset?name=a%20b.png"');
    expect(memoAssetName("https://other.test/assets/a.png")).toBeNull();
  });

  it("shows images that are not saved yet", () => {
    expect(renderMemo("![](assets/a.png)", () => "blob:https://files.test/1")).toContain('src="blob:https://files.test/1"');
  });

  it("removes scripts", () => {
    const html = render('<img src=x onerror="alert(1)"><script>alert(1)</script>[a](javascript:alert(1))<iframe src="/"></iframe>');
    expect(html).not.toMatch(/onerror|<script|javascript:|<iframe/);
  });
});

describe("removeMemoImage", () => {
  it("removes only that image, and its line when it was alone", () => {
    const text = "a\n![](assets/one.png)\nb ![x](assets/one.png) c ![](assets/two.png)\n\nassets/one.png";
    expect(removeMemoImage(text, "one.png")).toBe("a\nb  c ![](assets/two.png)\n\nassets/one.png");
  });

  it("finds names with spaces, and does not take a longer name for it", () => {
    expect(removeMemoImage("![](assets/a%20b.png)", "a b.png")).toBe("");
    expect(removeMemoImage("![](assets/a.png.jpg)", "a.png")).toBe("![](assets/a.png.jpg)");
  });
});
