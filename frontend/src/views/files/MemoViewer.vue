<template>
  <div
    class="memo-view"
    :class="{ tinted: !!tint }"
    :style="tint ? { '--memo-color': tint } : undefined"
    @contextmenu="menuTrigger.onContextMenu"
    @touchstart.passive="menuTrigger.onTouchStart"
    @touchmove.passive="menuTrigger.onTouchMove"
    @touchend="menuTrigger.cancel"
    @touchcancel="menuTrigger.cancel"
  >
    <div v-if="error" class="memo-error">
      <i class="material-symbols">feedback</i>
      <p>{{ error }}</p>
    </div>
    <StatusMessage v-else-if="!loaded" loading />
    <template v-else>
      <div v-if="canEdit" class="memo-toolbar no-select">
        <button
          v-for="tool in tools"
          :key="tool.id"
          type="button"
          class="action memo-tool"
          :class="{ active: tool.pressed }"
          :data-action="tool.id"
          :title="tool.label"
          :aria-label="tool.label"
          :aria-pressed="tool.pressed"
          @mousedown.prevent
          @click="tool.run"
        >
          <i class="material-symbols">{{ tool.icon }}</i>
        </button>
        <span class="memo-status" :class="status" role="status">{{ statusText }}</span>
      </div>

      <div v-if="colorsOpen" class="memo-colors no-select">
        <button
          v-for="name in MEMO_COLORS"
          :key="name"
          type="button"
          class="memo-color"
          :class="{ active: color === name }"
          :style="{ '--swatch': memoColorValue(name) ?? 'transparent' }"
          :data-color="name"
          :title="colorLabel(name)"
          :aria-label="colorLabel(name)"
          :aria-pressed="color === name"
          @mousedown.prevent
          @click="setColor(name)"
        >
          <i v-if="color === name" class="material-symbols">check</i>
        </button>
      </div>

      <div v-if="status === 'conflict'" class="warning-banner memo-conflict">
        <i class="material-symbols">warning</i>
        <span>{{ t("memo.conflict") }}</span>
        <button type="button" class="button button--outline" data-action="keep-mine" @click="keepMine">{{ t("memo.keepMine") }}</button>
        <button type="button" class="button button--outline" data-action="load-other" @click="loadOther">{{ t("memo.loadOther") }}</button>
      </div>

      <template v-if="editing">
        <textarea
          ref="input"
          v-model="text"
          class="memo-input"
          :placeholder="t('memo.placeholder')"
          :aria-label="t('memo.title')"
          :maxlength="MAX_TEXT_LENGTH"
          @input="changed"
          @keydown.stop="onKeydown"
          @paste="onPaste"
          @dragover.prevent
          @drop="onDrop"
        ></textarea>
        <div v-if="usedImages.length > 0" class="memo-images">
          <img v-for="name in usedImages" :key="name" :src="imageUrl(name)" alt="" @click="onImageClick(name)" />
        </div>
      </template>
      <!-- biome-ignore lint/nursery/noVueVHtml: renderMemo sanitizes -->
      <div v-else class="memo-content" :class="{ editable: canEdit }" @click="onContentClick" v-html="html"></div>
    </template>

    <MemoImageViewer
      v-if="openImage"
      :images="viewerImages"
      :name="openImage"
      :covered="!!imageMenu"
      @close="openImage = ''"
      @show="openImage = $event"
      @menu="imageMenu = $event"
    />
    <ImageMenu v-if="imageMenu" :items="imageMenuItems" :x="imageMenu.x" :y="imageMenu.y" @close="imageMenu = null" />

    <input ref="fileInput" type="file" accept="image/*" multiple hidden @change="onPicked" />
    <input ref="cameraInput" type="file" accept="image/*" capture="environment" hidden @change="onPicked" />
  </div>
</template>

<script setup vapor lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, shallowReactive, useTemplateRef } from "vue";
import type { RouteLocationNormalized } from "vue-router";
import { resourcesApi } from "@/api/index.js";
import { getMemo, memoImageUrl, saveMemo } from "@/api/memo.ts";
import ImageMenu, { type ImageMenuItem } from "@/components/files/ImageMenu.vue";
import MemoImageViewer from "@/components/files/MemoImageViewer.vue";
import StatusMessage from "@/components/StatusMessage.vue";
import { useImageMenuTrigger } from "@/composables/useImageMenuTrigger.ts";
import { useI18n } from "@/i18n/index.ts";
import { notify } from "@/notify/index.ts";
import { router } from "@/router/index.ts";
import { getters, mutations, state } from "@/store/index.ts";
import { copyImage } from "@/utils/copyImage.ts";
import {
  MEMO_COLORS,
  memoColorValue,
  memoImageName,
  memoNameFromText,
  removeMemoImage,
  takeFreshMemo,
  usesMemoImage,
  type Memo,
} from "@/utils/memo.ts";
import { prepareMemoImage } from "@/utils/memoImage.ts";
import { renderMemo } from "@/utils/memoRender.ts";
import { createMemoSaver, type MemoSaveStatus } from "@/utils/memoSaver.ts";
import { getParentDir, joinPath, removeTrailingSlash } from "@/utils/url.js";

defineOptions({ name: "memoViewer", inheritAttrs: false });

/** The server takes 1 MB, and a character has up to 3 bytes */
const MAX_TEXT_LENGTH = 340000;

const { t } = useI18n();

// This view belongs to one memo, also while the next page is already loading
const isShare = getters.isShare();
const source = (isShare ? state.shareInfo?.hash : state.req.source) ?? "";
// Ends with a slash in shares
const path = removeTrailingSlash(state.req.path ?? "");
const fileName = state.req.name ?? "";
const permissions = getters.sourcePermissions();
const canEdit = !!permissions.modify || !!(isShare && state.shareInfo?.allowModify);
const isFresh = takeFreshMemo(source, path);

const loaded = ref(false);
const error = ref("");
const text = ref("");
const hidden = ref(false);
const color = ref("");
const revision = ref("");
const status = ref<MemoSaveStatus>("saved");
const editing = ref(false);
const colorsOpen = ref(false);
/** Images added while this is open: shown from memory, by name */
const addedImages = shallowReactive(new Map<string, string>());
const imageNames = ref<string[]>([]);

/** Name of the image that is shown alone */
const openImage = ref("");
const imageMenu = ref<{ name: string; x: number; y: number } | null>(null);

const input = useTemplateRef<HTMLTextAreaElement>("input");
const fileInput = useTemplateRef<HTMLInputElement>("fileInput");
const cameraInput = useTemplateRef<HTMLInputElement>("cameraInput");

let saver: ReturnType<typeof createMemoSaver> | null = null;
let removeGuard: (() => void) | null = null;
let leaving = false;
let unmounted = false;

const tint = computed(() => memoColorValue(color.value));
const html = computed(() => renderMemo(text.value, imageUrl));
const usedImages = computed(() => imageNames.value.filter((name) => usesMemoImage(text.value, name)));
const viewerImages = computed(() =>
  usedImages.value
    .map((name) => ({ name, src: imageUrl(name) }))
    .sort((a, b) => text.value.indexOf(a.name) - text.value.indexOf(b.name)));
const imageMenuItems = computed<ImageMenuItem[]>(() => {
  const name = imageMenu.value?.name;
  if (!name) return [];
  return [
    { id: "copy-image", icon: "content_copy", label: t("general.copy", { suffix: "" }), run: () => copy(name) },
    ...(canEdit
      ? [{ id: "delete-image", icon: "delete", label: t("general.delete", { suffix: "" }), run: () => askToDeleteImage(name) }]
      : []),
  ];
});
const statusText = computed(() => ({
  saved: t("general.saved", { suffix: "" }),
  dirty: "",
  saving: t("memo.saving"),
  error: t("memo.notSaved"),
  conflict: t("memo.notSaved"),
})[status.value]);

const tools = computed(() => [
  editing.value
    ? { id: "preview", icon: "check", label: t("general.preview", { suffix: "" }), run: stopEditing }
    : { id: "edit", icon: "edit", label: t("general.edit", { suffix: "" }), run: startEditing },
  { id: "image", icon: "image", label: t("memo.addImage"), run: () => fileInput.value?.click() },
  ...(getters.isMobile()
    ? [{ id: "camera", icon: "photo_camera", label: t("general.camera", { suffix: "" }), run: () => cameraInput.value?.click() }]
    : []),
  { id: "color", icon: "palette", label: t("memo.color"), pressed: colorsOpen.value, run: () => { colorsOpen.value = !colorsOpen.value; } },
  { id: "hide", icon: hidden.value ? "visibility_off" : "visibility", label: t("memo.hideText"), pressed: hidden.value, run: toggleHidden },
] as { id: string; icon: string; label: string; pressed?: boolean; run: () => void }[]);

function colorLabel(name: string): string {
  switch (name) {
    case "red": return t("colors.red");
    case "orange": return t("colors.orange");
    case "yellow": return t("colors.yellow");
    case "green": return t("colors.green");
    case "blue": return t("colors.blue");
    case "violet": return t("colors.violet");
    default: return t("general.none");
  }
}

function imageUrl(name: string): string {
  return addedImages.get(name) ?? memoImageUrl(source, path, name, revision.value);
}

function show(memo: Memo) {
  text.value = memo.text;
  hidden.value = memo.hidden;
  color.value = memo.color;
  revision.value = memo.revision;
  imageNames.value = [...new Set([...memo.assets.map((asset) => asset.name), ...addedImages.keys()])];
}

async function open() {
  try {
    const memo = await getMemo(source, path);
    if (unmounted) return;
    show(memo);
    saver = createMemoSaver({
      memo,
      send: (body, images) => saveMemo(source, path, body, images),
      load: () => getMemo(source, path),
      onStatus: (value, failure) => {
        status.value = value;
        if (value === "error" && failure instanceof Error) notify.showErrorToast(failure.message);
      },
    });
    loaded.value = true;
    if (canEdit && memo.text === "") startEditing();
  } catch (failure) {
    error.value = failure instanceof Error ? failure.message : String(failure);
  }
}

function changed() {
  saver?.update({ text: text.value, hidden: hidden.value, color: color.value });
}

function setColor(name: string) {
  color.value = name;
  colorsOpen.value = false;
  changed();
}

function toggleHidden() {
  hidden.value = !hidden.value;
  changed();
}

function startEditing() {
  editing.value = true;
  void nextTick().then(() => {
    const el = input.value;
    if (!el) return;
    el.focus();
    el.setSelectionRange(el.value.length, el.value.length);
  });
}

function stopEditing() {
  editing.value = false;
  void saver?.flush();
}

/** Name of the memo's image an element shows, "" for anything else */
function imageNameOf(target: Element): string {
  if (!(target instanceof HTMLImageElement)) return "";
  return viewerImages.value.find((image) => new URL(image.src, window.location.href).href === target.src)?.name ?? "";
}

const menuTrigger = useImageMenuTrigger((target, x, y) => {
  const name = imageNameOf(target);
  if (name) imageMenu.value = { name, x, y };
  return name !== "";
});

function onImageClick(name: string) {
  // Lifting the finger after a long press is no tap
  if (!imageMenu.value) openImage.value = name;
}

async function copy(name: string) {
  try {
    await copyImage(imageUrl(name));
    notify.showSuccessToast(t("buttons.copySuccess"));
  } catch (failure) {
    console.error("Could not copy image:", failure);
    notify.showErrorToast(t("buttons.copyFailed"));
  }
}

function askToDeleteImage(name: string) {
  mutations.showPrompt({
    name: "generic",
    props: {
      title: t("general.delete", { suffix: "" }),
      body: t("memo.deleteImage"),
      buttons: [
        { label: t("general.cancel", { suffix: "" }), action: () => mutations.closeTopPrompt() },
        {
          label: t("general.delete", { suffix: "" }),
          className: "button--red",
          action: () => {
            mutations.closeTopPrompt();
            deleteImage(name);
          },
        },
      ],
    },
  });
}

function deleteImage(name: string) {
  if (openImage.value === name) {
    const images = viewerImages.value;
    const position = images.findIndex((image) => image.name === name);
    openImage.value = (images[position + 1] ?? images[position - 1])?.name ?? "";
  }
  text.value = removeMemoImage(text.value, name);
  changed();
}

function onContentClick(event: MouseEvent) {
  if (imageMenu.value) return;
  const link = (event.target as Element).closest("a");
  if (link) {
    event.preventDefault();
    if (["http:", "https:", "mailto:", "tel:"].includes(link.protocol)) window.open(link.href, "_blank", "noopener,noreferrer");
    return;
  }
  const name = imageNameOf(event.target as Element);
  if (name) {
    openImage.value = name;
    return;
  }
  // Selecting text to copy it is no wish to edit
  if (canEdit && window.getSelection()?.isCollapsed !== false) startEditing();
}

function onKeydown(event: KeyboardEvent) {
  if (event.isComposing) return;
  if (event.key === "Escape") stopEditing();
  if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === "s") {
    event.preventDefault();
    void saver?.flush();
  }
}

/** Puts text at the cursor in a way the undo of the browser knows about */
function insertText(value: string) {
  const el = input.value;
  if (!el) return;
  el.focus();
  if (!document.execCommand("insertText", false, value)) {
    el.setRangeText(value, el.selectionStart, el.selectionEnd, "end");
    text.value = el.value;
    changed();
  }
}

async function addImages(files: File[]) {
  if (!editing.value) {
    startEditing();
    await nextTick();
  }
  for (const file of files) {
    try {
      const image = await prepareMemoImage(file);
      const name = memoImageName(image.type);
      if (!name) throw new Error(`unsupported image: ${image.type}`);
      if (unmounted) return;
      addedImages.set(name, URL.createObjectURL(image));
      imageNames.value = [...imageNames.value, name];
      saver?.addImage(name, image);
      const before = input.value?.value.slice(0, input.value.selectionStart) ?? "";
      // With an empty line before it, as it would otherwise belong to a list above it
      const gap = before.trim() === "" || before.endsWith("\n\n") ? "" : before.endsWith("\n") ? "\n" : "\n\n";
      insertText(`${gap}![](assets/${name})\n`);
    } catch (failure) {
      console.error("Could not add image:", failure);
      notify.showErrorToast(t("memo.imageFailed"));
    }
  }
}

const imagesOf = (list: FileList | null | undefined) =>
  Array.from(list ?? []).filter((file) => file.type.startsWith("image/"));

function onPaste(event: ClipboardEvent) {
  // Office apps offer a picture of the copied text as well
  if (event.clipboardData?.types.includes("text/plain")) return;
  const files = imagesOf(event.clipboardData?.files);
  if (files.length === 0) return;
  event.preventDefault();
  void addImages(files);
}

function onDrop(event: DragEvent) {
  const files = imagesOf(event.dataTransfer?.files);
  if (files.length === 0) return;
  event.preventDefault();
  void addImages(files);
}

function onPicked(event: Event) {
  const el = event.target as HTMLInputElement;
  const files = imagesOf(el.files);
  el.value = "";
  if (files.length > 0) void addImages(files);
}

function keepMine() {
  void saver?.keepMine();
}

function loadOther() {
  const memo = saver?.takeTheirs();
  if (memo) show(memo);
}

/** Names a new memo after its first line, or deletes it when nothing was written. */
async function finishFreshMemo() {
  const name = memoNameFromText(text.value);
  try {
    if (text.value.trim() === "") {
      if (!permissions.delete) return;
      await (isShare ? resourcesApi.bulkDeletePublic([{ path }]) : resourcesApi.bulkDelete([{ source, path }]));
    } else if (name !== "" && name !== fileName) {
      const to = joinPath(getParentDir(path), name);
      // The last argument picks another name when this one is taken
      if (isShare) await resourcesApi.moveCopyPublic(source, [{ from: path, to }], "move", false, true);
      else await resourcesApi.moveCopy([{ fromSource: source, from: path, toSource: source, to }], "move", false, true);
    }
  } catch (failure) {
    // It keeps the name it has
    console.error("Could not name the new memo:", failure);
  }
}

async function canLeave(to: RouteLocationNormalized): Promise<boolean> {
  if (openImage.value || imageMenu.value) {
    // The back button of a phone closes what is on top
    if (imageMenu.value) imageMenu.value = null;
    else openImage.value = "";
    return false;
  }
  if (leaving || !saver || !canEdit) return true;
  if (getters.currentPromptName() === "SaveBeforeExit") return false;
  if (!(await saver.flush())) {
    askBeforeLeaving(to.fullPath);
    return false;
  }
  leaving = true;
  if (isFresh) await finishFreshMemo();
  return true;
}

function askBeforeLeaving(target: string) {
  mutations.showPrompt({
    name: "SaveBeforeExit",
    pinned: true,
    confirm: () => {
      // Runs the same check again
      void nextTick().then(() => router.push(target));
    },
    discard: () => {
      leaving = true;
      void router.push(target);
    },
    cancel: () => {},
  });
}

function onVisibilityChange() {
  // Phones may end the page without another event
  if (document.visibilityState === "hidden") void saver?.flush();
}

function onBeforeUnload(event: BeforeUnloadEvent) {
  if (saver && !saver.isSaved()) event.preventDefault();
}

onMounted(() => {
  void open();
  removeGuard = router.beforeEach((to, from) => to.path === from.path || canLeave(to));
  document.addEventListener("visibilitychange", onVisibilityChange);
  window.addEventListener("beforeunload", onBeforeUnload);
});

onBeforeUnmount(() => {
  unmounted = true;
  menuTrigger.cancel();
  removeGuard?.();
  document.removeEventListener("visibilitychange", onVisibilityChange);
  window.removeEventListener("beforeunload", onBeforeUnload);
  saver?.dispose();
  for (const address of addedImages.values()) URL.revokeObjectURL(address);
});
</script>

<style scoped>
.memo-view {
  display: flex;
  flex-direction: column;
  box-sizing: border-box;
  height: 100%;
  background: var(--background);
}

.memo-view.tinted {
  background: color-mix(in srgb, var(--memo-color) 14%, var(--background));
}

.memo-toolbar,
.memo-colors {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  gap: var(--space-1);
  padding: var(--space-1) var(--space-3);
}

.memo-toolbar {
  border-bottom: 1px solid var(--divider);
}

.memo-tool {
  width: 2.75rem;
  height: 2.75rem;
}

.memo-tool i {
  font-size: var(--symbol-lg);
}

.memo-tool.active {
  background: var(--selectedBackground);
}

.memo-status {
  margin-left: auto;
  color: var(--textSecondary);
  font-size: var(--text-xs);
}

.memo-status.error,
.memo-status.conflict {
  color: var(--dangerText);
}

.memo-colors {
  gap: var(--space-3);
  padding: var(--space-3) var(--space-4);
}

.memo-color {
  width: 2rem;
  height: 2rem;
  padding: 0;
  border: 1px solid var(--inputBorder);
  border-radius: 50%;
  background: color-mix(in srgb, var(--swatch) 60%, var(--background));
  color: var(--textPrimary);
  cursor: pointer;
}

.memo-color i {
  font-size: var(--symbol-md);
}

.memo-conflict {
  flex-wrap: wrap;
  flex-shrink: 0;
  margin: var(--space-3) var(--space-4) 0;
}

.memo-input,
.memo-content {
  flex: 1;
  box-sizing: border-box;
  width: 100%;
  min-height: 0;
  max-width: 50rem;
  margin: 0 auto;
  padding: var(--space-4);
  overflow: auto;
  color: var(--textPrimary);
  font-size: var(--text-base);
  line-height: 1.6;
}

.memo-input {
  border: none;
  outline: none;
  background: transparent;
  font-family: inherit;
  resize: none;
}

.memo-content {
  overflow-wrap: anywhere;
}

.memo-content.editable {
  cursor: text;
}

.memo-content :deep(img) {
  max-width: 100%;
  height: auto;
  border-radius: var(--radius-md);
  cursor: zoom-in;
  -webkit-touch-callout: none;
}

.memo-content :deep(:first-child) {
  margin-top: 0;
}

.memo-content :deep(:is(h1, h2, h3, h4)) {
  margin: var(--space-4) 0 var(--space-2);
  font-size: var(--text-lg);
  font-weight: var(--weight-bold);
}

.memo-content :deep(h1) {
  font-size: var(--text-2xl);
}

.memo-content :deep(h2) {
  font-size: var(--text-xl);
}

.memo-content :deep(:is(p, ul, ol, blockquote, pre, table)) {
  margin: 0 0 var(--space-3);
}

.memo-content :deep(:is(ul, ol)) {
  padding-left: var(--space-6);
}

.memo-content :deep(a) {
  color: var(--primaryText);
}

.memo-content :deep(blockquote) {
  padding-left: var(--space-3);
  border-left: 3px solid var(--divider);
  color: var(--textSecondary);
}

.memo-content :deep(pre) {
  padding: var(--space-3);
  overflow-x: auto;
  border-radius: var(--radius-md);
  background: var(--surfaceSecondary);
}

.memo-content :deep(:is(th, td)) {
  padding: var(--space-1) var(--space-2);
  border: 1px solid var(--divider);
}

.memo-images {
  display: flex;
  flex-shrink: 0;
  gap: var(--space-2);
  padding: var(--space-3) var(--space-4) calc(var(--space-3) + var(--safe-area-bottom));
  overflow-x: auto;
  border-top: 1px solid var(--divider);
}

.memo-images img {
  width: 5rem;
  height: 5rem;
  cursor: zoom-in;
  -webkit-touch-callout: none;
  border-radius: var(--radius-md);
  object-fit: cover;
}

.memo-error {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: var(--space-3);
  margin: auto;
  padding: var(--space-4);
  color: var(--textSecondary);
  text-align: center;
}

.memo-error i {
  font-size: var(--symbol-2xl);
}
</style>
