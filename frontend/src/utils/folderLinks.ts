import { encodedPath } from "@/utils/url.js";

export interface FolderLink {
  name: string;
  url: string;
  path: string;
}

/** The folders of `path` from the top one down, with links below `base` (which ends with a slash). */
export function folderLinks(path: string, base: string): FolderLink[] {
  const names = path.split("/").filter(Boolean);
  const encoded = encodedPath(path).split("/").filter(Boolean);
  return names.map((name, i) => ({
    name,
    url: `${base}${encoded.slice(0, i + 1).join("/")}/`,
    path: `/${names.slice(0, i + 1).join("/")}`,
  }));
}
