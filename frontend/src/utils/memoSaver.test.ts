import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { Memo } from "@/utils/memo.ts";
import { createMemoSaver, type MemoSaveBody, RETRY_DELAY, SAVE_DELAY } from "@/utils/memoSaver.ts";

const IMAGE = "img-20261230-0123abcd.png";
const base: Memo = { text: "a", hidden: false, color: "", assets: [], revision: "1" };
const content = (text: string) => ({ text, hidden: false, color: "" });
const failure = (status: number) => Object.assign(new Error("failed"), { status });

function setup(memo: Memo = base) {
  let revision = 1;
  const send = vi.fn(async (_body: MemoSaveBody, _images: Map<string, Blob>) => ({ revision: String(++revision) }));
  const load = vi.fn(async () => base);
  const onStatus = vi.fn();
  const saver = createMemoSaver({ memo, send, load, onStatus });
  return { saver, send, load, onStatus, status: () => onStatus.mock.lastCall?.[0] };
}

describe("createMemoSaver", () => {
  beforeEach(() => vi.useFakeTimers());
  afterEach(() => vi.useRealTimers());

  it("saves once after a pause in typing", async () => {
    const { saver, send, status } = setup();
    saver.update(content("ab"));
    await vi.advanceTimersByTimeAsync(SAVE_DELAY - 1);
    saver.update(content("abc"));
    await vi.advanceTimersByTimeAsync(SAVE_DELAY - 1);
    expect(send).not.toHaveBeenCalled();
    await vi.advanceTimersByTimeAsync(1);
    expect(send).toHaveBeenCalledOnce();
    expect(send.mock.calls[0]?.[0]).toMatchObject({ text: "abc", revision: "1" });
    expect(status()).toBe("saved");
  });

  it("saves what was typed during a save, based on its result", async () => {
    const { saver, send } = setup();
    let answer: (value: { revision: string }) => void = () => {};
    send.mockImplementationOnce(() => new Promise((resolve) => { answer = resolve; }));
    saver.update(content("ab"));
    const done = saver.flush();
    saver.update(content("abc"));
    answer({ revision: "x" });
    expect(await done).toBe(true);
    expect(send.mock.calls.map(([body]) => [body.text, body.revision])).toEqual([["ab", "1"], ["abc", "x"]]);
  });

  it("does not send anything without a change", async () => {
    const { saver, send } = setup();
    expect(await saver.flush()).toBe(true);
    expect(send).not.toHaveBeenCalled();
  });

  it("sends an image once, and only while the text uses it", async () => {
    const { saver, send } = setup();
    saver.addImage(IMAGE, new Blob(["x"]));
    saver.update(content("without"));
    await saver.flush();
    expect(send.mock.calls[0]?.[1].size).toBe(0);
    saver.update(content(`![](assets/${IMAGE})`));
    await saver.flush();
    expect([...(send.mock.calls[1]?.[1].keys() ?? [])]).toEqual([IMAGE]);
    saver.update(content(`![](assets/${IMAGE}) more`));
    await saver.flush();
    expect(send.mock.calls[2]?.[1].size).toBe(0);
  });

  it("removes images that were unused when the memo was opened, with the first save", async () => {
    const { saver, send } = setup({ ...base, assets: [{ name: IMAGE, size: 1 }, { name: "theirs.png", size: 1 }] });
    saver.update(content("b"));
    await saver.flush();
    saver.update(content("c"));
    await saver.flush();
    expect(send.mock.calls.map(([body]) => body.remove)).toEqual([[IMAGE], []]);
  });

  it("tries again when the server cannot be reached, but not when it refuses", async () => {
    const { saver, send, status } = setup();
    send.mockRejectedValueOnce(new TypeError("network"));
    saver.update(content("b"));
    expect(await saver.flush()).toBe(false);
    expect(status()).toBe("error");
    await vi.advanceTimersByTimeAsync(RETRY_DELAY);
    expect(status()).toBe("saved");

    send.mockRejectedValueOnce(failure(403));
    saver.update(content("c"));
    await saver.flush();
    await vi.advanceTimersByTimeAsync(RETRY_DELAY * 2);
    expect(send).toHaveBeenCalledTimes(3);
    expect(saver.isSaved()).toBe(false);
  });

  it("recognizes its own save whose answer got lost", async () => {
    const { saver, send, load, status } = setup();
    send.mockRejectedValueOnce(failure(409));
    load.mockResolvedValueOnce({ ...base, text: "b", revision: "9" });
    saver.update(content("b"));
    expect(await saver.flush()).toBe(true);
    expect(status()).toBe("saved");
  });

  it("keeps still when the memo was changed elsewhere, until the user chooses", async () => {
    const { saver, send, load, status } = setup();
    const theirs = { ...base, text: "theirs", revision: "9" };
    send.mockRejectedValueOnce(failure(409));
    load.mockResolvedValue(theirs);
    saver.update(content("mine"));
    expect(await saver.flush()).toBe(false);
    expect(status()).toBe("conflict");
    saver.update(content("mine 2"));
    await vi.advanceTimersByTimeAsync(SAVE_DELAY * 2);
    expect(send).toHaveBeenCalledOnce();
    expect(await saver.keepMine()).toBe(true);
    expect(send.mock.lastCall?.[0]).toMatchObject({ text: "mine 2", revision: "9" });

    send.mockRejectedValueOnce(failure(409));
    saver.update(content("mine 3"));
    await saver.flush();
    expect(saver.takeTheirs()).toEqual(theirs);
    expect(saver.isSaved()).toBe(true);
  });

  it("does not loop when the revision never fits", async () => {
    const { saver, send } = setup();
    send.mockRejectedValue(failure(409));
    saver.update(content("b"));
    expect(await saver.flush()).toBe(false);
    expect(send).toHaveBeenCalledOnce();
  });
});
