import { h, nextTick } from "vue";
import { afterEach, describe, expect, it, vi } from "vitest";
import { createUserEditSession, destroyUserEditSession, getUserEditSession } from "@/utils/userEditSession.js";
import { applySectionsToFlatUser, sectionsFromFlatUser } from "@/utils/userProfileSections.js";

const { fetchURL, fetchJSON, state, mutations, accessApi } = vi.hoisted(() => ({
  fetchURL: vi.fn(),
  fetchJSON: vi.fn(),
  state: { user: { username: "admin", permissions: { admin: true } }, enforcedUserDefaults: {} },
  mutations: {
    closeTopPrompt: vi.fn(),
    setLoading: vi.fn(),
    syncEnforcedUserDefaults: vi.fn(),
    updatePromptTitle: vi.fn(),
  },
  accessApi: { getUserGroups: vi.fn(async () => ({ groups: [] })), saveUserGroups: vi.fn() },
}));
vi.mock("@/api", async () => ({
  usersApi: await vi.importActual("@/api/users.js"),
  settingsApi: { getSourceSettings: vi.fn(async () => ({})), get: vi.fn(async () => []) },
  authApi: {},
  accessApi,
}));
vi.mock("@/api/utils.ts", () => ({ fetchURL, fetchJSON }));
vi.mock("@/router/index.ts", () => ({ router: {} }));
vi.mock("@/store", () => ({ state, mutations }));
vi.mock("@/store/state.ts", () => ({ state }));
vi.mock("@/store/mutations.ts", () => ({ mutations }));
vi.mock("@/store/eventBus", () => ({ eventBus: { emit: vi.fn(), on: vi.fn(), off: vi.fn() } }));
vi.mock("@/notify", () => ({ notify: { showSuccessToast: vi.fn(), showError: vi.fn() } }));
vi.mock("@/i18n/index.ts", () => ({ default: { global: { t: (key) => key } }, useI18n: () => ({ t: (key) => key }) }));
vi.mock("@/utils/auth", () => ({ validateLogin: vi.fn() }));
vi.mock("@/components/settings/UserProfilePreferences.vue", () => ({
  default: {
    props: ["modelValue"],
    emits: ["update:modelValue"],
    render() {
      const { modelValue } = this;
      const locales = { eu: "Euskara", es: "Español", en: "English" };
      return h("select", {
        "aria-label": "test-locale",
        value: modelValue.ui.locale,
        onChange: (event) => this.$emit("update:modelValue", {
          ...modelValue, ui: { ...modelValue.ui, locale: event.target.value },
        }),
      }, Object.entries(locales).map(([value, label]) => h("option", { value }, label)));
    },
  },
}));

import { get } from "@/api/users.js";
import { mountSetup } from "../../../tests/mocks/setupState.ts";
import UserEdit from "./UserEdit.vue";
import UserEditPreferences from "./UserEditPreferences.vue";

let app, root, preferences;
function openPreferences(user) {
  createUserEditSession({ user, profileUser: { ...user } });
  root = document.createElement("div");
  document.body.append(root);
  const mounted = mountSetup(UserEditPreferences, {}, { root });
  app = mounted.app;
  preferences = mounted.state;
}

function passwordChangeToggle() {
  return root.querySelector('input[aria-label="settings.requirePasswordChange"]');
}

afterEach(() => {
  app?.unmount();
  app = undefined;
  root?.remove();
  destroyUserEditSession();
  state.enforcedUserDefaults = {};
  fetchURL.mockReset();
  fetchJSON.mockReset();
});

describe("locale changes in user edit preferences", () => {
  it("refreshes the selected language after each draft update", async () => {
    openPreferences({ username: "user", loginMethod: "password", locale: "eu" });
    await nextTick();
    const select = root.querySelector('[aria-label="test-locale"]');
    expect(select.value).toBe("eu");

    for (const locale of ["es", "en", "eu"]) {
      select.value = locale;
      select.dispatchEvent(new Event("change", { bubbles: true }));
      await nextTick();
      expect(getUserEditSession().profileUser.locale).toBe(locale);
      expect(preferences.profileSections.ui.locale).toBe(locale);
      expect(select.value).toBe(locale);
    }
  });
});

describe("password changes in user edit preferences", () => {
  it.each([false, true])("passes the changed requirement to the parent save (initially %s)", async (initial) => {
    const user = { username: "user", loginMethod: "password", requirePasswordChange: initial };
    applySectionsToFlatUser(user, sectionsFromFlatUser(user));
    fetchJSON.mockResolvedValue({ ...user });
    const { app: editorApp, state: editor } = mountSetup(UserEdit, { targetUsername: "user" }, { render: false });
    await vi.waitFor(() => expect(editor.loaded && editor.groupsReady).toBe(true));
    expect(editor.error).toBeNull();
    fetchURL.mockClear();

    openPreferences(user);
    await nextTick();
    const toggle = passwordChangeToggle();
    expect(toggle?.checked).toBe(initial);
    toggle.click();
    await nextTick();
    expect(getUserEditSession().user.requirePasswordChange).toBe(!initial);
    expect(getUserEditSession().profileUser.requirePasswordChange).toBe(!initial);

    await editor.save({ preventDefault: vi.fn() });
    expect(fetchURL).toHaveBeenCalledTimes(1);
    const [url, request] = fetchURL.mock.calls[0];
    expect(url).toMatch(/\/api\/users\?username=user$/);
    expect(request.method).toBe("PATCH");
    const body = JSON.parse(request.body);
    expect(body).toEqual({
      which: ["requirePasswordChange"],
      data: { requirePasswordChange: !initial },
    });

    editorApp.unmount();
    app.unmount();
    root.remove();
    fetchJSON.mockResolvedValue({ ...user, ...body.data });
    openPreferences(await get(user.username));
    await nextTick();
    expect(passwordChangeToggle()?.checked).toBe(!initial);
  });

  it("hides the toggle for externally authenticated users", async () => {
    openPreferences({ username: "user", loginMethod: "oidc" });
    await nextTick();
    expect(passwordChangeToggle()).toBeNull();
  });

  it("disables an enforced requirement", async () => {
    state.enforcedUserDefaults = { account: { requirePasswordChange: true } };
    openPreferences({ username: "user", loginMethod: "password", requirePasswordChange: true });
    await nextTick();
    expect(passwordChangeToggle()?.disabled).toBe(true);
  });
});
