import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { createApp, nextTick, type App } from "vue";

const { search } = vi.hoisted(() => ({ search: vi.fn() }));
vi.mock("@/store/index.ts", async () => {
  const { reactive } = await import("vue");
  return {
    state: reactive({
      isSearchActive: true,
      searchResults: null,
      user: {},
      sources: { current: "files", info: { files: {} } },
      route: { fullPath: "/" },
      req: { path: "/", source: "files" },
      selected: [],
      prompts: [],
    }),
    getters: new Proxy({}, { get: () => () => undefined }),
    mutations: new Proxy({}, { get: () => () => undefined }),
  };
});
vi.mock("@/i18n/index.ts", () => ({
  default: { global: { t: (key: string) => key } },
  useI18n: () => ({ t: (key: string) => key }),
  toStandardLocale: (locale: string) => locale,
}));
vi.mock("@/api/index.js", () => ({ toolsApi: { search }, resourcesApi: {} }));
const { push } = vi.hoisted(() => ({ push: vi.fn(() => Promise.resolve()) }));
vi.mock("@/router/index.ts", () => ({ router: { push } }));
vi.mock("@/utils/constants.ts", async (original) => ({
  ...(await original<typeof import("@/utils/constants.ts")>()),
  globalVars: { minSearchLength: 1, baseURL: "/" },
}));
vi.mock("@/components/files/Icon.vue", () => ({ default: { render: () => null } }));
vi.mock("@/components/tools/SearchFilters.vue", () => ({ default: { render: () => null } }));
vi.mock("@/components/HelpTooltipIcon.vue", () => ({ default: { render: () => null } }));
import Search from "./Search.vue";

let app: App;
let host: HTMLElement;
const input = () => host.querySelector<HTMLInputElement>("#search-input") as HTMLInputElement;
const names = () => [...host.querySelectorAll(".search-entry")].map((li) => li.getAttribute("aria-label"));
const file = (name: string) => ({ path: `/${name}`, type: "text/plain", size: 1, source: "files" });

async function type(text: string, wait = 100) {
  input().value = text;
  input().dispatchEvent(new Event("input", { bubbles: true }));
  await vi.advanceTimersByTimeAsync(wait);
  await nextTick();
}

beforeEach(async () => {
  vi.useFakeTimers();
  search.mockReset();
  host = document.body.appendChild(document.createElement("div"));
  app = createApp(Search);
  app.mount(host);
  await nextTick();
});
afterEach(() => {
  app.unmount();
  host.remove();
  vi.useRealTimers();
});

describe("typing in the search field", () => {
  it("searches for a single character", async () => {
    search.mockResolvedValue([file("書類.txt")]);
    await type("書");
    expect(search.mock.calls.map((call) => call[2])).toEqual(["書"]);
    expect(names()).toEqual(["書類.txt"]);
  });

  it("searches while an input method is still composing the text", async () => {
    search.mockResolvedValue([file("請求書.pdf")]);
    input().dispatchEvent(new Event("compositionstart"));
    await type("請求");
    expect(names()).toEqual(["請求書.pdf"]);
  });

  it("shows what is found so far", async () => {
    let report: (found: unknown[]) => void = () => {};
    let respond: (found: unknown[]) => void = () => {};
    search.mockImplementationOnce((_scope, _sources, _query, _largest, { onProgress }) => {
      report = onProgress;
      return new Promise((resolve) => { respond = resolve; });
    });
    await type("a");
    report([]);
    await nextTick();
    expect(host.querySelector(".searchPrompt")?.textContent).not.toContain("search.noResults");
    report([file("ba.txt")]);
    await nextTick();
    expect(names()).toEqual(["ba.txt"]);
    respond([file("a.txt"), file("ba.txt")]);
    await vi.advanceTimersByTimeAsync(0);
    expect(names()).toEqual(["a.txt", "ba.txt"]);
  });

  it("ignores what a superseded search still finds", async () => {
    let report: (found: unknown[]) => void = () => {};
    search.mockImplementationOnce((_scope, _sources, _query, _largest, { onProgress }) => {
      report = onProgress;
      return new Promise(() => {});
    });
    await type("a");
    search.mockResolvedValueOnce([file("ab.txt")]);
    await type("ab");
    report([file("a.txt")]);
    await nextTick();
    expect(names()).toEqual(["ab.txt"]);
  });

  it("keeps the results until the next ones arrive", async () => {
    search.mockResolvedValueOnce([file("ab.txt")]);
    await type("a");
    let respond: (found: unknown[]) => void = () => {};
    search.mockReturnValueOnce(new Promise((resolve) => { respond = resolve; }));
    await type("ab");
    expect(names()).toEqual(["ab.txt"]);
    respond([]);
    await vi.advanceTimersByTimeAsync(0);
    expect(names()).toEqual([]);
    expect(host.querySelector(".searchPrompt")?.textContent).toContain("search.noResults");
  });

  it("clears the results with the text, and keeps a trailing space while typing", async () => {
    search.mockResolvedValue([file("a b.txt")]);
    await type("a ");
    expect(input().value).toBe("a ");
    expect(search.mock.calls.map((call) => call[2])).toEqual(["a"]);
    await type("");
    expect(names()).toEqual([]);
    expect(search).toHaveBeenCalledTimes(1);
  });

  it("opens all results on Enter, but not on the one that confirms the text of an input method", async () => {
    search.mockResolvedValue([]);
    await type("書類");
    const enter = (init: KeyboardEventInit = {}) =>
      input().dispatchEvent(new KeyboardEvent("keydown", { key: "Enter", bubbles: true, ...init }));
    enter({ isComposing: true });
    enter({ keyCode: 229 });
    expect(push).not.toHaveBeenCalled();
    enter();
    expect(push).toHaveBeenCalledWith({ path: "/tools/advancedSearch", query: { term: "書類", scope: "files:/" } });
  });
});
