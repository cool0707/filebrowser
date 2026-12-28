import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

const { store, mutations } = vi.hoisted(() => ({
  store: { tool: null, share: false, user: {}, view: "", canCreate: true },
  mutations: { resetSelected: vi.fn(), showPrompt: vi.fn() },
}));
vi.mock("@/i18n/index.ts", () => ({ default: { global: { t: (key) => key } }, useI18n: () => ({ t: (key) => key }) }));
vi.mock("vue-router", () => ({ useRoute: () => ({}), useRouter: () => ({}) }));
vi.mock("@/utils/auth", () => ({ logout: vi.fn() }));
vi.mock("@/utils/constants", () => ({ globalVars: {} }));
vi.mock("@/store", () => ({
  state: {
    get user() {
      return store.user;
    },
  },
  getters: {
    currentTool: () => store.tool,
    isShare: () => store.share,
    isInvalidShare: () => false,
    currentView: () => store.view,
    sourcePermissions: () => ({ create: store.canCreate }),
    globalPermissions: () => ({}),
  },
  mutations,
}));
vi.mock("@/utils/tooltipHelp.js", () => ({ hideInteractiveTooltip: vi.fn(), showHoverTooltip: vi.fn() }));
vi.mock("./Links.vue", () => ({ default: { render: () => null } }));
vi.mock("@/utils", () => ({ url: {} }));
import { mountSetup } from "../../../tests/mocks/setupState.ts";
import General from "./General.vue";

let app;
function general() {
  const mounted = mountSetup(General, {}, { render: false });
  app = mounted.app;
  return mounted.state;
}

describe("sidebar File actions in advanced search", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    store.tool = null;
    store.share = false;
    store.user = {};
    store.view = "";
    store.canCreate = true;
  });

  afterEach(() => app?.unmount());

  it("detects the advanced search tool", () => {
    expect(general().isAdvancedSearch).toBe(false);
    app.unmount();
    store.tool = { component: "AdvancedSearch" };
    expect(general().isAdvancedSearch).toBe(true);
  });

  it("is shown in advanced search even without create permissions", () => {
    store.tool = { component: "AdvancedSearch" };
    store.canCreate = false;
    expect(general().showFileActions).toBe(true);
  });

  it("respects the user's choice to hide the sidebar file actions", () => {
    store.user = { hideSidebarFileActions: true };
    store.tool = { component: "AdvancedSearch" };
    expect(general().showFileActions).toBe(false);
  });

  it("is not shown in a share's advanced search", () => {
    store.share = true;
    store.tool = { component: "AdvancedSearch" };
    expect(general().showFileActions).toBe(false);
  });

  it("keeps the old rule in the listing", () => {
    store.view = "listingView";
    expect(general().showFileActions).toBe(true);
    app.unmount();
    store.user = { hideSidebarFileActions: true };
    expect(general().showFileActions).toBe(false);
    app.unmount();
    store.user = {};
    store.view = "preview";
    expect(general().showFileActions).toBe(false);
  });

  it("opens the menu on the current selection in advanced search, without the create-only mode", () => {
    store.tool = { component: "AdvancedSearch" };
    general().openContextMenu();
    expect(mutations.resetSelected).not.toHaveBeenCalled();
    expect(mutations.showPrompt).toHaveBeenCalledWith({ name: "ContextMenu", props: { showCentered: true } });
  });

  it("opens the create-only menu in the listing, without wiping the selection", () => {
    general().openContextMenu();
    // Kurami32: resetSelected() here lost the caller's selection on mobile when
    // using the File actions menu; `createOnly` already restricts the menu.
    expect(mutations.resetSelected).not.toHaveBeenCalled();
    expect(mutations.showPrompt).toHaveBeenCalledWith({
      name: "ContextMenu",
      props: { showCentered: true, createOnly: true },
    });
  });
});
