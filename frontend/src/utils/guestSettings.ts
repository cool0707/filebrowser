import type { UserObject } from "@/store/types.ts";
import { getNestedProperty, getObjectProperty, setObjectProperty } from "@/utils/object.js";
import { isFlatProfileFieldEnforced } from "@/utils/userProfileSections.js";

/**
 * All guests share one user on the server, which they cannot change. What a guest sets is
 * kept in the browser and laid over the user the server sends.
 */
const STORAGE_KEY = "guestSettings";

type Settings = Record<string, unknown>;

/** Settings the server applies to its answers. In the browser alone they would do nothing. */
const SERVER_SIDE_SETTINGS = ["showHidden", "hideFileExt", "customTheme"];

/** The setting groups with their own fields, and where the defaults keep a field of them */
const GROUPS: Record<string, (field: string) => [string, string]> = {
  preview: (field) => {
    if (field === "autoplayMedia") return ["fileViewer", field];
    if (field === "disableHideSidebar") return ["sidebar", "disableHideOnPreview"];
    return ["preview", field];
  },
  fileLoading: (field) => ["fileLoading", field],
};

/** What the server sent for the guest, to return to when an admin enforces a value */
let serverUser: Settings = {};

function isSettings(value: unknown): value is Settings {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function read(): Settings {
  try {
    const stored: unknown = JSON.parse(localStorage.getItem(STORAGE_KEY) ?? "{}");
    return isSettings(stored) ? stored : {};
  } catch {
    return {};
  }
}

function write(settings: Settings): void {
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(settings));
  } catch {
    // Without storage the settings last until the page is closed
  }
}

export function isGuestUser(user: { loginMethod?: string | undefined } | null | undefined): boolean {
  return user?.loginMethod === "guest";
}

/** Keeps the listed settings of the guest in the browser */
export function saveGuestSettings(user: object, fields: string[]): void {
  let settings = read();
  for (const field of fields) {
    if (SERVER_SIDE_SETTINGS.includes(field)) continue;
    const value: unknown = getObjectProperty(user, field);
    if (value !== undefined) settings = setObjectProperty(settings, field, value) as Settings;
  }
  write(settings);
}

/** Adds the settings kept in the browser to the guest from the server */
export function withGuestSettings<T extends Partial<UserObject>>(user: T): T {
  serverUser = { ...user } as Settings;
  const merged: Settings = { ...serverUser };
  for (const [field, value] of Object.entries(read())) {
    if (SERVER_SIDE_SETTINGS.includes(field)) continue;
    const current = merged[field];
    // A group may have got new fields since it was stored
    merged[field] = isSettings(current) && isSettings(value) ? { ...current, ...value } : value;
  }
  return merged as T;
}

/** The values an admin enforces, which win over the ones kept in the browser */
export function enforcedGuestSettings(user: object, enforced: object): Partial<UserObject> {
  const result: Settings = {};
  for (const [field, current] of Object.entries(user)) {
    const server = serverUser[field];
    if (server === undefined) continue;
    if (isFlatProfileFieldEnforced(enforced, field)) {
      result[field] = server;
      continue;
    }
    const pathOf = getObjectProperty(GROUPS, field) as ((name: string) => [string, string]) | undefined;
    if (!pathOf || !isSettings(server) || !isSettings(current)) continue;
    const locked = Object.entries(server).filter(([name]) => !!getNestedProperty(enforced, ...pathOf(name)));
    if (locked.length > 0) result[field] = { ...current, ...Object.fromEntries(locked) };
  }
  return result as Partial<UserObject>;
}
