import { toStandardLocale } from "../i18n/index.ts";

/** What the date inputs of the search filters hold: YYYY-MM-DD, or "" */
export interface DateRange {
  /** Modified on this day or later */
  newer: string;
  /** Modified before this day */
  older: string;
}

const DAYS_PRESETS = [7, 30];

function dateInputValue(date: Date) {
  const pad = (n: number, length = 2) => String(n).padStart(length, "0");
  return `${pad(date.getFullYear(), 4)}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`;
}

function daysAgo(days: number, now: Date) {
  return dateInputValue(new Date(now.getFullYear(), now.getMonth(), now.getDate() - days));
}

/** The ranges to choose from. `days` counts back from today, `year` is a calendar year. */
export function datePresets(now = new Date()): { id: string; days?: number; year?: number; range: DateRange }[] {
  const year = now.getFullYear();
  return [
    { id: "any", range: { newer: "", older: "" } },
    { id: "today", days: 0, range: { newer: daysAgo(0, now), older: "" } },
    ...DAYS_PRESETS.map((days) => ({ id: `days-${days}`, days, range: { newer: daysAgo(days, now), older: "" } })),
    { id: "this-year", year, range: { newer: `${year}-01-01`, older: "" } },
    { id: "last-year", year: year - 1, range: { newer: `${year - 1}-01-01`, older: `${year}-01-01` } },
  ];
}

/** The id of the preset with this range, or "custom" */
export function datePresetOf(range: DateRange, now = new Date()): string {
  return datePresets(now).find((p) => p.range.newer === range.newer && p.range.older === range.older)?.id ?? "custom";
}

interface PresetLabels {
  any: string;
  lastDays: (days: number) => string;
  custom: string;
}

/** The presets as options with a label, and "custom" at the end */
export function datePresetOptions(labels: PresetLabels, locale = "en-us", now = new Date()) {
  const intlLocale = toStandardLocale(locale);
  const label = ({ days, year }: { days?: number; year?: number }) => {
    if (year !== undefined) {
      return new Intl.DateTimeFormat(intlLocale, { year: "numeric" }).format(new Date(year, 0, 1));
    }
    if (days === undefined) return labels.any;
    if (days > 0) return labels.lastDays(days);
    const today = new Intl.RelativeTimeFormat(intlLocale, { numeric: "auto" }).format(0, "day");
    return today.charAt(0).toLocaleUpperCase(intlLocale) + today.slice(1);
  };
  return [
    ...datePresets(now).map((preset) => ({ value: preset.id, label: label(preset) })),
    { value: "custom", label: labels.custom },
  ];
}
