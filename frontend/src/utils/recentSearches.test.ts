import { beforeEach, describe, expect, it } from "vitest";
import { addRecentSearch, clearRecentSearches, loadRecentSearches, removeRecentSearch } from "./recentSearches.ts";

beforeEach(() => localStorage.clear());

describe("recent searches", () => {
  it("has the newest first, each term once", () => {
    for (const term of ["a", "b", " a "]) addRecentSearch(term, "graham");
    expect(loadRecentSearches("graham")).toEqual(["a", "b"]);
  });

  it("keeps the last ten", () => {
    for (let i = 1; i <= 12; i++) addRecentSearch(`term ${i}`);
    expect(loadRecentSearches()).toHaveLength(10);
    expect(loadRecentSearches().at(-1)).toBe("term 3");
  });

  it("is separate for each user, and can be removed", () => {
    addRecentSearch("a", "graham");
    addRecentSearch("b", "graham");
    addRecentSearch("c", "other");
    expect(removeRecentSearch("a", "graham")).toEqual(["b"]);
    clearRecentSearches("graham");
    expect(loadRecentSearches("graham")).toEqual([]);
    expect(loadRecentSearches("other")).toEqual(["c"]);
  });

  it("ignores broken data", () => {
    localStorage.setItem("recentSearches:", "{");
    expect(loadRecentSearches()).toEqual([]);
    localStorage.setItem("recentSearches:", '["a", 1]');
    expect(loadRecentSearches()).toEqual(["a"]);
  });
});
