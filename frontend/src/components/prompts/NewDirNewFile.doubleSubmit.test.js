import { createApp, nextTick } from "vue";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

const { post, postPublic, mutations, state } = vi.hoisted(() => ({
  post: vi.fn(),
  postPublic: vi.fn(),
  mutations: { closeTopPrompt: vi.fn(), showPrompt: vi.fn(), setReload: vi.fn() },
  state: {
    req: { path: "/Example", source: "media" },
    shareInfo: null,
    pendingHighlight: null,
  },
}));

vi.mock("@/i18n/index.ts", () => ({ default: { global: { t: (key) => key } }, useI18n: () => ({ t: (key) => key }) }));
vi.mock("@/api/index.js", () => ({ resourcesApi: { post, postPublic } }));
vi.mock("@/store/index.ts", () => ({
  state,
  getters: {
    isFiles: () => true,
    isListing: () => true,
    isShare: () => false,
    currentPromptName: () => "new-dir",
  },
  mutations,
}));
vi.mock("@/utils/index.ts", () => ({
  url: {
    joinPath: (parent, name) => (parent.endsWith("/") ? `${parent}${name}` : `${parent}/${name}`),
  },
}));
vi.mock("@/notify/index.ts", () => ({ notify: { showSuccess: vi.fn(), showError: vi.fn() } }));
vi.mock("@/utils/notificationActions.js", () => ({ goToItemNotificationButton: vi.fn() }));
vi.mock("@/components/LoadingSpinner.vue", () => ({ default: { render: () => null } }));

import NewDir from "./NewDir.vue";
import NewFile from "./NewFile.vue";

const event = { preventDefault() {} };
let app;
let root;

function mount(component, props = {}) {
  root = document.createElement("div");
  document.body.append(root);
  app = createApp(component, props);
  app.config.globalProperties.$t = (key) => key;
  app.directive("focus", {});
  return app.mount(root);
}

describe("NewDir/NewFile double-submit guard (#3602)", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    state.req = { path: "/Example", source: "media" };
    state.pendingHighlight = null;
  });

  afterEach(() => {
    app?.unmount();
    app = undefined;
    root?.remove();
    root = undefined;
  });

  it("NewDir sends only one create request when submit fires twice while creating", async () => {
    let resolvePost;
    post.mockReturnValueOnce(new Promise((resolve) => { resolvePost = resolve; }));
    const vm = mount(NewDir);
    vm.name = "Photos";

    const first = vm.submit(event);
    const second = vm.submit(event);

    expect(post).toHaveBeenCalledTimes(1);
    expect(vm.creating).toBe(true);
    resolvePost({});
    await Promise.all([first, second]);
    expect(post).toHaveBeenCalledTimes(1);
    expect(post.mock.calls[0][1]).toBe("/Example/Photos/");
  });

  it("NewFile sends only one create request when submit fires twice while creating", async () => {
    let resolvePost;
    post.mockReturnValueOnce(new Promise((resolve) => { resolvePost = resolve; }));
    const vm = mount(NewFile);
    vm.name = "notes.txt";

    const first = vm.submit(event);
    const second = vm.submit(event);

    expect(post).toHaveBeenCalledTimes(1);
    expect(vm.creating).toBe(true);
    resolvePost({});
    await Promise.all([first, second]);
    expect(post).toHaveBeenCalledTimes(1);
    expect(post.mock.calls[0][1]).toBe("/Example/notes.txt");
  });

  it.each([
    ["NewDir", NewDir, "Photos", "/Example/Photos/"],
    ["NewFile", NewFile, "notes.txt", "/Example/notes.txt"],
  ])("%s overwrites after the conflict question and closes both dialogs", async (_label, component, name, path) => {
    post.mockRejectedValueOnce(new Error("conflict")).mockResolvedValueOnce({});
    const vm = mount(component);
    vm.name = name;
    await vm.submit(event);
    expect(vm.creating).toBe(true);
    expect(mutations.closeTopPrompt).not.toHaveBeenCalled();

    await mutations.showPrompt.mock.calls[0][0].confirm(event, "overwrite");
    expect(post).toHaveBeenCalledTimes(2);
    expect(post.mock.calls[1][1]).toBe(path);
    expect(post.mock.calls[1][3]).toBe(true);
    expect(mutations.closeTopPrompt).toHaveBeenCalledTimes(2);
    expect(vm.creating).toBe(false);
  });

  it("numbers the name until it is free", async () => {
    const taken = new Error("conflict");
    post.mockRejectedValueOnce(taken).mockRejectedValueOnce(taken).mockResolvedValueOnce({});
    const vm = mount(NewDir);
    vm.name = "Photos";
    await vm.submit(event);
    await mutations.showPrompt.mock.calls[0][0].confirm(event, "rename");
    expect(post.mock.calls.map((call) => call[1])).toEqual([
      "/Example/Photos/",
      "/Example/Photos (1)/",
      "/Example/Photos (2)/",
    ]);
  });

  it("splits the name of a template into name and extension", async () => {
    post.mockResolvedValue({});
    const vm = mount(NewFile, { initialName: "report.md" });
    const [stem, extension] = root.querySelectorAll("input");
    expect([stem.value, extension.value]).toEqual(["report", "md"]);
    extension.value = "txt";
    extension.dispatchEvent(new Event("input"));
    await nextTick();
    await vm.submit(event);
    expect(post.mock.calls[0][1]).toBe("/Example/report.txt");
  });

  it("does not create when the name is empty", async () => {
    const vm = mount(NewDir);
    vm.name = "";
    await vm.submit(event);
    expect(post).not.toHaveBeenCalled();
  });
});
