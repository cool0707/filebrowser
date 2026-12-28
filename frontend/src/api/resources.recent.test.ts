import { expect, it, vi } from "vitest";

const fetchURL = vi.hoisted(() => vi.fn());
vi.mock("./utils.ts", () => ({ fetchURL, adjustedData: vi.fn() }));
vi.mock("@/notify/index.ts", () => ({ notify: {} }));
vi.mock("@/store/index.ts", () => ({ state: {}, getters: {}, mutations: {} }));

import { fetchRecent } from "./resources.js";

it("shows when a recent file came to its place", async () => {
  const file = { type: "image/png", source: "a", modified: "2001-01-01T00:00:00Z", changed: "2026-01-01T00:00:00Z" };
  fetchURL.mockResolvedValue({ json: async () => [{ ...file, path: "/x/a b.png" }, { ...file, path: "c.png" }] });
  expect(await fetchRecent("a", undefined)).toEqual([
    { type: "image/png", source: "a", name: "a b.png", path: "/x/a b.png", modified: file.changed },
    { type: "image/png", source: "a", name: "c.png", path: "/c.png", modified: file.changed },
  ]);
  expect(fetchURL.mock.calls[0]?.[0]).toContain("resources/recent?source=a");
});
