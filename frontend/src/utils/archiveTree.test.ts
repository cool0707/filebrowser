import { describe, expect, it } from "vitest";
import {
  type ArchiveEntry, archiveItems, archiveLinks, archiveUpQuery, decodeText, isBrowsableArchive, looksBinary,
} from "./archiveTree.ts";

const entry = (index: number, path: string, extra: Partial<ArchiveEntry> = {}): ArchiveEntry => ({
  index, path, size: 1, modified: "2024-05-01T10:00:00Z", ...extra,
});

describe("archiveTree", () => {
  it("recognises archives", () => {
    for (const name of ["a.zip", "B.ZIP", "a.7z", "a.rar", "a.tar", "a.tar.gz", "a.tgz", "a.tar.xz", "a.tbz"]) {
      expect(isBrowsableArchive(name), name).toBe(true);
    }
    for (const name of ["a.gz", "zip", "a.zip.txt", "a.docx"]) expect(isBrowsableArchive(name), name).toBe(false);
  });

  it("shows folders that have no entry of their own", () => {
    const entries = [entry(0, "a/b/c.txt"), entry(1, "a/d.txt"), entry(2, "e.txt"), entry(3, "ab.txt")];
    expect(archiveItems(entries, "").map(({ name, isDir, index }) => [name, isDir, index])).toEqual([
      ["a", true, undefined], ["e.txt", false, 2], ["ab.txt", false, 3],
    ]);
    expect(archiveItems(entries, "a").map((item) => item.path)).toEqual(["a/b", "a/d.txt"]);
  });

  it("uses the date of a folder entry wherever it comes", () => {
    const folder = entry(1, "a", { isDir: true });
    for (const entries of [[folder, entry(0, "a/x")], [entry(0, "a/x"), folder]]) {
      expect(archiveItems(entries, "")).toMatchObject([{ name: "a", isDir: true, modified: "2024-05-01T10:00:00Z" }]);
    }
  });

  it("reads times without a zone as local and leaves out missing ones", () => {
    const [local, none] = archiveItems([
      entry(0, "a", { localTime: true }), entry(1, "b", { modified: "0001-01-01T00:00:00Z" }),
    ], "");
    expect(local?.modified).toBe("2024-05-01T10:00:00");
    expect(none?.modified).toBe("");
  });

  it("goes up one level at a time", () => {
    expect(archiveUpQuery({ inside: "a/b", entry: "3" })).toEqual({ inside: "a/b" });
    expect(archiveUpQuery({ inside: "a/b" })).toEqual({ inside: "a" });
    expect(archiveUpQuery({ inside: "a" })).toEqual({});
    expect(archiveUpQuery({ entry: "3" })).toEqual({});
    expect(archiveUpQuery({})).toBeNull();
  });

  it("links to the archive and its folders", () => {
    expect(archiveLinks("x.zip", "/files/s/x.zip", { inside: "a&b/c" }).map((link) => link.url)).toEqual([
      "/files/s/x.zip", "/files/s/x.zip?inside=a%26b", "/files/s/x.zip?inside=a%26b%2Fc",
    ]);
  });

  it("decodes text", () => {
    expect(decodeText(new TextEncoder().encode("日本語"))).toBe("日本語");
    expect(decodeText(new Uint8Array([0x93, 0xfa, 0x96, 0x7b]), "ja")).toBe("日本");
    expect(looksBinary(new Uint8Array([1, 0, 2]))).toBe(true);
    expect(looksBinary(new Uint8Array([0xff, 0xfe, 0x41, 0]))).toBe(false);
  });
});
