import { afterEach, describe, expect, it, vi } from "vitest";
import { createUserEditSession, destroyUserEditSession } from "@/utils/userEditSession.js";
import { applySectionsToFlatUser, sectionsFromFlatUser } from "@/utils/userProfileSections.js";

const { fetchURL, fetchJSON, state, mutations, notify, settingsApi, accessApi } = vi.hoisted(() => ({
  fetchURL: vi.fn(),
  fetchJSON: vi.fn(),
  state: { user: { username: "admin", permissions: { admin: true } }, enforcedUserDefaults: {} },
  mutations: {
    closeTopPrompt: vi.fn(),
    setLoading: vi.fn(),
    syncEnforcedUserDefaults: vi.fn(),
    updatePromptTitle: vi.fn(),
  },
  settingsApi: { getUserDefaults: vi.fn(), getSourceSettings: vi.fn(async () => ({})), get: vi.fn(async () => []) },
  accessApi: { getUserGroups: vi.fn(async () => ({ groups: [] })), saveUserGroups: vi.fn() },
  notify: { showSuccessToast: vi.fn(), showError: vi.fn() },
}));
vi.mock("@/api", async () => ({
  usersApi: await vi.importActual("@/api/users.js"),
  settingsApi,
  authApi: {},
  accessApi,
}));
vi.mock("@/api/utils.ts", () => ({ fetchURL, fetchJSON }));
vi.mock("@/router/index.ts", () => ({ router: {} }));
vi.mock("@/store", () => ({ state, mutations }));
vi.mock("@/store/state.ts", () => ({ state }));
vi.mock("@/store/mutations.ts", () => ({ mutations }));
vi.mock("@/store/eventBus", () => ({ eventBus: { emit: vi.fn(), on: vi.fn(), off: vi.fn() } }));
vi.mock("@/notify", () => ({ notify }));
vi.mock("@/i18n/index.ts", () => ({ default: { global: { t: (key) => key } }, useI18n: () => ({ t: (key) => key }) }));
vi.mock("@/utils/constants.ts", () => ({ globalVars: { baseURL: "/", passwordAvailable: true, oidcAvailable: true, minPasswordLength: 8 } }));
vi.mock("@/utils/auth", () => ({ validateLogin: vi.fn() }));

import { mountSetup } from "../../../tests/mocks/setupState.ts";
import UserEdit from "./UserEdit.vue";

let app;
async function openEditor(user, { isNew = false } = {}) {
  applySectionsToFlatUser(user, sectionsFromFlatUser(user));
  fetchJSON.mockResolvedValue({ ...user });
  settingsApi.getUserDefaults.mockResolvedValue({ values: { ...user } });
  const mounted = mountSetup(UserEdit, isNew ? {} : { targetUsername: user.username }, { render: false });
  app = mounted.app;
  const editor = mounted.state;
  await vi.waitFor(() => expect(editor.loaded && editor.groupsReady).toBe(true));
  expect(editor.error).toBeNull();
  if (isNew) editor.user.username = user.username;
  fetchURL.mockClear();
  return editor;
}

afterEach(() => {
  app?.unmount();
  app = undefined;
  destroyUserEditSession();
  fetchURL.mockReset();
  fetchJSON.mockReset();
  notify.showError.mockReset();
});

describe("login method changes in the user editor", () => {
  it.each([false, true])("sends the new login method on save (session holds a profile copy: %s)", async (sessionCopy) => {
    const editor = await openEditor({ username: "user", loginMethod: "password" });
    destroyUserEditSession();
    if (sessionCopy) {
      createUserEditSession({ user: editor.user, profileUser: { ...editor.profileUser } });
    }
    editor.onLoginMethodChange("oidc");
    await editor.save({ preventDefault: vi.fn() });

    expect(fetchURL).toHaveBeenCalledTimes(1);
    const [url, request] = fetchURL.mock.calls[0];
    expect(url).toMatch(/\/api\/users\?username=user$/);
    expect(request.method).toBe("PATCH");
    expect(JSON.parse(request.body)).toEqual({
      which: ["loginMethod"],
      data: { loginMethod: "oidc" },
    });
  });

  it("creates a new user with the chosen login method and no password", async () => {
    const editor = await openEditor({ username: "user", loginMethod: "password" }, { isNew: true });
    expect(editor.canUpdatePassword).toBe(false);
    fetchURL.mockResolvedValue({ status: 201, headers: new Headers({ Location: "/api/users?username=user" }) });
    editor.onLoginMethodChange("oidc");
    await editor.save({ preventDefault: vi.fn() });

    expect(notify.showError).not.toHaveBeenCalled();
    expect(fetchURL).toHaveBeenCalledTimes(1);
    const [url, request] = fetchURL.mock.calls[0];
    expect(url).toMatch(/\/api\/users$/);
    expect(request.method).toBe("POST");
    expect(JSON.parse(request.body).data.loginMethod).toBe("oidc");
  });

  it("sends nothing after switching away and back", async () => {
    const editor = await openEditor({ username: "user", loginMethod: "password" });
    editor.onLoginMethodChange("oidc");
    editor.onLoginMethodChange("password");
    await editor.save({ preventDefault: vi.fn() });
    expect(fetchURL).not.toHaveBeenCalled();
  });
});
