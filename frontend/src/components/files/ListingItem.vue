<template>
  <component
    ref="root"
    :is="isClickable ? 'a' : 'div'"
    :href="isClickable ? getUrl() : undefined"
    class="listing-item clickable no-select"
    :class="{
      activebutton: isSelected,
      'pinned-item': isPinned,
      hiddenFile: isHiddenNotSelected && !isDraggedOver,
      'half-selected': isDraggedOver,
      'drag-hover': isDraggedOver,
      'mobile-item': isMobileItem,
    }"
    :id="getID"
    role="button"
    tabindex="0"
    :draggable="isClickable ? isDraggable : undefined"
    @dragstart="clickable && dragStart($event)"
    @dragleave="clickable && dragLeave($event)"
    @dragover="clickable && dragOver($event)"
    @drop="clickable && drop($event)"
    @dragend="clickable && onDragEnd($event)"
    :data-dir="isDir"
    :data-type="type"
    :data-name="name"
    :data-index="index"
    :aria-label="name"
    :aria-selected="isSelected"
    @contextmenu="onRightClick"
    @click="click"
    @touchstart.passive="addSelected"
    @touchmove.passive="handleTouchMove"
    @touchend.passive="cancelContext"
    @mouseup="cancelContext"
  >
    <MemoCard
      v-if="showMemoCard"
      :previewUrl="textPreviewUrl"
      :modified="modified"
      :name="name"
      :load="inView"
      :large="galleryView"
    />
    <div v-if="!showMemoCard" :class="{ 'gallery-div': galleryView }">
      <Icon
        :mimetype="type"
        :active="isClickable ? isSelected : undefined"
        :thumbnailUrl="isThumbnailInView ? thumbnailUrl : ''"
        :filename="name"
        :hasPreview="hasPreview"
        :modified="modified"
        :created="isClickable ? undefined : created"
        :path="path"
        :source="source"
        :size="size"
        :isShared="isShared"
        :viewToken="viewToken"
        :textPreviewUrl="textPreviewUrl"
      />
      <button
        v-if="quickDownloadEnabled && galleryView"
        type="button"
        class="material-symbols overlay-icon overlay-icon--bottom clickable"
        aria-label="Download"
        @click.stop.prevent="downloadFile"
      >file_download</button>
    </div>

    <div v-if="!showMemoCard" class="text">
      <!-- For list/compact pin inside .name (inline), or if inlinePin is true (like on FileList) -->
      <p v-if="isListMode || inlinePin" class="name">
        <span :title="nameTitle">{{ displayName }}</span>
        <i v-if="isPinned" class="material-symbols pinned-indicator">push_pin</i>
      </p>
      <!-- For other views pin is separate -->
      <p v-else class="name">
        <span :title="nameTitle">{{ displayName }}</span>
      </p>
      <p v-if="showDetailsLine" class="details">
        <time :datetime="modified">{{ formattedTime }}</time>
        <span>{{ humanSize }}</span>
        <span v-if="hasDuration && formattedDuration">{{ formattedDuration }}</span>
      </p>
      <template v-else>
        <p class="size" :data-order="humanSize">{{ humanSize }}</p>
        <p class="modified" @mouseenter="setModifiedTitle"><time :datetime="modified">{{ formattedTime }}</time></p>
      </template>
      <p v-if="showKindColumn" class="kind">{{ kindLabel }}</p>
      <p v-if="showCreatedColumn" class="created" @mouseenter="setCreatedTitle">{{ formattedCreatedTime }}</p>
      <p v-if="hasDuration && !showDetailsLine" class="duration">{{ formattedDuration }}</p>
    </div>
    <div v-if="isPinned && !isListMode && !inlinePin" class="pin-icon-wrapper">
      <i class="material-symbols pinned-indicator">push_pin</i>
    </div>

    <Icon
      @click.stop="downloadFile"
      v-if="isClickable && quickDownloadEnabled && !galleryView"
      :filename="name"
      :hasPreview="hasPreview"
      mimetype="file_download"
      class="download-icon"
      role="button"
      aria-label="Download"
      tabindex="0"
      :clickable="true"
      :isShared="isShared"
    />

    <i v-if="isMobileItem && selectionMode" class="material-symbols item-check" aria-hidden="true">{{ isSelected ? "check_circle" : "radio_button_unchecked" }}</i>
    <button
      v-else-if="isMobileItem"
      type="button"
      class="item-menu"
      :aria-label="t('general.actions')"
      @click.stop.prevent="openItemMenu"
      @touchstart.stop.passive
      @contextmenu.stop.prevent
    >
      <i class="material-symbols">more_vert</i>
    </button>
  </component>
</template>

<script>
import { globalVars } from "@/utils/constants.ts";
import { hasCachedThumbnailBlob } from "@/utils/cache/imageCache.ts";
import { state, getters, mutations } from "@/store/index.ts"; // Import your custom store
import { isTouchPrimary } from "@/utils/viewport.js";

const selectedIndexSet = computed(() => {
  const set = new Set();
  for (const entry of state.selected) {
    if (typeof entry === "number") {
      set.add(entry);
    } else if (entry?.heldSelected) {
      for (const index of entry.heldSelected) set.add(index);
    }
  }
  return set;
});

// No dragging on touch devices: a draggable item would get in the way of the long-press menu.
const touchPrimary = isTouchPrimary();

const viewModeValue = computed(() => getters.viewMode());

const isListModeValue = computed(() => viewModeValue.value === "list" || viewModeValue.value === "compact");

const quickDownloadValue = computed(() =>
  getters.isShare() ? state.shareInfo?.quickDownload : state.user?.quickDownload
);

const showTypeColumnValue = computed(() => isListModeValue.value && state.user?.showTypeColumn);

const showCreationDateColumnValue = computed(() => isListModeValue.value && state.user?.showCreationDateColumn);

const mobileListingValue = computed(() => getters.isMobile() && ["listingView", "recentView"].includes(getters.currentView()));

const selectionModeValue = computed(() => getters.isSelectionMode());

/**
 * True when this item's thumbnail was loaded before and is still cached, so the Icon can show it on
 * its first render instead of flashing the type icon until the IntersectionObserver reports the item.
 * Mirrors the source/modified/size the Icon uses for its cache lookups.
 */
function hasCachedThumbnail(item) {
  if (!item.hasPreview || !item.path || !globalVars.enableThumbs) {
    return false;
  }
  const source = getters.isShare() ? state.shareInfo?.hash : (item.source || state.req?.source);
  const modified = item.modified || state.req?.modified || "";
  const size = viewModeValue.value === "gallery" ? "large" : "small";
  return hasCachedThumbnailBlob(source, item.path, modified, size);
}

// One IntersectionObserver per scroll container for all its items.
// rootMargin only grows a real root, with root: null it does not reach past an inner scroller (#main),
// so the 500px lookahead needs the scrolling ancestor as root.
const viewportCallbacks = new WeakMap();

const viewportObservers = new WeakMap(); // root element (or WINDOW_ROOT) -> observer

const WINDOW_ROOT = {};

const scrollRootByParent = new WeakMap(); // items of one group share the same parent, look it up once

function findScrollRoot(el) {
  const parent = el.parentElement;
  if (!parent) {
    return null;
  }
  if (scrollRootByParent.has(parent)) {
    return scrollRootByParent.get(parent);
  }
  let root = null;
  for (let node = parent; node; node = node.parentElement) {
    const overflowY = getComputedStyle(node).overflowY;
    if (overflowY === "auto" || overflowY === "scroll" || overflowY === "overlay") {
      root = node;
      break;
    }
  }
  scrollRootByParent.set(parent, root);
  return root;
}

function getViewportObserver(root) {
  const key = root || WINDOW_ROOT;
  let observer = viewportObservers.get(key);
  if (!observer) {
    observer = new IntersectionObserver(
      (entries) => {
        for (const entry of entries) {
          viewportCallbacks.get(entry.target)?.(entry.isIntersecting);
        }
      },
      { root, rootMargin: "500px", threshold: 0 },
    );
    viewportObservers.set(key, observer);
  }
  return observer;
}
</script>

<script setup vapor>
import { computed, nextTick, onBeforeUnmount, onMounted, provide, ref, shallowRef, useTemplateRef, watch } from "vue";
import { useI18n } from "@/i18n/index.ts";
import downloadFiles from "@/utils/download.js";
import { getHumanReadableFilesize } from "@/utils/filesizes.js";
import { getKindKey } from "@/utils/mimetype.js";
import { isTextPreviewableType } from "@/utils/textPreview.ts";
import { formatDuration } from "@/utils/files.js";
import { getObjectProperty } from '@/utils/object.js';
import { resourcesApi } from "@/api/index.js";
import { checkConflict } from "@/utils/upload.ts";
import { url } from "@/utils/index.ts";
import { formatTimestamp, fromNow } from "@/utils/moment.ts";
import { notify } from "@/notify/index.ts";
import { goToItemNotificationButton } from "@/utils/notificationActions.js";
import { notifyMoveCopyFailure } from "@/utils/appNotifications.js";
import Icon from "@/components/files/Icon.vue";
import MemoCard from "@/components/files/MemoCard.vue";
import { isMemoType, MEMO_EXTENSION } from "@/utils/memo.ts";

const props = defineProps({
  name: String,
  isDir: Boolean,
  source: String,
  type: String,
  size: Number,
  modified: String,
  created: String,
  index: [Number, String],
  readOnly: Boolean,
  path: String,
  reducedOpacity: Boolean,
  hash: String,
  hasPreview: Boolean,
  metadata: Object,
  hasDuration: Boolean,
  isShared: {
    type: Boolean,
    default: false,
  },
  displayFullPath: Boolean,
  updateGlobalState: {
    type: Boolean,
    default: true,
  },
  isSelectedProp: {
    type: Boolean,
    default: null, // null means use internal state
  },
  clickable: {
    type: Boolean,
    default: true,
  },
  forceFilesApi: {
    type: Boolean,
    default: false,
  },
  showLimitedOptions: {
    type: Boolean,
    default: false,
  },
  disableContextMenu: {
    type: Boolean,
    default: false,
  },
  inlinePin: {
    type: Boolean,
    default: false,
  },
  pinned: {
    type: Boolean,
    default: false,
  },
  viewToken: {
    type: String,
    default: "",
  },
});

const emit = defineEmits({
  "item-select": (payload) => payload != null && "index" in payload,
  "select-range": (payload) => payload != null && "startIndex" in payload && "endIndex" in payload,
});

const { t } = useI18n();
const rootRef = useTemplateRef("root");

const isThumbnailInView = ref(hasCachedThumbnail(props));
const isDraggedOver = ref(false);
const localSelected = ref(false);
const desktopDownloadDrag = ref(false);
let observedEl = null;
let observer = null;
let isUnmounted = false;
let touches = 0;
let touchStartX = 0;
let touchStartY = 0;
let isLongPress = false;
let isSwipe = false;
let contextTimeout = null;
let suppressClick = false;

// The Icons inside this item inject it with Icon.vue
const inView = shallowRef(false);
provide("inView", inView);

const displayName = computed(() => {
  // If displayFullPath is true, show the full path, otherwise just the name
  return props.displayFullPath ? props.path : props.name;
});

const nameTitle = computed(() => displayName.value);

const modifiedTitle = computed(() => state.user?.dateFormat
  ? fromNow(props.modified, state.user?.locale)
  : formatTimestamp(props.modified, state.user?.locale, { seconds: false }));

const createdTitle = computed(() => {
  if (!props.created) return "";
  return state.user?.dateFormat
    ? fromNow(props.created, state.user?.locale)
    : formatTimestamp(props.created, state.user?.locale, { seconds: false });
});

const galleryView = computed(() => viewModeValue.value === "gallery");
const quickDownloadEnabled = computed(() => quickDownloadValue.value);
const isHiddenNotSelected = computed(() => !isSelected.value && props.reducedOpacity);
const getID = computed(() => url.base64Encode(encodeURIComponent(`${props.source}::${props.path}`)));
const quickNav = computed(() => (state.user.singleClick || isMobileItem.value) && !state.multiple);

/** A row of the main listing on a phone: tap opens, long press selects, the menu has its own button */
const isMobileItem = computed(() => props.clickable && props.updateGlobalState && mobileListingValue.value);

const selectionMode = computed(() => selectionModeValue.value);
const showDetailsLine = computed(() => isMobileItem.value && isListMode.value);
const selected = computed(() => state.selected);

const isSelected = computed(() => {
  if (!props.updateGlobalState) {
    // If parent provides isSelectedProp, use it; otherwise use local state
    return props.isSelectedProp !== null ? props.isSelectedProp : localSelected.value;
  }
  return selectedIndexSet.value.has(Number(props.index));
});

const canMoveByDrag = computed(() => (!props.readOnly && getters.sourcePermissions(props.source).modify)
|| state.shareInfo.allowCreate);

const canDragToDesktop = computed(() => {
  // Chromium (Chrome/Edge) supports dragging an item out of the page to
  // download it via the non-standard "DownloadURL" data type. Folders are
  // downloaded as a zip archive streamed by the server.
  if (getters.isShare()) return false;
  return !!getters.sourcePermissions(props.source || state.req?.source).download;
});

const isDraggable = computed(() => !touchPrimary && (canMoveByDrag.value || canDragToDesktop.value));

const canDrop = computed(() => {
  if (!props.isDir) return false;
  if (props.readOnly === true) return false;

  for (const i of selected.value) {
    const item = getObjectProperty(state.req.items, i);
    if (!item) continue;
    // Also check if we're trying to drop an item onto itself
    if (item.path === props.path && state.req.source === props.source) {
      return false;
    }
    if (item.index === props.index) {
      return false;
    }
  }
  return true;
});

const thumbnailUrl = computed(() => {
  if (!globalVars.enableThumbs) {
    return "";
  }

  // Use the path prop if available (e.g., in duplicate finder),
  // otherwise construct from state.req.path + name (normal file listing)
  let previewPath;
  if (props.path) {
    previewPath = props.path;
  } else if (state.req?.path && props.name) {
    previewPath = url.joinPath(state.req.path, props.name);
  } else {
    return "";
  }

  // If forceFilesApi is true, always use authenticated files API
  if (props.forceFilesApi) {
    return resourcesApi.getPreviewURL(props.source || state.req?.source, previewPath, props.modified);
  }

  if (getters.isShare()) {
    return resourcesApi.getPreviewURLPublic(previewPath);
  }
  return resourcesApi.getPreviewURL(props.source || state.req?.source, previewPath, props.modified);
});

const textPreviewUrl = computed(() => {
  // The text preview endpoint is JSON, not an image, so it needs its own URL.
  // Reuse the same path resolution as thumbnailUrl so duplicates/FileTree work.
  if (!globalVars.enableThumbs) {
    return "";
  }
  // Only text-previewable names have a preview; other items must never build a URL
  // (a DuplicateFinder row can pass a text-like name with no source).
  if (!isTextPreviewableType(props.type) && !isMemoType(props.type)) {
    return "";
  }
  let previewPath;
  if (props.path) {
    previewPath = props.path;
  } else if (state.req?.path && props.name) {
    previewPath = url.joinPath(state.req.path, props.name);
  } else {
    return "";
  }
  // getTextPreviewURL throws without a source; return "" so the icon falls back.
  const source = props.source || state.req?.source;
  if (props.forceFilesApi) {
    return source ? resourcesApi.getTextPreviewURL(source, previewPath) : "";
  }
  if (getters.isShare()) {
    return resourcesApi.getTextPreviewURLPublic(previewPath);
  }
  return source ? resourcesApi.getTextPreviewURL(source, previewPath) : "";
});

/** Memos show their text instead of a name, where there is room for it. Lists of other places need the name. */
const showMemoCard = computed(() =>
  isMemoType(props.type) &&
  props.updateGlobalState &&
  !props.displayFullPath &&
  (viewModeValue.value === "normal" || galleryView.value) &&
  ["listingView", "recentView"].includes(getters.currentView()) &&
  textPreviewUrl.value !== "" &&
  !state.shareInfo?.disableThumbnails &&
  !state.user?.disablePreviewExt?.includes(MEMO_EXTENSION) &&
  !!getters.sourcePermissions(props.source).view);

const isClickable = computed(() => props.clickable);
const isPinned = computed(() => props.pinned);

// Computed properties for display values - Vue caches these automatically!
const humanSize = computed(() => props.type === "invalid_link"
  ? "invalid link"
  : getHumanReadableFilesize(props.size));

const formattedTime = computed(() => getters.getTime(props.modified));

const formattedCreatedTime = computed(() => {
  if (!props.created) return "";
  return getters.getTime(props.created);
});

const kindLabel = computed(() => {
  switch (getKindKey(props.type)) {
    case "directory":
      return t("general.folder");
    case "archive":
      return t("fileTypes.archive");
    case "audio":
      return t("fileTypes.audio");
    case "document":
      return t("fileTypes.document");
    case "ebook":
      return t("fileTypes.ebook");
    case "font":
      return t("fileTypes.font");
    case "image":
      return t("fileTypes.image");
    case "text":
      return t("fileTypes.text");
    case "video":
      return t("fileTypes.video");
    case "3d-model":
      return t("fileTypes.model3d");
    case "invalid_link":
      return t("fileTypes.brokenLink");
    default:
      return t("fileTypes.other");
  }
});

const formattedDuration = computed(() => formatDuration(props.metadata?.duration));
const showKindColumn = computed(() => !props.showLimitedOptions && showTypeColumnValue.value);
const showCreatedColumn = computed(() => !props.showLimitedOptions && showCreationDateColumnValue.value);
const isListMode = computed(() => isListModeValue.value);

async function observeViewport() {
  if (!props.hasPreview && getKindKey(props.type) !== "3d-model" && !isMemoType(props.type)) return;
  await nextTick();
  if (isUnmounted || observedEl) return;
  if (rootRef.value && rootRef.value instanceof Element) {
    observedEl = rootRef.value;
    viewportCallbacks.set(rootRef.value, (visible) => {
      inView.value = visible;
      if (visible) {
        isThumbnailInView.value = true;
      }
    });
    observer = getViewportObserver(findScrollRoot(rootRef.value));
    observer.observe(rootRef.value);
  }
}

function setModifiedTitle(event) {
  event.currentTarget.title = modifiedTitle.value;
}

function setCreatedTitle(event) {
  event.currentTarget.title = createdTitle.value;
}

/** @param {MouseEvent} event */
function downloadFile(event) {
  event.preventDefault();
  event.stopPropagation();
  if (props.updateGlobalState) {
    mutations.resetSelected();
    mutations.addSelected(props.index);
    downloadFiles(state.selected);
  } else {
    // Emit selection event for local handling
    emit('item-select', { index: props.index, selected: true });
  }
}

/** @param {TouchEvent} event */
function handleTouchMove(event) {
  if (!state.isSafari) return;
  const touch = event.touches[0];
  const deltaX = Math.abs(touch.clientX - touchStartX);
  const deltaY = Math.abs(touch.clientY - touchStartY);
  // Set a threshold for movement to detect a swipe
  const movementThreshold = 10; // Adjust as needed
  if (deltaX > movementThreshold || deltaY > movementThreshold) {
    isSwipe = true;
    cancelContext(); // Cancel long press if swipe is detected
  }
}

function cancelContext() {
  if (contextTimeout) {
    clearTimeout(contextTimeout);
    contextTimeout = null;
  }
  isLongPress = false;
}

function getUrl() {
  if (props.hash) {
    return `${globalVars.baseURL}public/share/${props.hash}/${url.encodedPath(props.path)}`;
  }
  return `${globalVars.baseURL}files/${encodeURIComponent(props.source)}${url.encodedPath(props.path)}`;
}

/** @param {MouseEvent} event */
function onRightClick(event) {
  event.preventDefault(); // Prevent default context menu
  // A long press; a mouse in a narrow window still gets the menu
  if (isMobileItem.value && event.pointerType !== "mouse") {
    toggleSelection();
    return;
  }
  if (props.updateGlobalState) {
    // If one or fewer items are selected, reset the selection
    if (!state.multiple && getters.selectedCount() < 2) {
      mutations.resetSelected();
      mutations.addSelected(props.index);
    }
  } else {
    // Build full item object similar to Search.vue
    const selectedItem = {
      name: props.name,
      isDir: props.isDir,
      source: props.source,
      type: props.type,
      size: props.size,
      modified: props.modified,
      created: props.created,
      hasPreview: props.hasPreview,
      metadata: props.metadata,
      hasDuration: props.hasDuration,
      hash: props.hash,
      pinned: props.pinned,
      path: props.path,
      url: props.path,
      index: props.index,
      heldSelected: state.selected.filter((entry) => typeof entry === "number"), // keeps the main listing highlighted while this item owns state.selected
    };
    mutations.resetSelected();
    mutations.addSelected(selectedItem);
  }
  if (props.disableContextMenu) {
    return;
  }
  mutations.showPrompt({
    name: "ContextMenu",
    props: {
      posX: event.clientX,
      posY: event.clientY,
      showLimitedOptions: props.showLimitedOptions,
    },
  });
}

/** Starts selecting several items, or adds/removes this one when already doing so */
function toggleSelection() {
  if (!state.multiple) {
    mutations.resetSelected();
    mutations.setMultiple(true);
    mutations.addSelected(props.index);
  } else if (isSelected.value) {
    mutations.removeSelected(props.index);
    if (state.selected.length === 0) {
      mutations.resetSelected();
      return;
    }
  } else {
    mutations.addSelected(props.index);
  }
  mutations.setLastSelectedIndex(props.index);
}

function openItemMenu() {
  mutations.resetSelected();
  mutations.addSelected(props.index);
  mutations.showPrompt({ name: "ContextMenu", props: { showCentered: true } });
}

/** @param {DragEvent} event */
function dragLeave(event) {
  // Only reset visual state for internal drags
  const isInternal = Array.from(event.dataTransfer.types).includes(
    "application/x-filebrowser-internal-drag"
  );
  if (isInternal) {
    isDraggedOver.value = false;
  }
}

/** @param {DragEvent} event */
function dragStart(event) {
  if (props.updateGlobalState) {
    if (state.selected.indexOf(props.index) === -1) {
      mutations.resetSelected();
      mutations.addSelected(props.index);
    }
  } else {
    // Emit selection event for local handling
    if (!localSelected.value) {
      emit('item-select', { index: props.index, selected: true });
    }
  }
  if (event.dataTransfer) {
    // Only mark as an internal (move) drag when moving is allowed, so
    // read-only users cannot trigger move attempts on drop.
    if (canMoveByDrag.value) {
      event.dataTransfer.setData(
        "application/x-filebrowser-internal-drag",
        "true"
      );
    }
    desktopDownloadDrag.value = canDragToDesktop.value && setDesktopDownloadData(event.dataTransfer);
  }
}

/** @param {DataTransfer} dataTransfer */
function setDesktopDownloadData(dataTransfer) {
  try {
    const source = props.source || state.req?.source;
    let filePath = props.path;
    if (!filePath && state.req?.path && props.name) {
      filePath = url.joinPath(state.req.path, props.name);
    }
    if (!source || !filePath) return false;
    // Folders: the download endpoint returns a zip (default algo) for directories.
    const downloadUrl = resourcesApi.getDownloadURL(source, filePath, false, false);
    const mime = props.isDir
      ? "application/zip"
      : props.type?.includes("/") ? props.type : "application/octet-stream";
    // Format: "<mime>:<filename>:<absolute url>" (Chromium only), so the name itself cannot hold a colon.
    const fileName = downloadDragName().replaceAll(":", "_");
    dataTransfer.setData("DownloadURL", `${mime}:${fileName}:${downloadUrl}`);
    // Marker so the listing's upload drop zone ignores this drag.
    dataTransfer.setData("application/x-filebrowser-download-drag", "true");
    dataTransfer.effectAllowed = canMoveByDrag.value ? "copyMove" : "copy";
    return true;
  } catch (_err) {
    // Dragging to the desktop is a convenience; never break the drag itself.
    return false;
  }
}

function downloadDragName() {
  return props.isDir ? `${props.name}.zip` : props.name;
}

/** @param {DragEvent} event */
function onDragEnd(event) {
  if (!desktopDownloadDrag.value) return;
  desktopDownloadDrag.value = false;
  const dt = event.dataTransfer;
  if (!dt || dt.dropEffect === "none") return;
  // Only report drops that landed outside the browser window (desktop / Explorer).
  const outside =
    event.clientX <= 0 || event.clientY <= 0 ||
    event.clientX >= window.innerWidth || event.clientY >= window.innerHeight;
  if (!outside) return;
  notify.showInfoToast(t("general.dragDownloadStarted", { name: downloadDragName() }), {
    icon: "download",
    duration: 4000,
  });
}

/** @param {DragEvent} event */
function dragOver(event) {
  if (!canDrop.value) return;

  // Only allow internal drags (from filebrowser items), not external files from desktop
  const isInternal = Array.from(event.dataTransfer.types).includes(
    "application/x-filebrowser-internal-drag"
  );

  if (!isInternal) return;

  event.preventDefault();
  isDraggedOver.value = true;
}

function dragEnd() {
  isDraggedOver.value = false;
}

/** @param {DragEvent} event */
async function drop(event) {
  isDraggedOver.value = false;
  if (!canDrop.value) return;

  // Only allow internal drags (from filebrowser items), not external files from desktop
  const isInternal = Array.from(event.dataTransfer.types).includes(
    "application/x-filebrowser-internal-drag"
  );

  if (!isInternal) {
    // Don't handle external drags - let the parent ListingView handle them
    return;
  }

  // Only stop propagation if we're actually going to handle this drop (moving files into a folder)
  event.preventDefault();
  event.stopPropagation();

  let items = [];
  for (const i of state.selected) {
    const item = getObjectProperty(state.req.items, i);
    if (!item) continue;
    items.push({
      from: item.path,
      fromSource: item.source,
      to: url.joinPath(props.path, item.name),
      toSource: props.source,
      name: item.name,
      isDir: item.type === 'directory',
    });
  }

  // Filter out items being dropped onto themselves or into their own subdirectories
  items = items.filter(item => {
    // Skip if source and destination are the same
    if (item.from === item.to) {
      return false;
    }

    // Skip if trying to move a directory into itself
    // Check if the destination path would be within the source path
    const fromPath = item.from;
    const destinationDir = props.path;

    // If destination dir is the same as or contains the source path, skip
    return !(fromPath === destinationDir || fromPath.startsWith(`${destinationDir}/`));
  });

  // If all items were filtered out, silently skip the operation
  if (items.length === 0) {
    return;
  }

  const checkAction = async () => {
    if (getters.isShare()) {
      return await resourcesApi.fetchFilesPublic(props.path, state.shareInfo.hash);
    } else {
      return await resourcesApi.fetchFiles(props.source, props.path);
    }
  }
  const response = await checkAction();
  const conflict = checkConflict(items, response?.items || [] );

  /**
   * @param {boolean} overwrite
   * @param {boolean} rename
   */
  const action = async (overwrite, rename) => {
    // Show move prompt with operation in progress
    mutations.showPrompt({
      name: "move",
      props: {
        operationInProgress: true,
      },
    });

    try {
      if (getters.isShare()) {
        await resourcesApi.moveCopyPublic(state.shareInfo.hash, items, "move", overwrite, rename);
      } else {
        await resourcesApi.moveCopy(items, "move", overwrite, rename);
      }
      // Notification to move into the folder
      const buttonProps = {
        icon: "folder",
        buttons: [
          goToItemNotificationButton(
            t("buttons.goToItem"),
            props.source,
            props.path,
            getters.isShare()
          ),
        ],
      };
      notify.showSuccess(t("prompts.moveSuccess"), buttonProps);
      // Close the prompt after successful operation and reload items for reflect the changes
      mutations.closeTopPrompt();
      mutations.setReload(true);
    } catch (error) {
      mutations.closeTopPrompt();
      notifyMoveCopyFailure(error);
    }
  };

  if (conflict) {
    mutations.showPrompt({
      name: "replace-rename",
      pinned: true,
      /**
       * @param {Event} confirmEvent
       * @param {string} option
       */
      confirm: async (confirmEvent, option) => {
        const overwrite = option === "overwrite";
        const rename = option === "rename";

        confirmEvent.preventDefault();
        mutations.closeTopPrompt();
        try {
          await action(overwrite, rename);
        } catch (error) {
          notifyMoveCopyFailure(error);
        }
      },
    });
    return;
  }

  try {
    await action(false, false);
  } catch (error) {
    notifyMoveCopyFailure(error);
  }
}

/** @param {TouchEvent} event */
function addSelected(event) {
  if (!state.isSafari) {
    return;
  }
  if (event.type !== "touchstart") {
    return;
  }
  const touch = event.touches[0];
  touchStartX = touch.clientX;
  touchStartY = touch.clientY;
  isLongPress = false; // Reset state
  isSwipe = false; // Reset swipe detection
  suppressClick = false;
  if (state.multiple && !isMobileItem.value) {
    return;
  }
  contextTimeout = setTimeout(() => {
    if (!isSwipe && isMobileItem.value) {
      suppressClick = true; // Safari still sends a click when the finger is lifted
      toggleSelection();
    } else if (!isSwipe) {
      // Only reset selection if this item is not already selected
      // This prevents resetting selection when trying to open context menu on selected item
      if (!isSelected.value) {
        if (props.updateGlobalState) {
          mutations.resetSelected();
          mutations.addSelected(props.index);
        } else {
          emit('item-select', { index: props.index, selected: true });
        }
      }
    }
  }, 500);
}

/** @param {MouseEvent} event */
function click(event) {
  if (suppressClick) {
    suppressClick = false;
    event.preventDefault();
    return;
  }
  if (isMobileItem.value && selectionMode.value) {
    event.preventDefault();
    toggleSelection();
    return;
  }
  if (event.button === 0) {
    // Left-click
    event.preventDefault();
    if (quickNav.value) {
      open();
    }
  }

  if (
    !state.user?.singleClick &&
    getters.selectedCount() !== 0 &&
    event.button === 0
  ) {
    event.preventDefault();
  }
  setTimeout(() => {
    touches = 0;
  }, 500);
  touches++;
  if (touches > 1) {
    open();
  }

  if (props.updateGlobalState) {
    if (event.shiftKey && selected.value.length > 0) {
      const clicked = Number(props.index);
      if (!Number.isNaN(clicked)) {
        let anchor = state.lastSelectedIndex;
        if (anchor === null) {
          anchor = state.selected.find((entry) => typeof entry === "number") ?? clicked;
        }
        let fi = Math.min(anchor, clicked);
        const la = Math.max(anchor, clicked);
        const range = [];
        for (; fi <= la; fi++) {
          range.push(fi);
        }
        mutations.setSelected(range);
        return;
      }
    }

    if (selected.value.indexOf(props.index) !== -1) {
      if (event.ctrlKey || event.metaKey) {
        mutations.removeSelected(props.index);
        mutations.setLastSelectedIndex(props.index);
        return;
      }
      // In multiple selection mode, clicking an already selected item should deselect it
      if (state.multiple) {
        mutations.removeSelected(props.index);
        mutations.setLastSelectedIndex(props.index);
        return;
      }

      if (selected.value.length > 1) {
        mutations.resetSelected();
        mutations.addSelected(props.index);
        mutations.setLastSelectedIndex(props.index);
        return;
      }
      // Single-select: clicking the only selected item again should deselect it.
      // ListingView's clickClear only runs when the click target is a child element,
      // but list/compact rows are full-width <a> tags so clicks often hit the anchor directly.
      mutations.resetSelected();
      if (event.currentTarget instanceof HTMLElement) {
        event.currentTarget.blur();
      }
      return;
    }

    if (
      !state.user?.singleClick &&
      !event.ctrlKey &&
      !event.metaKey &&
      !event.shiftKey &&
      !state.multiple
    ) {
      mutations.resetSelected();
    }
    mutations.addSelected(props.index);
    mutations.setLastSelectedIndex(props.index);
  } else {
    // Local selection handling - emit events instead of updating global state
    if (event.shiftKey) {
      // Shift-click: select range (emit event for parent to handle)
      emit('select-range', {
        startIndex: state.lastSelectedIndex !== null ? state.lastSelectedIndex : props.index,
        endIndex: props.index
      });
      return;
    }

    // Always toggle - parent component will handle the toggle logic
    // Just emit the index, parent will check current state and toggle
    emit('item-select', { index: props.index });
  }
}

function open() {
  // Don't navigate if updateGlobalState is false (component is being used as a picker/selector)
  if (!props.updateGlobalState) {
    return;
  }

  // Check if state.req.items exists and has the item at this index
  // This prevents errors when ListingItem is used outside of the main file listing (e.g., duplicate finder)
  if (getters.isMixedList()) {
    mutations.rememberMixedList(props);
  } else {
    if (state.previousHistoryItem?.returnTo) {
      mutations.setPreviousHistoryItem(null);
    }
    const currentItem = getObjectProperty(state.req.items, props.index);
    if (currentItem) {
      state.pendingHighlight = {
        path: `${state.req.path.replace(/\/+$/, "")}/${currentItem.name}`,
        source: state.req.source,
      };
    }
  }
  url.goToItem(props.source, props.path, null, false, getters.isShare());
}

watch(() => props.hasPreview, (value) => {
  if (value && !observedEl) {
    void observeViewport();
  }
});

onMounted(async () => {
  await observeViewport();
});

onBeforeUnmount(() => {
  isUnmounted = true;
  if (observedEl) {
    observer?.unobserve(observedEl);
    observer = null;
    viewportCallbacks.delete(observedEl);
    observedEl = null;
  }
});
</script>

<style>
.download-icon {
  cursor: pointer;
  color: var(--surfaceSecondary);
}

.listing-item {
  -webkit-touch-callout: none; /* Disable the default long press preview */
}

.listing-item.pinned-item {
  border-color: color-mix(in srgb, var(--primaryColor) 35%, transparent);
}

/* Ensure items maintain their height while offscreen content is skipped */
.listing-item > div {
  min-height: 1em; /* Forces layout calculation even with hidden content */
}

.hiddenFile {
  opacity: 0.5;
}

.activebutton {
  height: 10em;
}

.half-selected {
  border-width: var(--borderWidth) !important;
  border-color: var(--primaryColor) !important;
  border-style: solid !important;
}
</style>
