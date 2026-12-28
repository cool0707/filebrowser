<template>
  <template v-if="active">
    <div
      class="split-divider"
      :class="{ resizing: isResizing }"
      @mousedown="startResize"
      @touchstart="startResize"
    ></div>
    <div class="split-preview-pane" :style="{ flexBasis: `${previewPercent}%` }">
      <Scrollbar ref="previewScrollWrapper" force-enabled class="split-preview-scrollbar">
        <MarkdownViewer
          :split-mode="true"
          :live-content="liveMarkdownContent"
          :scroll-target="previewScrollEl"
        />
      </Scrollbar>
    </div>
  </template>
  <FloatingActionButton
    v-if="showSplitViewToggle"
    icon="vertical_split"
    :label="splitViewActionLabel"
    @press="toggleSplitView"
  />
</template>

<script setup vapor lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, useTemplateRef, watch } from "vue";
import type { PropType } from "vue";
import type { Ace } from "ace-builds";
import i18n from "@/i18n/index.ts";
import { state, getters, mutations } from "@/store/index.ts";
import { createAsyncComponent } from "@/utils/asyncComponent.js";
import Scrollbar from "@/components/files/Scrollbar.vue";
import FloatingActionButton from "@/components/settings/FloatingActionButton.vue";
import { createScrollSyncGuard } from "@/utils/markdownScrollSync.ts";

const props = defineProps({
  editor: {
    type: Object as PropType<Ace.Editor | null>,
    default: null,
  },
  active: {
    type: Boolean,
    default: false,
  },
  resizeContainer: {
    type: Object as PropType<HTMLElement | null>,
    default: null,
  },
});

const emit = defineEmits({
  resize: (percent: number) => typeof percent === "number",
});

const MD_SPLIT_PERCENT_KEY = "mdSplitPercent";

const LIVE_CONTENT_INTERVAL_MS = 185; // Throttle preview updates to avoid performance issues

function loadPreviewPercent() {
  const stored = Number(sessionStorage.getItem(MD_SPLIT_PERCENT_KEY));
  return stored >= 20 && stored <= 80 ? stored : 50;
}

const MarkdownViewer = createAsyncComponent(() => import("@/views/files/MarkdownViewer.vue"));

const previewScrollWrapperRef = useTemplateRef("previewScrollWrapper");

const liveMarkdownContent = ref(""); // editor current buffer
const liveContentTimer = ref(null as ReturnType<typeof setTimeout> | null);
const liveContentLastFlush = ref(0); // the last flush, for throttling
const previewScrollEl = ref(null as HTMLElement | null); // DOM node MarkdownViewer should scroll in split mode
const scrollGuard = ref(createScrollSyncGuard());
const lastEditAt = ref(0); // used to ignore incoming scroll for a bit while typing
const previewPercent = ref(loadPreviewPercent()); // width of this pane, dragged via the divider; persisted across the session
const isResizing = ref(false);
const stopResize = ref(null as (() => void) | null);

const showSplitViewToggle = computed(() => getters.showSplitViewToggle());
const splitViewActionLabel = computed(() => getters.isSplitViewActive() ? i18n.global.t("editor.exitSplitView") : i18n.global.t("editor.splitView"));

function toggleSplitView() {
  const isExiting = state.editor.markdownSplitView;
  if (isExiting && state.editor.dirty && !exitSplitViewStaysInEditor()) {
    showSaveBeforeExitPrompt(() => mutations.toggleSplitView());
    return;
  }
  mutations.toggleSplitView();
}

function exitSplitViewStaysInEditor() {
  const hash = window.location.hash;
  switch (hash) {
    case '#edit': return true;
    case '#preview': return false;
  }
  return !!state.user.preferEditorForMarkdown;
}

function showSaveBeforeExitPrompt(onConfirmAction: { (): void; (): void; }) {
  mutations.showPrompt({
    name: "SaveBeforeExit",
    pinned: true,
    confirm: async () => {
      try {
        if (state.editor.saveHandler) {
          await state.editor.saveHandler();
        }
      } catch (_e) {
        return;
      }
      mutations.setEditorDirty(false);
      onConfirmAction();
    },
    discard: () => {
      mutations.setEditorDirty(false);
      onConfirmAction();
    },
    cancel: () => {
      // do nothing
    },
  });
}

function previewScrollWrapperEl(): HTMLElement | undefined {
  return previewScrollWrapperRef.value?.el ?? undefined;
}

function startResize(e: MouseEvent | TouchEvent) {
  e.preventDefault();
  isResizing.value = true;
  const container = props.resizeContainer;
  const prevUserSelect = document.body.style.userSelect;
  document.body.style.userSelect = "none";

  const clientXFrom = (event: MouseEvent | TouchEvent): number | null => {
    if ("touches" in event) {
      return event.touches[0]?.clientX ?? event.changedTouches[0]?.clientX ?? null;
    }
    return event.clientX;
  };

  const updatePercent = (clientX: number | null) => {
    if (!container || clientX === null) return;
    const rect = container.getBoundingClientRect();
    const previewPercent = ((rect.right - clientX) / rect.width) * 100;
    setPreviewPercent(Math.min(80, Math.max(20, previewPercent)));
  };
  const onMove = (moveEvent: MouseEvent) => updatePercent(clientXFrom(moveEvent));
  const onTouchMove = (moveEvent: TouchEvent) => {
    moveEvent.preventDefault();
    updatePercent(clientXFrom(moveEvent));
  };
  const onUp = () => {
    isResizing.value = false;
    document.body.style.userSelect = prevUserSelect;
    stopResize.value = null;
    window.removeEventListener("mousemove", onMove);
    window.removeEventListener("mouseup", onUp);
    window.removeEventListener("touchmove", onTouchMove);
    window.removeEventListener("touchend", onUp);
    window.removeEventListener("touchcancel", onUp);
  };
  stopResize.value = onUp;
  window.addEventListener("mousemove", onMove);
  window.addEventListener("mouseup", onUp);
  window.addEventListener("touchmove", onTouchMove, { passive: false });
  window.addEventListener("touchend", onUp);
  window.addEventListener("touchcancel", onUp);
}

function setPreviewPercent(percent: number) {
  previewPercent.value = percent;
  sessionStorage.setItem(MD_SPLIT_PERCENT_KEY, String(percent));
  emit("resize", 100 - percent);
}

function setLiveContent(value: string) {
  liveMarkdownContent.value = value;
}

function handleEditorChange() {
  lastEditAt.value = Date.now();
  if (props.active) {
    scheduleLiveContentUpdate();
  }
}

// Batches preview updates without re-parsing markdown on every single keystroke.
function scheduleLiveContentUpdate() {
  if (liveContentTimer.value) return;
  const elapsed = Date.now() - liveContentLastFlush.value;
  const delay = elapsed >= LIVE_CONTENT_INTERVAL_MS ? 0 : LIVE_CONTENT_INTERVAL_MS - elapsed;
  liveContentTimer.value = setTimeout(() => {
    liveContentTimer.value = null;
    liveContentLastFlush.value = Date.now();
    if (props.editor) {
      liveMarkdownContent.value = props.editor.getValue();
    }
  }, delay);
}

function syncScrollRatio() {
  if (!props.editor) return;
  const session = props.editor.session;
  const lineHeight = props.editor.renderer.lineHeight || 16;
  const screenRow = session.getScrollTop() / lineHeight;
  const { row } = session.screenToDocumentPosition(Math.floor(screenRow), 0);
  const maxRow = Math.max(0, session.getLength() - 1);
  const lastScreenRow = props.editor.renderer.getLastFullyVisibleRow();
  const { row: lastDocumentRow } = session.screenToDocumentPosition(lastScreenRow, 0);
  const atBottom = lastDocumentRow >= maxRow;
  mutations.setEditorScrollRatio(atBottom ? maxRow : row, 'editor');
}

// Called by the editor on every 'changeScrollTop' event
function handleEditorScroll() {
  scrollGuard.value.schedule(() => syncScrollRatio());
}

// Called by the editor when a remote scroll ratio needs to be applied. Ignored for a bit after
// typing unless force is set (used for the initial restore on mount)
function applyScrollRatio(row: number, force = false) {
  if (!props.editor) return;
  if (!force && Date.now() - lastEditAt.value < 500) return;
  const lineHeight = props.editor.renderer.lineHeight || 16;
  const maxRow = Math.max(0, props.editor.session.getLength() - 1);
  const session = props.editor.session;
  const screenRow = session.documentToScreenPosition(Math.floor(row), 0).row;
  const target = row >= maxRow ? Number.MAX_SAFE_INTEGER : screenRow * lineHeight;
  scrollGuard.value.applyRemote(() => session.setScrollTop(target));
}

watch(() => props.editor, (editor: Ace.Editor | null) => {
  if (props.active) {
    liveMarkdownContent.value = editor?.getValue() || "";
  }
});

watch(() => props.active, async (isActive: boolean) => {
  if (isActive) {
    emit("resize", 100 - previewPercent.value);
    liveMarkdownContent.value = props.editor?.getValue() || "";
  }
  await nextTick();
  previewScrollEl.value = isActive ? (previewScrollWrapperEl() || null) : null;
});

onMounted(async () => {
  if (props.active) {
    emit("resize", 100 - previewPercent.value);
    liveMarkdownContent.value = props.editor?.getValue() || "";
    await nextTick();
    previewScrollEl.value = previewScrollWrapperEl() || null;
  }
});

onBeforeUnmount(() => {
  if (scrollGuard.value.cancel()) {
    syncScrollRatio();
  }
  if (liveContentTimer.value) {
    clearTimeout(liveContentTimer.value);
    liveContentTimer.value = null;
  }
  stopResize.value?.();
});

defineExpose({ applyScrollRatio, handleEditorChange, handleEditorScroll, setLiveContent });
</script>

<style scoped>
.split-divider {
  flex: 0 0 5px;
  position: relative;
  cursor: col-resize;
  background-color: transparent;
}

.split-divider::before {
  content: "";
  position: absolute;
  left: 2px;
  top: 0;
  bottom: 0;
  width: 1px;
  background-color: var(--alt-background);
}

.split-divider:hover::before,
.split-divider.resizing::before {
  background-color: var(--primaryColor);
}

.split-preview-pane {
  flex: 0 0 auto;
  min-width: 0;
  height: 100%;
  position: relative;
  overflow: hidden;
}

.split-preview-scrollbar {
  height: 100%;
  width: 100%;
  overflow-y: auto;
  scrollbar-width: none;
}

.split-preview-scrollbar::-webkit-scrollbar {
  display: none;
  width: 0;
}
</style>
