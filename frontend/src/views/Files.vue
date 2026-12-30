<template>
  <div>
    <div v-if="loadingProgress > 0 && loadingProgress < 100" class="progress-line" :style="{ width: `${loadingProgress}%`, ...moveWithSidebar }"></div>
    <Errors v-if="error" :errorCode="error.status" />
    <component v-else-if="currentViewLoaded" :is="views[capitalize(currentView)]" :fbdata="req"></component>
    <div v-else>
      <StatusMessage loading />
    </div>
  </div>
</template>

<script setup vapor>
import { capitalize, computed, markRaw, nextTick, onBeforeUnmount, onMounted, onUnmounted, ref, toRaw, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useI18n } from "@/i18n/index.ts";
import { createAsyncComponent } from "@/utils/asyncComponent.js";
import { resourcesApi, shareApi, mediaApi } from "@/api/index.js";
import Errors from "@/views/Errors.vue";
import Preview from "@/views/files/Preview.vue";
import HomeView from "@/views/files/HomeView.vue";
import ListingView from "@/views/files/ListingView.vue";
import { state, mutations, getters } from "@/store/index.ts";
import { handleUnauthorizedError } from "@/utils/auth.js";
import { extractSourceFromPath, removeLastDir, removeTrailingSlash, pathsMatch } from "@/utils/url.js";
import { selectAndScrollToIndex } from "@/utils/listing/selectAndScroll.ts";
import { globalVars } from "@/utils/constants.ts";
import { syncEventTheme } from "@/utils/theme.js";
import { isRichTextPreviewMimeType } from "@/utils/mimetype.js";
import { invalidateDirMetadataCache } from "@/utils/cache/metadataCache.ts";
import { clearImageCache } from "@/utils/cache/imageCache.ts";
import { listingCacheKey, getCachedListing, cacheListing, deleteCachedListing, clearListingCache } from "@/utils/cache/listingCache.ts";
import { homeListing } from "@/utils/homeListing.ts";
import { sameArchivePlace } from "@/utils/archiveTree.ts";
import { showShareDownloadPrompt as openShareDownloadPrompt } from "@/utils/download.js";
import StatusMessage from "@/components/StatusMessage.vue";
import { showHalloweenNotice } from "@/utils/halloweenNotice.ts";

function directoryListingHasMediaChildren(req) {
  return (
    req?.type === "directory" &&
    req.items?.some((i) => i.type?.startsWith("audio") || i.type?.startsWith("video"))
  );
}

function sameListing(a, b) {
  if (!Array.isArray(a) || !Array.isArray(b) || a.length !== b.length) {
    return false;
  }
  const describeItem = (i) =>
    [ i.type, i.size, i.modified,
      i.created, i.pinned, i.hasPreview,
      i.isShared, i.hidden, i.viewToken,
    ].join("|");
  const known = new Map();
  for (const item of a) {
    known.set(item.name, describeItem(item));
  }
  return b.every((item) => known.get(item.name) === describeItem(item));
}

function reusableParentItems(inScope, filePath) {
  const req = state.req;
  if (!req || !inScope(req)) {
    return null;
  }
  const items = req.type === "directory" ? req.items : req.parentDirItems;
  if (!Array.isArray(items)) {
    return null;
  }
  return items.some((item) => pathsMatch(item.path, filePath)) ? items : null;
}

/** @returns {Promise<{ items?: object[], name: string, type: string, path: string, source: string, hash?: string, token?: string, parentDirItems?: object[] }>} */
async function fetchShareItemWithParent(sharePassword, signal, canReuseParent = false) {
  let file = await resourcesApi.fetchFilesPublic(
    state.shareInfo.subPath,
    state.shareInfo.hash,
    sharePassword,
    false,
    false,
    false,
    signal
  );
  file.hash = state.shareInfo.hash;
  mutations.setShareData({ passwordValid: true });

  if (file.type === "directory") {
    return file;
  }

  let directoryPath = removeLastDir(state.shareInfo.subPath);
  if (!directoryPath || directoryPath === "") {
    directoryPath = "/";
  }
  const shouldFetchParent = directoryPath !== state.shareInfo.subPath;
  const cachedParent = shouldFetchParent && canReuseParent
    ? reusableParentItems((req) => req.hash === state.shareInfo.hash, file.path)
    : null;
  const contentPromise = getters.shouldFetchFileContent(file)
    ? resourcesApi
        .fetchFilesPublic(
          state.shareInfo.subPath,
          state.shareInfo.hash,
          sharePassword,
          true,
          false,
          false,
          signal
        )
        .catch(() => file)
    : Promise.resolve(file);
  const promises = [contentPromise];
  if (shouldFetchParent && !cachedParent) {
    promises.push(
      resourcesApi
        .fetchFilesPublic(directoryPath, state.shareInfo.hash, sharePassword, false, false, false, signal)
        .catch(() => null)
    );
  }
  const results = await Promise.all(promises);
  file = results[0];
  file.hash = state.shareInfo.hash;
  if (cachedParent) {
    file.parentDirItems = cachedParent;
  } else if (shouldFetchParent && results[1]?.items) {
    file.parentDirItems = results[1].items;
  }
  return file;
}

/** @returns {Promise<{ items?: object[], name: string, type: string, path: string, source: string, parentDirItems?: object[] }>} */
async function fetchAuthItemWithParent(fetchSource, fetchPath, canReuseParent = false, signal) {
  let res = await resourcesApi.fetchFiles(fetchSource, fetchPath, false, false, false, signal);
  if (res.type === "directory") {
    return res;
  }
  let directoryPath = removeLastDir(res.path);
  if (!directoryPath || directoryPath === "") {
    directoryPath = "/";
  }
  const shouldFetchParent = directoryPath !== res.path;
  const cachedParent = shouldFetchParent && canReuseParent
    ? reusableParentItems((req) => req.source === res.source, res.path)
    : null;
  const contentPromise = getters.shouldFetchFileContent(res)
    ? resourcesApi.fetchFiles(res.source, res.path, true, false, false, signal).catch(() => res)
    : Promise.resolve(res);
  const promises = [contentPromise];
  if (shouldFetchParent && !cachedParent) {
    promises.push(
      resourcesApi.fetchFiles(res.source, directoryPath, false, false, false, signal).catch(() => null)
    );
  }
  const results = await Promise.all(promises);
  res = results[0];
  if (cachedParent) {
    res.parentDirItems = cachedParent;
  } else if (shouldFetchParent && results[1]?.items) {
    res.parentDirItems = results[1].items;
  }
  return res;
}

const views = {
  Preview,
  ListingView,
  HomeView,
  Editor: createAsyncComponent(() => import('@/views/files/Editor.vue')),
  OnlyOfficeEditor: createAsyncComponent(() => import('@/views/files/OnlyOfficeEditor.vue')),
  WopiEditor: createAsyncComponent(() => import('@/views/files/WopiEditor.vue')),
  EpubViewer: createAsyncComponent(() => import('@/views/files/EpubViewer.vue')),
  DocViewer: createAsyncComponent(() => import('@/views/files/DocViewer.vue')),
  MarkdownViewer: createAsyncComponent(() => import('@/views/files/MarkdownViewer.vue')),
  MemoViewer: createAsyncComponent(() => import('@/views/files/MemoViewer.vue')),
  ArchiveViewer: createAsyncComponent(() => import('@/views/files/ArchiveViewer.vue')),
  ThreeJsViewer: createAsyncComponent(() => import('@/views/files/ThreeJs.vue')),
  Slideshow: createAsyncComponent(() => import('@/views/files/Slideshow.vue')),
};

const { t } = useI18n();
const route = useRoute();
const router = useRouter();

const error = ref(null);
const lastPath = ref("");
const loadingProgress = ref(0);
// Share-specific data
const sharePassword = ref("");
const attemptedPasswordLogin = ref(false);
const lastShareHash = ref("");
const fetchId = ref(0);
const loadingFetchId = ref(0);
const fetchController = ref(null);
const currentView = computed(() => getters.currentView());
const currentViewLoaded = computed(() => getters.currentView() !== "");
const req = computed(() => state.req);
const reload = computed(() => state.reload);

const moveWithSidebar = computed(() => {
  const style = {
    width: `${loadingProgress.value}%`,
  };
  if (getters.isStickySidebar() && getters.isSidebarVisible()) {
    style.left = "var(--sidebar-width)";
  }
  return style;
});

function selectAndScroll(name, replaceSelection = false) {
  const index = state.req?.items?.findIndex((item) => item.name === name) ?? -1;
  return index !== -1 && selectAndScrollToIndex(index, replaceSelection);
}

async function highlightPending(final = true) {
  const pHighlight = state.pendingHighlight;
  if (!pHighlight) return;
  await nextTick();
  if (state.pendingHighlight !== pHighlight) return;
  if (pHighlight.source && pHighlight.source !== state.req?.source) return;

  const norm = (src) => `/${(src || "").split("/").filter(Boolean).join("/")}`;
  const clean = pHighlight.path.replace(/\/+$/, "");
  const idx = clean.lastIndexOf("/");
  const parent = idx <= 0 ? "/" : clean.slice(0, idx);
  const name = clean.slice(idx + 1);
  if (norm(parent) !== norm(state.req?.path)) return;
  if (selectAndScroll(name, true) || final) {
    state.pendingHighlight = null;
  }
}

async function patchMediaMetadataIfNeeded(listing, source) {
  if (!directoryListingHasMediaChildren(listing)) {
    loadingProgress.value = 100;
    return;
  }
  loadingProgress.value = 90;
  const path = listing.path;
  const currentSource = listing.source ?? source;
  const currentHash = state.shareInfo?.hash;
  const isShare = getters.isShare();
  const isCurrentListing = () => isShare
    ? getters.isShare() && state.shareInfo?.hash === currentHash && state.req?.path === path
    : !getters.isShare() && state.req?.source === currentSource && state.req?.path === path;
  try {
    const metaMap = await mediaApi.getDirectoryMetadataMap(
      isShare ? state.shareInfo.subPath : path,
      { source: currentSource },
    );
    if (!isCurrentListing()) {
      return;
    }
    if (state.req.items) {
      mutations.patchListingMetadata(state.req.items, metaMap);
    }
    loadingProgress.value = 100;
  } catch {
    if (isCurrentListing()) {
      loadingProgress.value = 0;
    }
  }
}

/** Kept for the next visit, so the list doesn't have to wait for all sources again */
const sourceFolders = new Map();

/** Lists the sources at once, then adds their dates and sizes. */
async function showHome(signal) {
  const sources = Object.keys(state.sources.info);
  const show = () => mutations.replaceRequest(homeListing(t("general.home"), sources, sourceFolders));
  mutations.setReload(false);
  mutations.setNavigationTransitioning(false);
  error.value = null;
  document.title = `${globalVars.name} - ${t("general.files")} - ${t("general.home")}`;
  show();
  loadingProgress.value = 10;
  await Promise.all(sources.map(async (source) => {
    const folder = await resourcesApi.fetchSourceFolder(source, signal);
    if (signal.aborted) return;
    if (folder) sourceFolders.set(source, folder);
    else sourceFolders.delete(source);
  }));
  if (signal.aborted) return;
  show();
  loadingProgress.value = 100;
}

async function fetchData() {
  const hash = getters.shareHash();
  const isShare = hash !== "";
  const localFetchId = ++fetchId.value;
  const isStale = () => localFetchId !== fetchId.value;
  fetchController.value?.abort();
  const controller = new AbortController();
  fetchController.value = controller;
  const signal = controller.signal;

  // Fetch and store share info if this is a share
  if (isShare) {
    let shareInfo;
    try {
      shareInfo = await shareApi.getShareInfoPublic(hash, signal);
    } catch (e) {
      if (isStale()) return;
      error.value = e;
      loadingProgress.value = 0;
      mutations.replaceRequest({});
      mutations.setLoading("share", false);
      return;
    }
    if (isStale()) return;

    // Check if the response is an error (has status field indicating error)
    if (!shareInfo || shareInfo.status >= 400) {
      // show message that share is invalid and don't do anything else
      error.value = {
        status: shareInfo?.status || "share404",
        message: shareInfo?.message || "errors.shareNotFound",
      };
      loadingProgress.value = 0;
      return;
    }

    // Valid share - add the hash and other required fields, then store in state
    shareInfo.hash = hash;

    const sameShare =
      lastShareHash.value.length === hash.length &&
      lastShareHash.value.indexOf(hash) === 0;
    if (lastShareHash.value && !sameShare) {
      sharePassword.value = "";
    }
    lastShareHash.value = hash;

    // Parse share route to get subPath
    const urlPath = getters.routePath('public/share')
    const parts = urlPath.split("/");
    // Decode each part since URL paths are encoded
    const decodedParts = parts.slice(2).map(part => decodeURIComponent(part));
    shareInfo.subPath = `/${decodedParts.join("/")}`;
    // Set shareInfo in state
    mutations.setShareInfo(shareInfo);

    // Check for password requirement (applies to both regular and upload shares)
    if (shareInfo.hasPassword) {
      if (sharePassword.value === "") {
        sharePassword.value = localStorage.getItem(`sharepass:${shareInfo.hash}`);
        if (sharePassword.value === null || sharePassword.value === "") {
          showPasswordPrompt();
          return;
        }
      }
    }

    if (shareInfo.themeColor) {
      document.documentElement.style.setProperty("--primaryColor", shareInfo.themeColor);
    }

    // Handle password (same for both regular and upload shares)
    if (sharePassword.value === null) {
      sharePassword.value = "";
    }
  }

  if (getters.isHome()) {
    mutations.clearShareData();
    lastPath.value = state.route.path;
    if (state.reload) clearListingCache();
    await showHome(signal);
    return;
  }

  if (state.deletedItem) {
    return;
  }

  if (!state.user.sorting) {
    mutations.updateListingSortConfig({
      field: "name",
      asc: true,
    });
  }

  // keep the list mounted
  const wasReload = state.reload;
  const keepList =
    wasReload &&
    state.req?.type === "directory" &&
    Array.isArray(state.req.items) &&
    lastPath.value === state.route.path;
  if (!keepList) {
    mutations.setLoading(isShare ? "share" : "files", true);
    loadingFetchId.value = localFetchId;
  }
  error.value = null;
  mutations.setReload(false);
  if (wasReload) {
    clearListingCache();
  }
  let cacheKey = null;
  let cachedPending = null;
  let showingCached = false;

  try {
    if (isShare) {
      // For upload shares, validate password on startup and return early
      // Password validation happens via fetchPub call, which will throw 401 if incorrect
      // A 404 (or 501 from older servers) means browsing is disabled (expected for upload shares) and indicates auth succeeded
      if (state.shareInfo.shareType === "upload") {
        // Initialize password validation state
        if (state.shareInfo.hasPassword) {
          mutations.setShareData({ passwordValid: false });
          try {
            await resourcesApi.fetchFilesPublic(state.shareInfo.subPath, state.shareInfo.hash, sharePassword.value, false, false, false, signal);
            if (isStale()) return;
            // If we get here, password is valid (unlikely for upload shares, but handle it)
            mutations.setShareData({ passwordValid: true });
            error.value = null; // Clear any previous errors
          } catch (e) {
            if (isStale()) return;
            // 404 (or 501 from older servers) means browsing is disabled for upload shares - this is expected and means auth succeeded
            if (e.status === 404 || e.status === 501) {
              mutations.setShareData({ passwordValid: true });
              error.value = null; // Clear any previous errors
            } else {
              throw e;
            }
          }
        } else {
          // No password required, mark as validated
          mutations.setShareData({ passwordValid: true });
          error.value = null; // Clear any previous errors
        }
        return;
      }

      // For regular shares, validate password on startup (similar to upload shares)
      if (state.shareInfo.hasPassword) {
        mutations.setShareData({ passwordValid: false });
        await resourcesApi.fetchFilesPublic(state.shareInfo.subPath, state.shareInfo.hash, sharePassword.value, false, false, false, signal);
        if (isStale()) return;
        mutations.setShareData({ passwordValid: true });
        error.value = null; // Clear any previous errors
      } else {
        // No password required, mark as validated
        mutations.setShareData({ passwordValid: true });
        error.value = null; // Clear any previous errors
      }

      mutations.resetSelected();
      mutations.setMultiple(false);

      if (state.shareInfo?.singleFileShare) {
        mutations.setSidebarVisible(true);
      }

      loadingProgress.value = 10;
      const file = await fetchShareItemWithParent(sharePassword.value, signal, !wasReload);
      if (isStale()) return;
      mutations.replaceRequest(file);
      if (file.type !== "directory") {
        state.pendingHighlight = { path: file.path, source: file.source };
      }
      document.title = `${globalVars.name} - ${t("general.share")} - ${file.name}`;
      await patchMediaMetadataIfNeeded(file);
      if (isStale()) return;
      if (route.query.download === "true") {
        promptShareDownload(file);
      }
    }

    // === FILES-SPECIFIC INITIALIZATION ===
    else {
      if (!getters.isLoggedIn()) {
        return;
      }

      // Clear share data when accessing files
      mutations.clearShareData();
      const routePath = removeTrailingSlash(getters.routePath());

      // With a single source /files/ opens that source, several are listed by showHome
      if (routePath === "/files") {
        let targetPath = `/${state.sources.current}`;
        for (const link of state.user?.sidebarLinks || []) {
          if (link.target.startsWith('/')) {
            if (!link.category.startsWith('source')) {
              continue;
            }
            targetPath = `/files/${link.sourceName}${link.target}`;
            break;
          }
        }
        // Source named "files" yields targetPath "/files", which is a no-op from /files/.
        if (removeTrailingSlash(targetPath) === "/files" && state.sources.current) {
          targetPath = `/files/${encodeURIComponent(state.sources.current)}/`;
        }
        void router.push(targetPath);
        return;
      }

      const result = extractSourceFromPath(getters.routePath(), Object.keys(state.sources.info));

      if (result.source === "" && state.sources.count === 1) {
        const fallback = state.sources.defaultSource || state.sources.current;
        if (fallback) {
          result.source = fallback;
          result.path = "/";
        }
      }

      if (result.source === "") {
        // No sources available - show a more graceful message instead of error popup
        error.value = { message: t("index.noSources") };
        mutations.replaceRequest({});
        return;
      }
      mutations.resetSelected();

      loadingProgress.value = 10;
      const fetchSource = decodeURIComponent(result.source);
      const fetchPath = decodeURIComponent(result.path);
      // highlight the directory we just left
      const prevReq = state.req;
      if (!wasReload && prevReq?.type === "directory" && prevReq.source === fetchSource) {
        const up = fetchPath.split("/").filter(Boolean);
        const down = (prevReq.path || "").split("/").filter(Boolean);
        if (down.length > up.length && up.every((seg, i) => seg === down[i])) {
          state.pendingHighlight = { path: `/${down.slice(0, up.length + 1).join("/")}`, source: fetchSource };
        }
      }
      // Show the last listing of the folder and refresh it in the background
      cacheKey = listingCacheKey(fetchSource, fetchPath);
      const cached = wasReload ? null : getCachedListing(cacheKey);
      if (cached) {
        if (state.sources.count > 1) {
          mutations.setCurrentSource(cached.res.source);
        }
        cachedPending = state.pendingHighlight;
        document.title = `${globalVars.name} - ${t("general.files")} - ${cached.res.name}`;
        mutations.replaceRequest(cached.res);
        showingCached = true;
        lastPath.value = state.route.path;
        mutations.setLoading("files", false);
        if (state.navigation.isTransitioning) {
          mutations.setNavigationTransitioning(false);
        }
        void highlightPending(false);
      }

      const res = await fetchAuthItemWithParent(fetchSource, fetchPath, !wasReload, signal);
      if (isStale()) return;
      if (state.sources.count > 1) {
        mutations.setCurrentSource(res.source);
      }
      document.title = `${globalVars.name} - ${t("general.files")} - ${res.name}`;
      if (cached && res.type === "directory" && sameListing(state.req?.items, res.items)) {
        if (Array.isArray(res.parentDirItems)) {
          res.parentDirItems = markRaw(res.parentDirItems);
        }
        Object.assign(state.req, res, { items: state.req.items });
        cacheListing(cacheKey, toRaw(state.req));
        await patchMediaMetadataIfNeeded(state.req, fetchSource);
      } else {
        if (cachedPending && !state.pendingHighlight && state.selected.length === 0) {
          state.pendingHighlight = cachedPending;
        }
        mutations.replaceRequest(res);
        showingCached = false;
        if (res.type === "directory") {
          lastPath.value = state.route.path;
        }
        if (res.type !== "directory") {
          state.pendingHighlight = { path: res.path, source: res.source };
        }
        mutations.setLoading("files", false);
        if (res.type === "directory") {
          cacheListing(cacheKey, res);
        } else {
          deleteCachedListing(cacheKey);
        }
        await patchMediaMetadataIfNeeded(res, fetchSource);
      }
    }

  } catch (e) {
    if (isStale()) return;
    // An expired session answers 401: go to login rather than show a permission error.
    if (handleUnauthorizedError(e, isShare)) return;
    if (showingCached && ![401, 403, 404].includes(e?.status)) {
      loadingProgress.value = 0;
      return;
    }
    if (cacheKey) {
      deleteCachedListing(cacheKey);
    }
    error.value = e;
    mutations.replaceRequest({});
    loadingProgress.value = 0;

    // Keep the user on the current files/share URL and show <Errors> inline.
    // Do not navigate to /403|/404|/500 — those standalone routes have no Layout
    // and leave users stranded after an access denial or missing path.
    if (e.status === 401 && isShare) {
      // Handle share password requirement
      clearStoredSharePassword(state.shareInfo?.hash);
      attemptedPasswordLogin.value = sharePassword.value !== "";
      // Reset password validation state on wrong password
      mutations.setShareData({ passwordValid: false });
      // Clear error for upload shares so upload interface can be shown once password is correct
      if (state.shareInfo?.shareType === "upload") {
        error.value = null;
      }
      showPasswordPrompt();
    }
  } finally {
    if (loadingFetchId.value === localFetchId) {
      loadingFetchId.value = 0;
      mutations.setLoading(isShare ? "share" : "files", false);
      // Clear navigation transition when data fetch completes
      if (state.navigation.isTransitioning) {
        mutations.setNavigationTransitioning(false);
      }
    }
  }
  if (isStale()) return;
  void highlightPending();
  lastPath.value = state.route.path;
}

function storeSharePassword(hash, password) {
  if (!hash || !password) {
    return;
  }
  localStorage.setItem(`sharepass:${hash}`, password);
}

function clearStoredSharePassword(hash) {
  if (!hash) {
    return;
  }
  localStorage.removeItem(`sharepass:${hash}`);
}

function showPasswordPrompt() {
  mutations.showPrompt({
    name: "password",
    pinned: true,
    props: {
      submitCallback: (password) => {
        sharePassword.value = password;
        storeSharePassword(state.shareInfo?.hash, password);
        void fetchData();
      },
      showWrongCredentials: attemptedPasswordLogin.value,
      initialPassword: sharePassword.value,
    },
  });
}

function resolveShareDownloadPath(file) {
  const subPath = state.shareInfo?.subPath;
  if (subPath && subPath !== "/") {
    return subPath;
  }
  if (file?.path && file.path !== "/") {
    return file.path;
  }
  return "/";
}

function promptShareDownload(file) {
  const downloadPath = resolveShareDownloadPath(file);
  openShareDownloadPrompt([{
    path: downloadPath,
    name: file?.name,
    type: file?.type,
    size: file?.size,
    isDir: file?.type === "directory",
  }]);
}

function keyEvent(event) {
  // F1!
  if (event.key === "F1" && !event.ctrlKey && !event.metaKey) {
    event.preventDefault();
    mutations.setSearch(false);
    if (!getters.currentPromptName()) {
      mutations.showPrompt("help"); // Use mutation
    }
  }

  // Ctrl+, - navigate to settings
  if (event.ctrlKey && event.key === ',') {
    event.preventDefault();
    void router.push('/settings');
  }

  // Esc! - for shares, reset selection
  if (getters.isShare() && event.key === "Escape") {
    if (getters.selectedCount() > 0) {
      mutations.resetSelected();
    }
  }
  // F2! - for rename in listing or preview
  if (event.key === "F2" && !event.ctrlKey && !event.metaKey) {
    event.preventDefault();
    if (getters.currentPromptName()) return;

    const canModify = getters.sourcePermissions().modify;

    if (getters.isPreviewView() && canModify) {
      const parentItems = state.navigation.listing || [];
      mutations.showPrompt({
        name: "rename",
        props: {
          item: state.req,
          parentItems: parentItems
        },
      });
    } else if (getters.currentView() === 'listingView' && canModify && state.selected.length === 1) {
      const item = getters.getFirstSelected();
      if (item) {
        mutations.showPrompt({ name: "rename", props: { item, parentItems: [] } });
      }
    }
  }
  // F4 - refresh listing and cache
  if (event.key === "F4" && !event.ctrlKey && !event.metaKey && !event.repeat) {
    if (getters.currentPromptName() || !getters.isFolderView()) return;
    event.preventDefault();
    invalidateDirMetadataCache();
    clearImageCache();
    mutations.setReload(true);
  }
  // CTRL+E - switch between editor and markdown viewer
  if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 'e') {
    event.preventDefault();
    const currentFile = state.req;
    if (isRichTextPreviewMimeType(currentFile?.type)) {
      const currentView = getters.currentView();
      if (currentView === 'editor') {
        void router.replace({ hash: '#preview' });
      } else if (currentView === 'markdownViewer') {
        if (getters.sourcePermissions()?.modify) {
          void router.replace({ hash: '#edit' });
        }
      }
    }
  }
  // Ctrl+F1, Ctrl+F2, Ctrl+F3 to change view modes
  if ((event.ctrlKey || event.metaKey) && ['F1', 'F2', 'F3'].includes(event.key)) {
    if (!getters.isFolderView()) return;
    event.preventDefault();

    const key = event.key;
    let baseMode;
    switch (key) {
      case 'F1':
        baseMode = 'normal';
        break;
      case 'F2':
        baseMode = 'icons';
        break;
      case 'F3':
        baseMode = 'list';
        break;
      default: return;
    }
    const size = state.user?.gallerySize ?? 5;
    let newViewMode = baseMode;
    if (baseMode === 'list') {
      newViewMode = size <= 3 ? 'compact' : 'list';
    } else if (baseMode === 'icons') {
      newViewMode = size <= 4 ? 'icons' : 'gallery';
    }

    mutations.updateDisplayPreferences({ viewMode: newViewMode });
    void mutations.updateCurrentUser({ viewMode: newViewMode });
    mutations.closeHovers();
  }
}

watch(router.currentRoute, (to, from) => {
  // Moving inside an open archive needs no new request
  if (to.path === from.path && getters.currentView() === "archiveViewer" && !sameArchivePlace(to.query, from.query)) return;
  syncEventTheme(getters.eventTheme() === "halloween");
  fetchData();
});

watch(reload, (value) => {
  if (value) {
    fetchData();
  }
});

syncEventTheme(getters.eventTheme() === "halloween");
showHalloweenNotice();
fetchData();

onMounted(() => {
  window.addEventListener("keydown", keyEvent);
});

onBeforeUnmount(() => {
  fetchId.value++;
  fetchController.value?.abort();
  window.removeEventListener("keydown", keyEvent);
});

onUnmounted(() => {
  mutations.replaceRequest({}); // Use mutation
});
</script>

<style>
.progress-line {
  position: fixed;
  top: 4em;
  left: 0;
  right: 0;
  height: 1px;
  background: var(--primaryColor);
  z-index: 2000;
  transition: width 0.3s ease, left 0.22s cubic-bezier(0.2, 0, 0, 1);
}
</style>
