import { watch } from "vue";
import i18n from "@/i18n/index.ts";
import { notify } from "@/notify/index.ts";
import { router } from "@/router/index.ts";
import { getters, mutations, state } from "@/store/index.ts";
import { globalVars } from "@/utils/constants.ts";
import { buildItemUrl, pathsMatch } from "@/utils/url.js";

// Both are also in public/share-target-sw.js, which writes what this reads
const DB_NAME = "filebrowser-share-target";
const STORE = "shares";

/** Lets the installed app receive files from the share sheet of the system. */
export async function registerShareTarget() {
  // Undefined on plain http:// pages, whatever the DOM types say
  const workers = navigator.serviceWorker as ServiceWorkerContainer | undefined;
  if (!workers) return;
  try {
    await workers.register(`${globalVars.baseURL}public/static/share-target-sw.js`, {
      scope: `${globalVars.baseURL}share-target`,
    });
  } catch (error) {
    console.warn("Could not register the share target:", error);
  }
}

function openDatabase(): Promise<IDBDatabase> {
  return new Promise((resolve, reject) => {
    const request = indexedDB.open(DB_NAME, 1);
    request.onupgradeneeded = () => request.result.createObjectStore(STORE);
    request.onsuccess = () => resolve(request.result);
    request.onerror = () => reject(request.error ?? new Error("IndexedDB failed"));
  });
}

/** Any page can post a form to the share target, so a name must not lead out of the picked folder. */
export function plainFileName(name: string): string {
  const base = name.split(/[\\/]/).pop()?.trim() ?? "";
  return base === "" || base === "." || base === ".." ? "shared" : base;
}

/** The files of one share. They are removed from the storage: the app keeps them from here on. */
export async function takeSharedFiles(id: string): Promise<File[]> {
  const db = await openDatabase();
  try {
    const files = await new Promise<File[] | undefined>((resolve, reject) => {
      const transaction = db.transaction(STORE, "readwrite");
      const store = transaction.objectStore(STORE);
      const request = store.get(id) as IDBRequest<File[] | undefined>;
      request.onsuccess = () => store.delete(id);
      transaction.oncomplete = () => resolve(request.result);
      transaction.onerror = () => reject(transaction.error ?? new Error("IndexedDB failed"));
    });
    return (files ?? []).map((file) => {
      const name = plainFileName(file.name);
      return name === file.name ? file : new File([file], name, { type: file.type, lastModified: file.lastModified });
    });
  } finally {
    db.close();
  }
}

/** Resolves to true once `ready` holds, or to false when the user goes elsewhere first. */
function waitUntil(ready: () => boolean, left: () => boolean): Promise<boolean> {
  return new Promise((resolve) => {
    const stop = watch(
      () => (left() ? "left" : ready() ? "ready" : "waiting"),
      (now) => {
        if (now === "waiting") return;
        resolve(now === "ready");
        queueMicrotask(() => stop());
      },
      { immediate: true, flush: "post" },
    );
  });
}

/** Opens the app on its first page and asks where to save the files of a share. */
export async function receiveSharedFiles(id: string) {
  let files: File[] = [];
  if (id) {
    try {
      files = await takeSharedFiles(id);
    } catch (error) {
      console.error("Could not read the shared files:", error);
    }
  }
  await router.replace("/files/");
  if (files.length === 0) {
    notify.showError(i18n.global.t("prompts.shareReceiveFailed"));
    return;
  }
  // Changing the page closes the open dialog, and /files/ may lead on to the only source
  const shown = await waitUntil(
    () => state.sources.hasSourceInfo && !getters.isLoading() && (getters.isHome() || state.req.type === "directory"),
    () => !getters.routePath().startsWith("/files"),
  );
  if (shown) {
    mutations.showPrompt({ name: "save-shared", props: { files } });
  }
}

/** Opens the folder and uploads there, so the upload dialog can compare with what is in it. */
export async function uploadToFolder(files: File[], source: string, path: string) {
  await router.push(buildItemUrl(source, path));
  const target = state.route.path;
  const shown = await waitUntil(
    () =>
      !getters.isLoading() &&
      state.req.type === "directory" &&
      state.req.source === source &&
      pathsMatch(state.req.path, path),
    () => state.route.path !== target,
  );
  if (shown) {
    mutations.showPrompt({ name: "upload", props: { initialItems: files, targetPath: path } });
  }
}
