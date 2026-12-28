import { beforeEach, describe, expect, it, vi } from "vitest";

const { stateMock } = vi.hoisted(() => ({
  // biome-ignore lint/suspicious/noExplicitAny: only the parts the getters read
  stateMock: {} as any,
}));

vi.mock("./state", () => ({ state: stateMock }));
vi.mock("./mutations", () => ({ mutations: {} }));
vi.mock("@/i18n", () => ({ default: { global: { t: (key: string) => key } }, detectLocale: () => "en" }));

import { homeListing, isHomeListing } from "@/utils/homeListing.ts";
import { getters } from "./getters.ts";

const folders = new Map([["b", { size: 5, modified: "2026-01-02T00:00:00Z" }]]);

describe("home", () => {
  beforeEach(() => {
    Object.assign(stateMock, {
      user: { username: "alice", locale: "en", scopes: [], permissions: {} },
      route: { path: "/files/" },
      navigation: { isTransitioning: false },
      sources: { count: 2, current: "a", info: { a: {}, b: {} } },
      req: homeListing("Home", ["a", "b"], folders),
      displayPreferences: {},
    });
  });

  it("lists every source as a folder", () => {
    expect(isHomeListing(stateMock.req)).toBe(true);
    expect(isHomeListing({ type: "directory", source: "a" })).toBe(false);
    expect(isHomeListing({})).toBe(false);
    expect(stateMock.req.items).toMatchObject([
      { name: "a", type: "directory", source: "a", size: 0, modified: "" },
      { name: "b", type: "directory", source: "b", size: 5, modified: "2026-01-02T00:00:00Z" },
    ]);
  });

  it.each(["/files", "/files/"])("is what %s shows with several sources", (path) => {
    stateMock.route.path = path;
    expect(getters.currentView()).toBe("homeView");
    expect(getters.isFolderView()).toBe(true);
  });

  it("is not shown inside a source, even one called files", () => {
    for (const path of ["/files/a/", "/files/files/"]) {
      stateMock.route.path = path;
      expect(getters.currentView()).toBe("listingView");
    }
  });

  it("is not shown with a single source or in a share", () => {
    stateMock.sources.count = 1;
    expect(getters.currentView()).toBe("listingView");
    stateMock.sources.count = 2;
    stateMock.route.path = "/public/share/abc/";
    expect(getters.hasHome()).toBe(false);
  });

  it("allows no changes", () => {
    expect(Object.values(getters.sourcePermissions()).some(Boolean)).toBe(false);
  });

  it("keeps its display preferences apart from the current source", () => {
    const key = getters.displayPreferenceKey();
    stateMock.sources.current = "b";
    stateMock.route.path = "/files";
    expect(getters.displayPreferenceKey()).toEqual(key);
    stateMock.route.path = "/files/b/";
    expect(getters.displayPreferenceKey()).toEqual({ source: "b", path: "/files/b/" });
  });
});
