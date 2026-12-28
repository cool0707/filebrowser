import { describe, expect, it, vi } from "vitest";

vi.mock("@/router/index.ts", () => ({ router: {} }));
vi.mock("@/store/index.ts", () => ({ state: {}, getters: {}, mutations: {} }));
vi.mock("@/notify/index.ts", () => ({ notify: {} }));

import { plainFileName } from "./shareTarget.ts";

describe("plainFileName", () => {
  it.each([
    ["photo 1.jpg", "photo 1.jpg"],
    ["../../etc/passwd", "passwd"],
    ["..\\..\\evil.bat", "evil.bat"],
    ["..", "shared"],
    ["folder/", "shared"],
    ["", "shared"],
  ])("turns %j into %j", (name, expected) => {
    expect(plainFileName(name)).toBe(expected);
  });
});
