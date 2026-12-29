import { beforeEach, describe, expect, it } from "vitest";
import { enforcedGuestSettings, isGuestUser, saveGuestSettings, withGuestSettings } from "./guestSettings.ts";

const server = () => ({
  username: "guest",
  loginMethod: "guest",
  locale: "en",
  singleClick: false,
  showHidden: false,
  preview: { image: true, video: true, autoplayMedia: true },
}) as never;

describe("guest settings", () => {
  beforeEach(() => localStorage.clear());

  it("knows the guest by the login method, not by the name", () => {
    expect(isGuestUser({ loginMethod: "guest" })).toBe(true);
    expect(isGuestUser({ loginMethod: "password" })).toBe(false);
    expect(isGuestUser(null)).toBe(false);
  });

  it("keeps only the changed settings", () => {
    saveGuestSettings({ locale: "ja", singleClick: true }, ["locale"]);
    expect(withGuestSettings(server())).toMatchObject({ locale: "ja", singleClick: false });
  });

  it("leaves fields of a group that are not stored as the server sent them", () => {
    saveGuestSettings({ preview: { image: false } }, ["preview"]);
    expect(withGuestSettings(server())).toMatchObject({ preview: { image: false, video: true } });
  });

  it("does not store what only the server can apply", () => {
    saveGuestSettings({ showHidden: true }, ["showHidden"]);
    expect(withGuestSettings(server())).toMatchObject({ showHidden: false });
  });

  it("goes back to the server value for enforced settings", () => {
    saveGuestSettings({ singleClick: true, locale: "ja", preview: { image: false, autoplayMedia: false } }, ["singleClick", "locale", "preview"]);
    const user = withGuestSettings(server());
    expect(enforcedGuestSettings(user, { listing: { singleClick: true }, fileViewer: { autoplayMedia: true } })).toEqual({
      singleClick: false,
      preview: { image: false, video: true, autoplayMedia: true },
    });
  });

  it("survives broken storage", () => {
    localStorage.setItem("guestSettings", "{");
    expect(withGuestSettings(server())).toEqual(server());
  });
});
