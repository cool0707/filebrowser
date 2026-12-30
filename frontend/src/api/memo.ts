import { sharePublicAuthHeaders } from "@/api/resources.js";
import { getters, state } from "@/store/index.ts";
import { markDirMetadataItemChanged } from "@/utils/cache/metadataCache.ts";
import type { Memo, MemoContent } from "@/utils/memo.ts";
import type { MemoSaveBody } from "@/utils/memoSaver.ts";
import { getApiPath, getPublicApiPath } from "@/utils/url.js";
import { fetchURL, HttpError } from "./utils.ts";

/** In a share, `source` is its hash */
function memoUrl(route: string, source: string, path: string, params: Record<string, string> = {}): string {
  return getters.isShare()
    ? getPublicApiPath(route, { path, hash: state.shareInfo.hash, ...params })
    : getApiPath(route, { path, source, ...params });
}

async function request<T>(method: string, source: string, path: string, body?: FormData): Promise<T> {
  try {
    const response = await fetchURL(memoUrl("resources/memo", source, path), {
      method,
      ...(body && { body }),
      headers: getters.isShare() ? sharePublicAuthHeaders(state.shareInfo.hash) as Record<string, string> : {},
    });
    return await response.json();
  } catch (error) {
    if (!(error instanceof HttpError)) throw error;
    let message = error.message;
    try {
      message = JSON.parse(message).message ?? message;
    } catch {
      // not JSON, e.g. from a proxy
    }
    throw new HttpError(message, error.status);
  }
}

function formOf(memo: object, images: Map<string, Blob> = new Map()): FormData {
  const form = new FormData();
  form.append("memo", JSON.stringify(memo));
  for (const [name, image] of images) form.append("asset", image, name);
  return form;
}

function markChanged(source: string, path: string) {
  markDirMetadataItemChanged(getters.isShare() ? { isShare: true, hash: state.shareInfo.hash } : { source }, path);
}

export function getMemo(source: string, path: string): Promise<Memo> {
  return request("GET", source, path);
}

/** Fails with status 409 when the name is taken */
export async function createMemo(source: string, path: string, content: MemoContent): Promise<{ revision: string }> {
  const result = await request<{ revision: string }>("POST", source, path, formOf(content));
  markChanged(source, path);
  return result;
}

/** Fails with status 409 when the memo was changed since `body.revision` */
export async function saveMemo(
  source: string,
  path: string,
  body: MemoSaveBody,
  images: Map<string, Blob>,
): Promise<{ revision: string }> {
  const result = await request<{ revision: string }>("PUT", source, path, formOf(body, images));
  markChanged(source, path);
  return result;
}

/** `version` keeps the browser from showing an older image of the same name */
export function memoImageUrl(source: string, path: string, name: string, version: string): string {
  return window.origin + memoUrl("resources/memo/asset", source, path, { name, v: version });
}

/** Address of an image for a card, from the address of its text preview */
export function memoImageUrlFromPreview(previewUrl: string, name: string, version: string): string {
  const url = new URL(previewUrl);
  url.pathname = url.pathname.replace(/resources\/preview\/text$/, "resources/memo/asset");
  url.searchParams.set("name", name);
  url.searchParams.set("v", version);
  return url.href;
}
