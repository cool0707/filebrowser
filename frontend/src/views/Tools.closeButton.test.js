import { beforeEach, describe, expect, it, vi } from "vitest";

const { mutations, router } = vi.hoisted(() => ({
  router: { go: vi.fn(), push: vi.fn(() => Promise.resolve()) },
  mutations: { resetSelected: vi.fn() },
}));
vi.mock("@/i18n/index.ts", () => ({ default: { global: { t: (key) => key } }, useI18n: () => ({ t: (key) => key }) }));
vi.mock("vue-router", () => ({ useRoute: () => ({ params: {} }), useRouter: () => router }));
vi.mock("@/store", () => ({ getters: {}, mutations }));
vi.mock("@/utils/constants", () => ({ tools: [] }));
vi.mock("@/utils/asyncComponent.js", () => ({ createAsyncComponent: () => ({}) }));
vi.mock("@/views/Errors.vue", () => ({ default: { render: () => null } }));
import { mountSetup } from "../../tests/mocks/setupState.ts";
import Tools from "./Tools.vue";

const closeAdvancedSearch = () => mountSetup(Tools, {}, { render: false }).state.closeAdvancedSearch();

describe("Tools advanced search close button", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    window.history.replaceState({}, "");
  });

  it("goes back to the page the search was opened from", () => {
    window.history.replaceState({ back: "/files/data/photos/" }, "");
    closeAdvancedSearch();
    expect(router.go).toHaveBeenCalledWith(-1);
    expect(router.push).not.toHaveBeenCalled();
  });

  it("opens the files when there is no previous page, e.g. the search URL was opened directly", () => {
    closeAdvancedSearch();
    expect(router.go).not.toHaveBeenCalled();
    expect(router.push).toHaveBeenCalledWith({ path: "/files" });
  });

  it("drops the selection so it doesn't leak into the page it returns to", () => {
    closeAdvancedSearch();
    expect(mutations.resetSelected).toHaveBeenCalled();
  });
});
