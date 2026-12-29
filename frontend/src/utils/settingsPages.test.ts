import { describe, expect, it, vi } from "vitest";

vi.mock("@/i18n/index.ts", () => ({ default: { global: { t: (key: string) => key } } }));

import { settingsGroups } from "./settingsPages.ts";

const ids = (permissions: Record<string, boolean>, scope: string) =>
  settingsGroups({ permissions })
    .find((group) => group.scope === scope)
    ?.pages.map((page) => page.id);

describe("settingsGroups", () => {
  it("shows only personal pages to regular users", () => {
    const groups = settingsGroups({ permissions: { share: true, api: true } });
    expect(groups.map((group) => group.scope)).toEqual(["user"]);
    expect(ids({ share: true, api: true }, "user")).toContain("shares-main");
  });

  it("hides pages without the permission", () => {
    expect(ids({}, "user")).not.toContain("shares-main");
    expect(ids({}, "user")).not.toContain("api-main");
  });

  it("puts the shares of all users under the server for admins", () => {
    const permissions = { admin: true, share: true, api: true };
    expect(ids(permissions, "user")).not.toContain("shares-main");
    expect(ids(permissions, "server")).toContain("shares-main");
    expect(ids(permissions, "server")).toContain("defaults-main");
    expect(ids(permissions, "server")).toContain("logs-main");
  });

  it("survives a user that is not loaded yet", () => {
    expect(settingsGroups(null).map((group) => group.scope)).toEqual(["user"]);
  });

  it("hides the account from guests", () => {
    const pages = settingsGroups({ permissions: {}, loginMethod: "guest" }).flatMap((group) => group.pages.map((page) => page.id));
    expect(pages).not.toContain("account-main");
    expect(pages).toContain("profile-themeLanguage");
  });
});
