import { describe, expect, it } from "vitest";
import { insertMemoImage, joinMemo, splitMemo } from "@/utils/memoBlocks.ts";

const parts = (text: string) =>
  splitMemo(text).map((block) => (block.image === null ? text.slice(block.start, block.end) : { image: block.image }));

describe("splitMemo", () => {
  it("has text around every image", () => {
    expect(parts("a\n\n![](assets/1.png)\n![x](assets/a%20b.png)\n\nb\nc\n")).toEqual([
      "a", { image: "1.png" }, "", { image: "a b.png" }, "b\nc\n",
    ]);
    expect(parts("![](assets/1.png)")).toEqual(["", { image: "1.png" }, ""]);
  });

  it("keeps a text without images as it is", () => {
    expect(parts("")).toEqual([""]);
    expect(parts("\n  a\n\n")).toEqual(["\n  a\n\n"]);
  });

  it("leaves images in a sentence, a list, code or elsewhere in the text", () => {
    for (const text of [
      "a ![](assets/1.png)",
      "- ![](assets/1.png)",
      "```\n![](assets/1.png)\n```",
      "![](https://other.test/1.png)",
    ]) expect(parts(text)).toEqual([text]);
    expect(parts("```\nx\n```\n![](assets/1.png)")).toEqual(["```\nx\n```", { image: "1.png" }, ""]);
  });
});

describe("joinMemo", () => {
  it("separates text from images with an empty line", () => {
    expect(joinMemo("I", "a", "J")).toBe("I\n\na\n\nJ");
    expect(joinMemo("I", "", "J")).toBe("I\n\nJ");
    expect(joinMemo("", "a", "")).toBe("a");
    expect(joinMemo("I", "", "")).toBe("I\n");
    expect(joinMemo("", "", "J")).toBe("J");
  });
});

describe("insertMemoImage", () => {
  it("splits the text at the position", () => {
    const { text, end } = insertMemoImage("ab", 1, "1.png");
    expect(text).toBe("a\n\n![](assets/1.png)\n\nb");
    expect(text.slice(0, end)).toBe("a\n\n![](assets/1.png)");
  });

  it("works at the start and end", () => {
    expect(insertMemoImage("", 0, "1.png").text).toBe("![](assets/1.png)\n");
    expect(insertMemoImage("a\n", 99, "1.png").text).toBe("a\n\n![](assets/1.png)\n");
  });

  it("does not break another image", () => {
    expect(insertMemoImage("![](assets/1.png)", 5, "2.png").text).toBe("![](assets/1.png)\n\n![](assets/2.png)\n");
  });
});
