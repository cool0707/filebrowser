import type { FileListItem, ReqObject } from "@/store/types.ts";

/** What is known about the top folder of a source */
export interface SourceFolder {
  size: number;
  modified: string;
  created?: string;
}

/** The folder above all sources. It only exists here; its empty source gives no permissions. */
export function homeListing(name: string, sources: string[], folders: Map<string, SourceFolder>): ReqObject {
  const items = sources.map((source) => ({
    name: source,
    source,
    path: "/",
    type: "directory",
    size: 0,
    modified: "",
    ...folders.get(source),
  })) as FileListItem[];
  return { name, source: "", path: "/", type: "directory", items } as unknown as ReqObject;
}

export function isHomeListing(req?: Partial<ReqObject> | null) {
  return req?.type === "directory" && req.source === "";
}
