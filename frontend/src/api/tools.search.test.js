import { beforeEach, describe, expect, it, vi } from "vitest";

vi.mock("@/notify", () => ({ notify: { showError: vi.fn() } }));
vi.mock("@/utils/url.js", () => ({
  getApiPath: (_path, params) => JSON.stringify(params),
}));
vi.mock("./utils", () => ({ fetchURL: vi.fn(), fetchJSON: vi.fn() }));

import { fetchURL } from "./utils.ts";
import { search } from "./tools.js";

describe("search result limit", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    fetchURL.mockResolvedValue({ json: async () => [] });
  });

  it("passes the selected limit with repeated scopes and terms", async () => {
    await search(null, ["one", "two"], "", false, {
      limit: 750,
      terms: ["document"],
      perSourceScopes: [{ source: "one", path: "/docs" }, { source: "two", path: "/" }],
    });
    expect(JSON.parse(fetchURL.mock.calls[0][0])).toMatchObject({
      limit: "750", terms: ["document"], scope: ["one:/docs", "two:/"],
    });
  });

  it("leaves quick search at the server default", async () => {
    await search("/", "one", "document");
    expect(JSON.parse(fetchURL.mock.calls[0][0])).not.toHaveProperty("limit");
  });

  it("preserves the size viewer request", async () => {
    await search("/", "one", "", true);
    expect(JSON.parse(fetchURL.mock.calls[0][0])).toMatchObject({ largest: "true" });
    expect(JSON.parse(fetchURL.mock.calls[0][0])).not.toHaveProperty("limit");
  });
});

describe("search progress", () => {
  const respond = (...chunks) => fetchURL.mockResolvedValue(new Response(new ReadableStream({
    start(controller) {
      for (const chunk of chunks) controller.enqueue(chunk);
      controller.close();
    },
  })));
  const run = (onProgress) => search("/", "one", "a", false, { onProgress, suppressNotify: true });

  it("reports each line and returns the last one", async () => {
    // Chunks may end anywhere, even within a character.
    const bytes = new TextEncoder().encode('[{"path":"/書"}]\n[{"path":"/書"},{"path":"/a"}]\n');
    respond(bytes.slice(0, 12), bytes.slice(12, 25), bytes.slice(25));
    const reported = [];
    const result = await run((found) => { reported.push(found.map(({ path }) => path)); });
    expect(JSON.parse(fetchURL.mock.lastCall[0]).stream).toBe("true");
    expect(reported).toEqual([["/書"], ["/書", "/a"]]);
    expect(result.map(({ path }) => path)).toEqual(["/書", "/a"]);
  });

  it("fails when the response has no result", async () => {
    respond();
    await expect(run(() => {})).rejects.toThrow("Invalid search response");
  });
});
