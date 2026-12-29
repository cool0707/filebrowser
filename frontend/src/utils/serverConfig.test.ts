import { describe, expect, it } from "vitest";
import { type ConfigField, configChanges, configGroups, nameFromKey, withValue } from "./serverConfig.ts";

const fields: ConfigField[] = [
  {
    key: "server",
    kind: "section",
    fields: [
      { key: "cacheDir", kind: "string", default: "tmp" },
      { key: "logging", kind: "items", fields: [{ key: "levels", kind: "string" }] },
      {
        key: "database",
        kind: "section",
        fields: [
          { key: "path", kind: "string" },
          { key: "migrateFrom", kind: "string" },
        ],
      },
      { key: "methods", kind: "section", fields: [{ key: "noauth", kind: "bool", default: false }] },
    ],
  },
];

const groups = configGroups(fields);

describe("configGroups", () => {
  it("gives lists and sections their own group, except sections with one setting", () => {
    expect(groups.map((group) => [group.path, group.fields.map((field) => field.path)])).toEqual([
      ["server", ["server.cacheDir", "server.methods.noauth"]],
      ["server.logging", ["server.logging"]],
      ["server.database", ["server.database.path", "server.database.migrateFrom"]],
    ]);
  });
});

describe("configChanges", () => {
  const saved = { server: { cacheDir: "a", logging: [{ levels: "info" }] } };

  it("contains only what changed", () => {
    expect(configChanges(groups, saved, withValue(saved, "server.logging", [{ levels: "debug" }]))).toEqual({
      server: { logging: [{ levels: "debug" }] },
    });
    expect(configChanges(groups, saved, saved)).toEqual({});
  });

  it("removes a setting with null", () => {
    expect(configChanges(groups, saved, withValue(saved, "server.cacheDir", undefined))).toEqual({ server: { cacheDir: null } });
  });

  it("does not write a default that was not set", () => {
    expect(configChanges(groups, saved, withValue(saved, "server.methods.noauth", false))).toEqual({});
    expect(configChanges(groups, saved, withValue(saved, "server.methods.noauth", true))).toEqual({ server: { methods: { noauth: true } } });
  });
});

describe("withValue", () => {
  it("drops sections that become empty and keeps the original", () => {
    const values = { a: { b: 1 }, c: 2 };
    expect(withValue(values, "a.b", undefined)).toEqual({ c: 2 });
    expect(values).toEqual({ a: { b: 1 }, c: 2 });
  });
});

describe("nameFromKey", () => {
  it("makes words and keeps abbreviations", () => {
    expect(nameFromKey("searchResultsLimit")).toBe("Search results limit");
    expect(nameFromKey("customCSS")).toBe("Custom CSS");
  });
});
