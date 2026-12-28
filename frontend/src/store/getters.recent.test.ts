import { beforeEach, describe, expect, it, vi } from "vitest";

const { stateMock } = vi.hoisted(() => ({
  // biome-ignore lint/suspicious/noExplicitAny: only the parts the getters read
  stateMock: {} as any,
}));

vi.mock("./state", () => ({ state: stateMock }));
vi.mock("./mutations", () => ({ mutations: {} }));
vi.mock("@/i18n", () => ({ default: { global: { t: (key: string) => key } }, detectLocale: () => "en" }));

import { getters } from "./getters.ts";

describe("recent files", () => {
  beforeEach(() => {
    Object.assign(stateMock, {
      user: { username: "alice", locale: "en", scopes: [], permissions: {}, sorting: { by: "name", asc: true } },
      route: { path: "/recent", query: {} },
      navigation: { isTransitioning: false },
      sources: { count: 2, current: "a", info: { a: {}, b: {} } },
      req: { type: "directory", source: "", path: "/", items: [] },
      displayPreferences: {},
    });
  });

  it("is a page like a folder, but without a place of its own", () => {
    expect(getters.currentView()).toBe("recentView");
    expect(getters.isFolderView()).toBe(true);
    expect(getters.isMixedList()).toBe(true);
    expect(getters.showBreadCrumbs()).toBe(false);
  });

  it("is not a source or folder with that name", () => {
    stateMock.route.path = "/files/recent/";
    expect(getters.isRecent()).toBe(false);
    expect(getters.isMixedList()).toBe(false);
  });

  it("starts with the newest and keeps its own order", () => {
    expect(getters.sorting()).toEqual({ by: "modified", asc: false });
    stateMock.displayPreferences = { "/": { "/recent": { sorting: { by: "size", asc: true } } } };
    expect(getters.sorting()).toEqual({ by: "size", asc: true });
    stateMock.route.path = "/files/a/";
    expect(getters.sorting()).toEqual({ by: "name", asc: true });
  });

  it("reads the source from the address", () => {
    expect(getters.recentSource()).toBe("");
    stateMock.route.query = { source: "b" };
    expect(getters.recentSource()).toBe("b");
    stateMock.route.path = "/files/a/";
    expect(getters.recentSource()).toBe("");
  });
});
