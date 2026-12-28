import { resourcesApi } from "@/api/index.js";
import { getters, mutations, state } from "@/store/index.ts";
import type { FileListItem } from "@/store/types.ts";

type OpenFile = Partial<
  Pick<FileListItem, "name" | "path" | "size" | "type" | "source" | "modified" | "created" | "hasPreview">
>;

/** Makes the file a viewer shows the only selected one, so that the actions of the bar apply to it. */
export function selectOpenFile(file: OpenFile = state.req) {
  mutations.resetSelected();
  mutations.addSelected({
    name: file.name ?? "",
    path: file.path ?? "",
    size: file.size,
    type: file.type,
    source: file.source,
    modified: file.modified,
    created: file.created,
    hasPreview: file.hasPreview,
  });
}

/** URL of the contents of the open file, also in a share. */
export function openFileViewURL(viewToken?: string): string {
  const { req, shareInfo } = state;
  const share = getters.isShare() ? { path: shareInfo.subPath, hash: shareInfo.hash } : null;
  return resourcesApi.getViewURL(req.source, req.path, viewToken, share, false, req.type || req.name);
}
