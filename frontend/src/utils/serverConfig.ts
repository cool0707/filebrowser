import { shallowRef, watch } from "vue";
import i18n from "@/i18n/index.ts";
import { getApiPath } from "@/utils/url.js";

export type ConfigKind = "bool" | "int" | "string" | "section" | "list" | "ints" | "items" | "map";

/** A setting of the config file, as the server describes it. */
export interface ConfigField {
  key: string;
  kind: ConfigKind;
  /** In English */
  description?: string;
  default?: unknown;
  options?: string[];
  /** The options are combined with "|" */
  multiple?: boolean;
  secret?: boolean;
  /** Changes apply without a restart */
  live?: boolean;
  /** Environment variable that sets it in place of the file */
  env?: string;
  /** Other config file that has the section */
  file?: string;
  fields?: ConfigField[];
}

export type ConfigValues = Record<string, unknown>;

export interface ConfigFile {
  path: string;
  writable: boolean;
  fields: ConfigField[];
  values: ConfigValues;
  restartRequired: boolean;
  /** Differs after a restart */
  instance: string;
}

export interface PlacedField {
  /** Keys joined with "." */
  path: string;
  field: ConfigField;
}

/** The settings of one part of the file, without those of the sections within it. */
export interface ConfigGroup extends PlacedField {
  /** Key at the start of the path */
  top: string;
  file?: string;
  fields: PlacedField[];
}

export const isConfigObject = (value: unknown): value is ConfigValues =>
  typeof value === "object" && value !== null && !Array.isArray(value);

export const sameValue = (a: unknown, b: unknown) => JSON.stringify(a) === JSON.stringify(b);

const isNested = (field: ConfigField) => field.kind === "section" || field.kind === "items" || field.kind === "map";

/** Splits the settings into groups. A section with a single setting of its own gives it to the one around it. */
export function configGroups(fields: ConfigField[]): ConfigGroup[] {
  return fields.flatMap((field) => sectionGroups({ path: field.key, field }, field.key, field.file));
}

function sectionGroups(section: PlacedField, top: string, file: string | undefined): ConfigGroup[] {
  const own: ConfigGroup = { ...section, top, file, fields: [] };
  const groups = [own];
  for (const field of section.field.fields ?? []) {
    const placed = { path: `${section.path}.${field.key}`, field };
    if (field.kind === "section") {
      const [first, ...others] = sectionGroups(placed, top, file);
      if (first && first.fields.length > 1) groups.push(first);
      else own.fields.push(...(first?.fields ?? []));
      groups.push(...others);
    } else if (isNested(field)) {
      groups.push({ ...placed, top, file, fields: [placed] });
    } else {
      own.fields.push(placed);
    }
  }
  return groups;
}

export function getValue(values: ConfigValues, path: string): unknown {
  return path.split(".").reduce<unknown>((value, key) => (isConfigObject(value) ? value[key] : undefined), values);
}

/** Returns a copy with the value. undefined removes it, and the sections that are empty then. */
export function withValue(values: ConfigValues, path: string, value: unknown): ConfigValues {
  const [key = "", ...rest] = path.split(".");
  const current = values[key];
  let next = value;
  if (rest.length > 0) {
    next = withValue(isConfigObject(current) ? current : {}, rest.join("."), value);
    if (Object.keys(next as ConfigValues).length === 0) next = undefined;
  }
  const { [key]: _old, ...others } = values;
  if (next === undefined) return others;
  return { ...values, [key]: next };
}

/** What to send to the server to get from the saved to the edited values. null removes a setting. */
export function configChanges(groups: ConfigGroup[], saved: ConfigValues, edited: ConfigValues): ConfigValues {
  let changes: ConfigValues = {};
  for (const { path, field } of groups.flatMap((group) => group.fields)) {
    const before = getValue(saved, path);
    const after = getValue(edited, path);
    const staysDefault = before === undefined && sameValue(after, field.default);
    if (!sameValue(before, after) && !staysDefault) changes = withValue(changes, path, after ?? null);
  }
  return changes;
}

/** A value such as ${PORT}, which the server takes from its environment */
export const isEnvReference = (value: unknown): value is string => typeof value === "string" && /\$\{?[A-Za-z_]/.test(value);

/** searchResultsLimit -> Search results limit */
export function nameFromKey(key: string): string {
  const words = key.replace(/([a-z\d])([A-Z])/g, "$1 $2").split(" ");
  const text = words.map((word) => (/^[A-Z\d]{2,}$/.test(word) ? word : word.toLowerCase())).join(" ");
  return text.charAt(0).toUpperCase() + text.slice(1);
}

type Texts = Record<string, [name: string, description?: string]>;

const translated = shallowRef<Texts>({});

async function loadTexts(locale: string) {
  translated.value = locale === "ja" ? ((await import("./serverConfig.ja.json")).default as unknown as Texts) : {};
}

/** Loads the names and descriptions. Only Japanese has its own; the others show the English text of the server. */
export function useConfigTexts() {
  watch(i18n.global.locale, (locale) => void loadTexts(locale), { immediate: true });
}

export function configName({ path, field }: PlacedField): string {
  return translated.value[path]?.[0] ?? nameFromKey(field.key);
}

export function configDescription({ path, field }: PlacedField): string {
  return translated.value[path]?.[1] ?? field.description ?? "";
}

/** With the path in the file, to find it in the documentation */
export function configHelp(placed: PlacedField): string {
  return [configDescription(placed), placed.path].filter(Boolean).join("\n");
}

/** Resolves when another instance of the server answers, or to false after the time limit. */
export async function waitForRestart(instance: string, timeoutMs = 90_000, intervalMs = 1000): Promise<boolean> {
  const end = Date.now() + timeoutMs;
  while (Date.now() < end) {
    await new Promise<void>((resolve) => {
      setTimeout(resolve, intervalMs);
    });
    try {
      const response = await fetch(getApiPath("settings/config-file"), { cache: "no-store", signal: AbortSignal.timeout(5000) });
      // The new instance may want a new login
      if (response.status === 401) return true;
      if (response.ok && (await response.json()).instance !== instance) return true;
    } catch {
      // Not up yet
    }
  }
  return false;
}
