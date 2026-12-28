/** An entry of the archive listing of the server */
export interface ArchiveEntry {
  index: number;
  path: string;
  size: number;
  modified: string;
  localTime?: boolean;
  isDir?: boolean;
  encrypted?: boolean;
}

/** A row of an open folder inside an archive */
export interface ArchiveItem {
  name: string;
  path: string;
  isDir: boolean;
  /** -1 when unknown */
  size: number;
  modified: string;
  /** Position in the archive; folders without an entry of their own have none */
  index?: number;
  encrypted: boolean;
}

export interface ArchiveLink {
  name: string;
  url: string;
  path: string;
  icon: string;
}

function queryValue(query: unknown, name: "inside" | "entry"): unknown {
  return (query as Record<string, unknown> | null | undefined)?.[name];
}

const BROWSABLE = /\.(zip|7z|rar|tar|tgz|tbz2?|txz|tar\.(gz|bz2|xz))$/i;

/** Whether the server can list the contents. Keep in step with archiveview.go. */
export function isBrowsableArchive(name: string): boolean {
  return BROWSABLE.test(name);
}

function entryTime({ modified, localTime }: ArchiveEntry): string {
  if (!modified || modified.startsWith("0001-")) return "";
  // Without a zone, Date reads it as the clock time of the visitor
  return localTime ? modified.replace(/Z$/, "") : modified;
}

/** The files and folders directly inside `folder` ("" is the top), in archive order. */
export function archiveItems(entries: ArchiveEntry[], folder: string): ArchiveItem[] {
  const prefix = folder ? `${folder}/` : "";
  const items = new Map<string, ArchiveItem>();
  for (const entry of entries) {
    if (!entry.path.startsWith(prefix) || entry.path.length === prefix.length) continue;
    const rest = entry.path.slice(prefix.length);
    const slash = rest.indexOf("/");
    const name = slash === -1 ? rest : rest.slice(0, slash);
    const isDir = slash !== -1 || !!entry.isDir;
    const own = slash === -1;
    const known = items.get(name);
    // Many archives only have entries for the files, their folders show anyway
    if (known && (!own || (known.isDir && !isDir))) continue;
    items.set(name, {
      name,
      path: prefix + name,
      isDir,
      size: isDir ? 0 : entry.size,
      modified: own ? entryTime(entry) : "",
      index: own ? entry.index : undefined,
      encrypted: own && !!entry.encrypted,
    });
  }
  return [...items.values()];
}

/** The open folder inside the archive, from the address */
export function archiveFolder(query: unknown): string {
  const inside = queryValue(query, "inside");
  return typeof inside === "string" ? inside : "";
}

/** Index of the open file inside the archive, from the address */
export function archiveOpenEntry(query: unknown): number | null {
  const entry = queryValue(query, "entry");
  return typeof entry === "string" && /^\d+$/.test(entry) ? Number(entry) : null;
}

export function sameArchivePlace(a: unknown, b: unknown): boolean {
  return archiveFolder(a) === archiveFolder(b) && archiveOpenEntry(a) === archiveOpenEntry(b);
}

/** Address one level up: from a file to its folder, then folder by folder. Null at the top. */
export function archiveUpQuery(query: unknown): Record<string, string> | null {
  const folder = archiveFolder(query);
  if (archiveOpenEntry(query) !== null) return folder ? { inside: folder } : {};
  if (!folder) return null;
  const parent = folder.split("/").slice(0, -1).join("/");
  return parent ? { inside: parent } : {};
}

/** The archive itself and the folders down to the open one */
export function archiveLinks(archiveName: string, routePath: string, query: unknown): ArchiveLink[] {
  const names = archiveFolder(query).split("/").filter(Boolean);
  return [
    { name: archiveName, url: routePath, path: "", icon: "archive" },
    ...names.map((name, i) => {
      const path = names.slice(0, i + 1).join("/");
      return { name, url: `${routePath}?inside=${encodeURIComponent(path)}`, path, icon: "folder" };
    }),
  ];
}

/** Text in UTF-8, UTF-16 with a mark, or else the usual legacy encoding for the language. */
export function decodeText(bytes: Uint8Array, locale = ""): string {
  if (bytes[0] === 0xff && bytes[1] === 0xfe) return new TextDecoder("utf-16le").decode(bytes);
  if (bytes[0] === 0xfe && bytes[1] === 0xff) return new TextDecoder("utf-16be").decode(bytes);
  try {
    return new TextDecoder("utf-8", { fatal: true }).decode(bytes);
  } catch {
    const lang = locale.toLowerCase();
    const legacy = lang.startsWith("ja") ? "shift_jis"
      : lang.startsWith("ko") ? "euc-kr"
      : lang.startsWith("zh-tw") ? "big5"
      : lang.startsWith("zh") ? "gb18030"
      : "windows-1252";
    return new TextDecoder(legacy).decode(bytes);
  }
}

/** Whether the start of a file looks like binary data rather than text */
export function looksBinary(bytes: Uint8Array): boolean {
  if ((bytes[0] === 0xff && bytes[1] === 0xfe) || (bytes[0] === 0xfe && bytes[1] === 0xff)) return false;
  return bytes.subarray(0, 8000).includes(0);
}
