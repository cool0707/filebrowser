import { describe, expect, it } from "vitest";
import { folderLinks } from "./folderLinks.ts";

describe("folderLinks", () => {
  it("has nothing for the root", () => {
    expect(folderLinks("/", "/files/data/")).toEqual([]);
    expect(folderLinks("", "/files/data/")).toEqual([]);
  });

  it("lists every folder from the top down", () => {
    expect(folderLinks("/a/b #1/", "/files/data/")).toEqual([
      { name: "a", url: "/files/data/a/", path: "/a" },
      { name: "b #1", url: "/files/data/a/b%20%231/", path: "/a/b #1" },
    ]);
  });
});
