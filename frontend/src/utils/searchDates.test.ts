import { describe, expect, it } from "vitest";
import { datePresetOf, datePresetOptions, datePresets } from "./searchDates.ts";

const now = new Date(2026, 0, 3, 1);
const rangeOf = (id: string) => datePresets(now).find((preset) => preset.id === id)?.range;

describe("date presets of the search", () => {
  it("count from the local day, also across a year", () => {
    expect(rangeOf("today")).toEqual({ newer: "2026-01-03", older: "" });
    expect(rangeOf("days-7")).toEqual({ newer: "2025-12-27", older: "" });
    expect(rangeOf("last-year")).toEqual({ newer: "2025-01-01", older: "2026-01-01" });
  });

  it("are found again by their range", () => {
    for (const { id, range } of datePresets(now)) {
      expect(datePresetOf(range, now)).toBe(id);
    }
    expect(datePresetOf({ newer: "2020-05-01", older: "" }, now)).toBe("custom");
  });

  it("have a label in the language of the user", () => {
    const labels = { any: "any", lastDays: (days: number) => `last ${days}`, custom: "custom" };
    expect(datePresetOptions(labels, "ja", now).map((option) => option.label)).toEqual([
      "any", "今日", "last 7", "last 30", "2026年", "2025年", "custom",
    ]);
  });
});
