import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

const { mutations, notify } = vi.hoisted(() => ({
  mutations: { showPrompt: vi.fn() },
  notify: { showInfoToast: vi.fn() },
}));
vi.mock("@/store/index.ts", () => ({ mutations }));
vi.mock("@/notify/index.ts", () => ({ notify }));
vi.mock("@/i18n/index.ts", () => ({ default: { global: { t: (key: string) => key } } }));
import { clipboardBlobsToFiles, clipboardFileName, getClipboardFiles, readClipboardFiles } from "./clipboardFiles.ts";

const item = (contents: Record<string, string>) => ({
  types: Object.keys(contents),
  getType: (type: string) => Promise.resolve(new Blob([contents[type] ?? ""], { type })),
});
const stubClipboard = (clipboard: unknown) => vi.stubGlobal("navigator", { clipboard });

describe("clipboard files", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    vi.spyOn(console, "warn").mockImplementation(() => {});
  });
  afterEach(() => {
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
  });

  it("names files after the time and type", () => {
    const date = new Date(2026, 11, 28, 1, 2, 3);
    expect(clipboardFileName("text/plain", date)).toBe("clipboard_20261228-010203.txt");
    expect(clipboardFileName("image/png", date)).toBe("clipboard_20261228-010203.png");
    expect(clipboardFileName("image/jpeg", date, 1)).toBe("clipboard_20261228-010203_2.jpg");
    expect(clipboardBlobsToFiles([new Blob(["a"], { type: "text/plain;charset=utf-8" })], date)[0]?.name).toBe(
      "clipboard_20261228-010203.txt",
    );
  });

  it("reads an image, and prefers text when both are offered", async () => {
    stubClipboard({ read: () => Promise.resolve([item({ "text/html": "<img>", "image/png": "png" })]) });
    expect((await readClipboardFiles())?.map((file) => file.type)).toEqual(["image/png"]);
    stubClipboard({ read: () => Promise.resolve([item({ "image/png": "png", "text/plain": "cells" })]) });
    expect((await readClipboardFiles())?.map((file) => file.type)).toEqual(["text/plain"]);
  });

  it("says so when the clipboard is empty", async () => {
    stubClipboard({ read: () => Promise.resolve([item({ "text/plain": " " })]) });
    expect(await getClipboardFiles()).toEqual([]);
    expect(notify.showInfoToast).toHaveBeenCalledWith("prompts.clipboardEmpty");
  });

  it.each([
    ["missing (http)", undefined],
    ["refused", { read: () => Promise.reject(new Error("NotAllowedError")) }],
  ])("asks to paste by hand when the clipboard is %s", async (_name, clipboard) => {
    stubClipboard(clipboard);
    const pasted = [new File(["x"], "x.txt")];
    mutations.showPrompt.mockImplementation((prompt) => prompt.confirm(pasted));
    expect(await getClipboardFiles()).toBe(pasted);
    mutations.showPrompt.mockImplementation((prompt) => prompt.cancel());
    expect(await getClipboardFiles()).toEqual([]);
  });
});
