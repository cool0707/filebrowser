import { describe, expect, it } from "vitest";
import { filterLogs, type LogEntry, logsAsText, mergeLogs } from "./serverLogs.ts";

const entry = (id: number, level: LogEntry["level"], message: string, request = false): LogEntry => ({
  id,
  time: "2026-12-28T23:28:02Z",
  level,
  source: "main.go:1",
  message,
  request,
});
const entries = [entry(1, "debug", "detail"), entry(2, "info", "Started"), entry(3, "warning", "GET 404", true), entry(4, "error", "gone")];
const ids = (list: LogEntry[]) => list.map(({ id }) => id);

describe("server logs", () => {
  it("filters by level, requests and text", () => {
    expect(ids(filterLogs(entries, "info", false, ""))).toEqual([2, 4]);
    expect(ids(filterLogs(entries, "debug", true, ""))).toEqual([1, 2, 3, 4]);
    expect(ids(filterLogs(entries, "error", true, ""))).toEqual([4]);
    expect(ids(filterLogs(entries, "debug", true, " started "))).toEqual([2]);
  });

  it("drops the oldest entries of a page left open", () => {
    const many = Array.from({ length: 5000 }, (_, index) => entry(index, "info", ""));
    const merged = mergeLogs(many, [entry(9999, "info", "")]);
    expect(merged).toHaveLength(5000);
    expect(merged[0]?.id).toBe(1);
    expect(merged.at(-1)?.id).toBe(9999);
  });

  it("writes one line per entry", () => {
    expect(logsAsText([entry(2, "info", "Started")])).toBe("2026-12-28T23:28:02Z [INFO] main.go:1 Started\n");
  });
});
