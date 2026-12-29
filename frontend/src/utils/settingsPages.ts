import i18n from "@/i18n/index.ts";
import { isGuestUser } from "@/utils/guestSettings.ts";
import { getObjectProperty } from "@/utils/object.js";

/** Who a settings page affects: only the current user, or everyone on the server. */
export type SettingsScope = "user" | "server";

export interface SettingsPage {
  /** Also the URL hash */
  id: string;
  /** Translated on every call, so the label follows the current locale */
  label: () => string;
  icon: string;
  component: string;
  scope: SettingsScope;
  permissions?: Record<string, boolean>;
}

export interface SettingsGroup {
  scope: SettingsScope;
  label: string;
  hint: string;
  pages: SettingsPage[];
}

interface SettingsUser {
  loginMethod?: string | undefined;
  permissions?: object;
}

const t = i18n.global.t;
const admin = { admin: true };

const pages: SettingsPage[] = [
  { id: "profile-themeLanguage", label: () => t("profileSettings.themeAndLanguage"), icon: "palette", component: "ProfileSettings", scope: "user" },
  { id: "profile-listingOptions", label: () => t("settings.listingOptions"), icon: "view_list", component: "ProfileSettings", scope: "user" },
  { id: "profile-thumbnailOptions", label: () => t("profileSettings.thumbnailOptions"), icon: "image", component: "ProfileSettings", scope: "user" },
  { id: "profile-fileViewerOptions", label: () => t("profileSettings.fileViewerOptions"), icon: "play_circle", component: "ProfileSettings", scope: "user" },
  { id: "profile-sidebarOptions", label: () => t("profileSettings.sidebarOptions"), icon: "dock_to_right", component: "ProfileSettings", scope: "user" },
  { id: "fileLoading-main", label: () => t("fileLoading.title"), icon: "cloud_download", component: "FileLoading", scope: "user" },
  { id: "notifications-main", label: () => t("notifications.title"), icon: "notifications", component: "NotificationsSettings", scope: "user" },
  { id: "account-main", label: () => t("profileSettings.accountOptions"), icon: "person", component: "AccountSettings", scope: "user" },
  { id: "api-main", label: () => t("api.title"), icon: "key", component: "ApiKeys", scope: "user", permissions: { api: true } },
  { id: "users-main", label: () => t("general.users", { suffix: "" }), icon: "group", component: "UserManagement", scope: "server", permissions: admin },
  { id: "users-groups", label: () => t("general.groups"), icon: "groups", component: "GroupsSettings", scope: "server", permissions: admin },
  { id: "users-access", label: () => t("general.access"), icon: "lock", component: "AccessSettings", scope: "server", permissions: admin },
  { id: "shares-main", label: () => t("general.shareManagement"), icon: "share", component: "SharesSettings", scope: "user", permissions: { share: true } },
  { id: "defaults-main", label: () => t("settings.defaults"), icon: "tune", component: "DefaultsSettings", scope: "server", permissions: admin },
  { id: "media-main", label: () => t("general.media"), icon: "movie", component: "MediaSettings", scope: "server", permissions: admin },
  { id: "systemAdmin-main", label: () => t("settings.systemAdmin"), icon: "admin_panel_settings", component: "SystemAdmin", scope: "server", permissions: admin },
  { id: "logs-main", label: () => t("settings.logs"), icon: "terminal", component: "LogsSettings", scope: "server", permissions: admin },
];

function can(user: SettingsUser | null | undefined, permissions: Record<string, boolean> = {}): boolean {
  return Object.keys(permissions).every((key) => !!getObjectProperty(user?.permissions || {}, key));
}

/** The pages this user may open, split by who they affect. */
export function settingsGroups(user: SettingsUser | null | undefined): SettingsGroup[] {
  // Admins see the shares of every user, so for them the page belongs to the server
  const allowed = pages
    .filter((page) => can(user, page.permissions))
    // The account of a guest is shared by all visitors
    .filter((page) => page.id !== "account-main" || !isGuestUser(user))
    .map((page): SettingsPage => (page.id === "shares-main" && can(user, admin) ? { ...page, scope: "server" } : page));
  const groups: SettingsGroup[] = [
    { scope: "user", label: t("settings.scopeUser"), hint: t("settings.scopeUserHint"), pages: [] },
    { scope: "server", label: t("settings.scopeServer"), hint: t("settings.scopeServerHint"), pages: [] },
  ];
  for (const group of groups) {
    group.pages = allowed.filter((page) => page.scope === group.scope);
  }
  return groups.filter((group) => group.pages.length > 0);
}
