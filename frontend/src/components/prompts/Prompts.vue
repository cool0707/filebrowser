<template>
   <Teleport to="body" v-for="prompt in prompts" :key="`prompt-${prompt.id}`">
    <div
      ref="promptWindow"
      class="floating-window"
      :class="{
        'is-dragging': isDragging(prompt.id),
        'is-resizing': resizingId === prompt.id,
        'prompt-behind': !isTopmost(prompt.id),
        'blocked': isBlocked(prompt),
        'prompt-open-flash': flashBorderIds[prompt.id],
        'editor-prompt': isEditorPrompt(prompt),
      }"
      @mousedown="makeTopPrompt(prompt.id)"
      @contextmenu="isBlocked(prompt) && $event.preventDefault()"
      :style="{
        transform: `translate(calc(-50% + ${(dragOffsets[prompt.id]?.x || 0)}px), calc(-50% + ${(dragOffsets[prompt.id]?.y || 0)}px))`,
        width: sizes[prompt.id]?.width ? `${sizes[prompt.id].width}px` : null,
        height: sizes[prompt.id]?.height ? `${sizes[prompt.id].height}px` : null,
        maxWidth: sizes[prompt.id]?.width ? 'none' : null,
        maxHeight: sizes[prompt.id]?.height ? 'none' : null,
        zIndex: 5 + prompts.indexOf(prompt),
      }"
      :aria-label="`${prompt.name}-prompt`"
    >
      <header
        class="prompt-taskbar"
        :class="{ 'is-dragging': isDragging(prompt.id), 'prompt-close-right': promptRightCloseButton }"
        @mousedown="onPointerDown($event, prompt.id, 'mouse')"
        @touchstart.passive="onPointerDown($event, prompt.id, 'touch')"
      >
        <button
          type="button"
          class="prompt-close"
          :aria-label="t('general.close')"
          :title="t('general.close')"
          :disabled="isBlocked(prompt)"
          @click.stop="closeTopPrompt(prompt.id)"
          @mousedown.stop
          @touchstart.stop
        >
          <i class="material-symbols">close</i>
        </button>
        <div class="prompt-taskbar-drag">
          <span class="prompt-title">{{ prompt?.props?.title || getDisplayTitle(prompt?.name) }}</span>
        </div>
        <svg
          class="prompt-resize-corner"
          :class="{ 'prompt-resize-corner-left': promptRightCloseButton }"
          width="24"
          height="24"
          viewBox="0 0 24 24"
          fill="none"
          xmlns="http://www.w3.org/2000/svg"
          @mousedown.stop="startResize($event, prompt.id, promptRightCloseButton ? 'top-left' : 'top-right')"
          @touchstart.stop="startResize($event, prompt.id, promptRightCloseButton ? 'top-left' : 'top-right')"
        >
          <template v-if="promptRightCloseButton">
            <line x1="12" y1="2" x2="2" y2="12" stroke="var(--divider)" stroke-width="2" stroke-linecap="round"/>
            <line x1="7" y1="2" x2="2" y2="7" stroke="var(--divider)" stroke-width="2" stroke-linecap="round"/>
          </template>
          <template v-else>
            <line x1="12" y1="2" x2="22" y2="12" stroke="var(--divider)" stroke-width="2" stroke-linecap="round"/>
            <line x1="17" y1="2" x2="22" y2="7" stroke="var(--divider)" stroke-width="2" stroke-linecap="round"/>
          </template>
        </svg>
      </header>
      <!-- Resize for prompts -->
      <div class="resize-handles">
        <div class="resize-handle resize-handle-top" @mousedown.stop="startResize($event, prompt.id, 'top')" @touchstart.stop="startResize($event, prompt.id, 'top')"></div>
        <div class="resize-handle resize-handle-bottom" @mousedown.stop="startResize($event, prompt.id, 'bottom')" @touchstart.stop="startResize($event, prompt.id, 'bottom')"></div>
        <div class="resize-handle resize-handle-left" @mousedown.stop="startResize($event, prompt.id, 'left')" @touchstart.stop="startResize($event, prompt.id, 'left')"></div>
        <div class="resize-handle resize-handle-right" @mousedown.stop="startResize($event, prompt.id, 'right')" @touchstart.stop="startResize($event, prompt.id, 'right')"></div>
        <div class="resize-handle resize-handle-top-left" @mousedown.stop="startResize($event, prompt.id, 'top-left')" @touchstart.stop="startResize($event, prompt.id, 'top-left')"></div>
        <div class="resize-handle resize-handle-top-right" @mousedown.stop="startResize($event, prompt.id, 'top-right')" @touchstart.stop="startResize($event, prompt.id, 'top-right')"></div>
        <div class="resize-handle resize-handle-bottom-left" @mousedown.stop="startResize($event, prompt.id, 'bottom-left')" @touchstart.stop="startResize($event, prompt.id, 'bottom-left')"></div>
        <div class="resize-handle resize-handle-bottom-right" @mousedown.stop="startResize($event, prompt.id, 'bottom-right')" @touchstart.stop="startResize($event, prompt.id, 'bottom-right')"></div>
      </div>
      <component
        :is="dialogs[capitalize(camelize(prompt.name))]"
        v-bind="getPromptProps(prompt)"
      />
    </div>
  </Teleport>
</template>

<script setup vapor>
import { camelize, capitalize, computed, onBeforeUnmount, onMounted, ref, useTemplateRef, watch } from "vue";
import { useI18n } from "@/i18n/index.ts";
import Help from "./Help.vue";
import Info from "./Info.vue";
import Delete from "./Delete.vue";
import Rename from "./Rename.vue";
import Download from "./Download.vue";
import MoveCopy from "./MoveCopy.vue";
import NewFile from "./NewFile.vue";
import NewDir from "./NewDir.vue";
import Replace from "./Replace.vue";
import ReplaceRename from "./ReplaceRename.vue";
import Share from "./Share.vue";
import Upload from "./Upload.vue";
import CreateApi from "./CreateApi.vue";
import ActionApi from "./ActionApi.vue";
import SidebarLinks from "./SidebarLinks.vue";
import IconPicker from "./IconPicker.vue";
import Sidebar from "../sidebar/Sidebar.vue";
import UserEdit from "./UserEdit.vue";
import GroupEdit from "./GroupEdit.vue";
import Totp from "./Totp.vue";
import RequirePasswordChange from "./RequirePasswordChange.vue";
import Access from "./Access.vue";
import Password from "./Password.vue";
import PlaybackQueue from "./PlaybackQueue.vue";
import VisualizerSettings from "./VisualizerSettings.vue";
import SlideshowOptions from "./SlideshowOptions.vue";
import EditorSettings from "./EditorSettings.vue";
import SharePicker from "./SharePicker.vue";
import PathPicker from "./PathPicker.vue";
import EntityPicker from "./EntityPicker.vue";
import SaveBeforeExit from "./SaveBeforeExit.vue";
import SaveShared from "./SaveShared.vue";
import ClipboardPaste from "./ClipboardPaste.vue";
import CopyPasteConfirm from "./CopyPasteConfirm.vue";
import CloseWithActiveUploads from "./CloseWithActiveUploads.vue";
import Generic from "./Generic.vue";
import ShareInfo from "./ShareInfo.vue";
import FileList from "./FileListing.vue";
import Archive from "./Archive.vue";
import Unarchive from "./Unarchive.vue";
import OfficeDebug from "./OfficeDebug.vue";
import ThreeJSControls from "./ThreeJSControls.vue";
import ActivityEventDetails from "./ActivityEventDetails.vue";
import AnalyticsDiagnostic from "./AnalyticsDiagnostic.vue";
import ConfigViewer from "./ConfigViewer.vue";
import ShadowRegressions from "./ShadowRegressions.vue";
import UserDefaults from "./UserDefaults.vue";
import ShareDefaults from "./ShareDefaults.vue";
import SidebarLinkDefaults from "./SidebarLinkDefaults.vue";
import ToolAccessDefaults from "./ToolAccessDefaults.vue";
import UserEditTools from "./UserEditTools.vue";
import UserEditPreferences from "./UserEditPreferences.vue";
import UserEditSidebarLinks from "./UserEditSidebarLinks.vue";
import Quota from "./Quota.vue";
import NewFileTemplate from "./NewFileTemplate.vue";
import DefaultViewPrefs from "./DefaultViewPrefs.vue";
import MediaConversionFormats from "./MediaConversionFormats.vue";
import MediaTranscodeSettings from "./MediaTranscodeSettings.vue";
import { state, getters, mutations } from "@/store/index.ts";
import { getObjectProperty, omitObjectProperty, setObjectProperty } from "@/utils/object.js";
import { isEditableTarget } from "@/utils/editableTarget.ts";

/** The dialogs by the name `mutations.showPrompt` gets, in PascalCase */
const dialogs = {
  UserEdit,
  GroupEdit,
  Info,
  Delete,
  Rename,
  Download,
  Move: MoveCopy,
  Copy: MoveCopy,
  Share,
  NewFile,
  NewDir,
  Help,
  Replace,
  ReplaceRename,
  Totp,
  RequirePasswordChange,
  Upload,
  Sidebar,
  CreateApi,
  ActionApi,
  SidebarLinks,
  IconPicker,
  Access,
  Password,
  PlaybackQueue,
  VisualizerSettings,
  SlideshowOptions,
  EditorSettings,
  PathPicker,
  EntityPicker,
  SharePicker,
  SaveBeforeExit,
  SaveShared,
  ClipboardPaste,
  CopyPasteConfirm,
  CloseWithActiveUploads,
  Generic,
  ShareInfo,
  FileList,
  Archive,
  Unarchive,
  OfficeDebug,
  ThreeJSControls,
  ActivityEventDetails,
  AnalyticsDiagnostic,
  ConfigViewer,
  ShadowRegressions,
  UserDefaults,
  SidebarLinkDefaults,
  ToolAccessDefaults,
  ShareDefaults,
  UserEditTools,
  UserEditPreferences,
  UserEditSidebarLinks,
  Quota,
  NewFileTemplate,
  DefaultViewPrefs,
  MediaConversionFormats,
  MediaTranscodeSettings,
};

const { t } = useI18n();
const promptWindowRef = useTemplateRef("promptWindow");

const dragOffsets = ref({});
const dragStarts = ref({});
const draggingIds = ref(new Set());
const touchIds = ref({});
const sizes = ref({});
const resizingId = ref(null);
const resizingEdge = ref(null);
const resizeStart = ref({
  width: 0,
  height: 0,
  offsetX: 0,
  offsetY: 0,
  clientX: 0,
  clientY: 0,
});
/** Prompt ids that should play the border highlight (cleared after animation). */
const flashBorderIds = ref({});
const flashBorderTimers = ref({});

const prompts = computed(() => {
  // Filter out ContextMenu - it's rendered separately in Layout.vue
  const p = (state.prompts || []).filter(prompt => prompt.name !== "ContextMenu" && prompt.name !== "OverflowMenu");
  return p;
});

const promptRightCloseButton = computed(() => !!state.user?.promptRightCloseButton);
const pinnedPromptExists = computed(() => prompts.value.some(p => p.pinned));

function triggerPromptBorderFlash(id) {
  const timer = getObjectProperty(flashBorderTimers.value, id);
  if (timer) {
    clearTimeout(timer);
  }
  flashBorderIds.value = setObjectProperty(flashBorderIds.value, id, true);
  flashBorderTimers.value = setObjectProperty(flashBorderTimers.value, id, setTimeout(() => {
    const next = omitObjectProperty(flashBorderIds.value, id);
    flashBorderIds.value = next;
    flashBorderTimers.value = omitObjectProperty(flashBorderTimers.value, id);
  }, 500));
}

function handleWindowResize() {
  const maxWidth = window.innerWidth * 0.9;
  const maxHeight = window.innerHeight * 0.9;

  for (const prompt of prompts.value) {
    const size = sizes.value[prompt.id];
    if (size) {
      if (size.width > maxWidth || size.height > maxHeight) {
        sizes.value[prompt.id] = {
          width: Math.min(size.width, maxWidth),
          height: Math.min(size.height, maxHeight),
        };
      }
    }

    const el = getPromptElement(prompt.id);
    if (el) {
      clampDragOffset(prompt.id, el);
    }
  }
}

function isTopmost(id) {
  const allPrompts = prompts.value;
  return allPrompts.at(-1)?.id === id;
}

function isDragging(id) {
  return draggingIds.value.has(id);
}

function isBlocked(prompt) {
  // If there is a pinned prompt and this prompt isn't it, it's blocked
  if (pinnedPromptExists.value && !prompt.pinned) return true;
  // If this prompt has any open child, also it's blocked (parent)
  if (prompts.value.some(p => p.parentId === prompt.id)) return true;
  return false;
}

function isEditorPrompt(prompt) {
  return prompt?.name === "analytics-diagnostic" || prompt?.name === "config-viewer" || prompt?.name === "shadow-regressions" || prompt?.name === "user-defaults" || prompt?.name === "sidebar-link-defaults" || prompt?.name === "tool-access-defaults" || prompt?.name === "share-defaults" || prompt?.name === "sidebarLinks" || prompt?.name === "sidebarlinks" || prompt?.name === "user-edit-preferences" || prompt?.name === "user-edit-tools" || prompt?.name === "user-edit-sidebar-links";
}

function ensureEditorPromptSize(id) {
  if (getObjectProperty(sizes.value, id)) {
    return;
  }
  const width = Math.min(720, Math.round(window.innerWidth * 0.9));
  const height = Math.min(Math.round(window.innerHeight * 0.65), Math.round(window.innerHeight * 0.8));
  sizes.value = setObjectProperty(sizes.value, id, { width, height });
}

function getPromptProps(prompt) {
  const rawProps = { ...(prompt.props || {}) };
  // Title is prompt chrome only (Prompts.vue header); must not fall through as a native tooltip.
  delete rawProps.title;
  const baseProps = {
    ...rawProps,
    promptId: prompt.id,
  };
  if (prompt.name === "move" || prompt.name === "copy") {
    return {
      ...baseProps,
      operation: prompt.name,
    };
  }
  return baseProps;
}

function makeTopPrompt(id) {
  if (getters.isMobile()) return; // Don't allow in mobile since we can lose the prompt easily.
  const prompt = prompts.value.find(p => p.id === id);
  if (!prompt) return;
  if (pinnedPromptExists.value && !prompt.pinned) return;
  const index = state.prompts.findIndex(p => p.id === id);
  if (index === -1) return;
  const pinnedCount = state.prompts.filter(p => p.pinned).length;
  const targetIndex = state.prompts.length - pinnedCount;
  if (index >= targetIndex) return;
  const [movedPrompt] = state.prompts.splice(index, 1);
  state.prompts.splice(targetIndex, 0, movedPrompt);
}

function getDisplayTitle(promptName) {
  // convert to lowercase
  // Explicit switch statement for compile-time safety with ESLint i18n validation
  switch (promptName.toLowerCase()) {
    case "entitypicker":
      return t("general.select");
    case "group-edit":
      return t("access.editGroup");
    case "user-edit":
      return t("settings.modifyOtherUser");
    case "delete":
      return t("prompts.deleteTitle");
    case "access":
      return t("access.rules");
    case "quota":
      return t("quotas.title");
    case "officedebug":
      return t("onlyoffice.debug");
    case "download":
      return t("general.downloadFiles");
    case "move":
      return t("general.move");

    case "copy":
      return t("general.copy");
    case "rename":
      return t("general.rename");
    case "share":
      return t("general.share");
    case "replace":
      return t("general.replace");
    case "info":
      return t("prompts.fileInfo");
    case "help":
      return t("general.help");
    case "analytics-diagnostic":
      return t("settings.analyticsView");
    case "config-viewer":
      return t("settings.configViewer");
    case "shadow-regressions":
      return t("media.shadowRegressionsView");
    case "user-defaults":
      return t("settings.userDefaults");
    case "sidebar-link-defaults":
      return t("sidebar.sidebarLinkDefaults");
    case "tool-access-defaults":
      return t("tools.toolAccessDefaults");
    case "share-defaults":
      return t("share.shareDefaults");
    case "user-edit-preferences":
      return t("settings.userEditPreferences");
    case "user-edit-tools":
      return t("settings.userEditTools");
    case "user-edit-sidebar-links":
      return t("settings.userEditSidebarLinks");
    case "upload":
      return t("general.upload");
    case "createapi":
      return t("api.createTitle");
    case "actionapi":
      return t("api.title");
    case "sidebarlinks":
      return t("sidebar.customizeLinks");
    case "password":
      return t("general.password");
    case "playbackqueue":
      return t("player.QueuePlayback");
    case "visualizersettings":
      return t("player.visualizer.settings");
    case "slideshowoptions":
      return t("slideshow.title");
    case "editorsettings":
      return t("editor.settings.title");
    case "pathpicker":
      return t("prompts.selectPath");
    case "savebeforeexit":
      return t("prompts.saveBeforeExit");
    case "save-shared":
      return t("prompts.saveShared");
    case "clipboardpaste":
      return t("prompts.saveClipboard");
    case "copypasteconfirm":
      return t("prompts.copyPasteConfirm");
    case "closewithactiveuploads":
      return t("prompts.closeWithActiveUploads");
    case "shareinfo":
      return t("share.shareInfo");
    case "totp":
      return t("otp.name");
    case "requirepasswordchange":
      return t("login.requirePasswordChangeTitle");
    case "useredit":
      return t("settings.modifyOtherUser");
    case "deleteuser":
      return t("prompts.deleteUserMessage");
    case "iconpicker":
      return t("sidebar.pickIcon");
    case "newfile":
      return t("prompts.newFile");
    case "newdir":
      return t("general.newFolder");
    case "replace-rename":
      return t("general.replace");
    case "archive":
      return t("prompts.archive");
    case "unarchive":
      return t("prompts.unarchive");
    case "threejscontrols":
      return t("threejs.controls");
    case "activityeventdetails":
      return t("general.details");
    case "new-file-template":
      return t("prompts.newFileTemplate")
    case "default-view-prefs":
      return t("profileSettings.defaultViewMode");
    default:
      console.error("[Prompts.vue] unknown prompt name", promptName);
      // Fallback for unknown prompt types
      return promptName;
  }
}

function closeTopPrompt(id) {
  mutations.closeTopPrompt(id);
}

function cleanupDragState(id) {
  dragOffsets.value = omitObjectProperty(dragOffsets.value, id);
  dragStarts.value = omitObjectProperty(dragStarts.value, id);
  touchIds.value = omitObjectProperty(touchIds.value, id);
  draggingIds.value.delete(id);
  sizes.value = omitObjectProperty(sizes.value, id);
}

/**
 * Escape closes the top prompt. Enter clicks the last `.card-actions` button (far right in DOM).
 * If that button is disabled, Enter does nothing. Skips when focus is in a text field / contenteditable.
 */
function onDocumentKeydown(event) {
  if (prompts.value.length === 0) {
    return;
  }
  // get last prompt by id
  const top = getters.currentPrompt();
  if (isBlocked(top)) {
    return;
  }

  if (event.key === 'Escape') {
    event.preventDefault();
    event.stopImmediatePropagation();
    closeTopPrompt(top.id);
    return;
  }

  if (event.key !== 'Enter' || event.repeat) {
    return;
  }
  if (event.ctrlKey || event.metaKey || event.altKey || event.shiftKey) {
    return;
  }
  if (event.defaultPrevented) {
    return;
  }
  // Prompts with their own Enter handling on the input (e.g. NewDir/NewFile
  // submit on keyup) would otherwise submit twice: once from this click
  // on keydown, once from the input's keyup. Let the input handle Enter.
  if (isEditableTarget(event.target)) {
    return;
  }

  const primary = findPrimaryActionButton(top.id);
  if (!primary) {
    return;
  }
  event.preventDefault();
  event.stopPropagation();
  primary.click();
}

function findPrimaryActionButton(promptId) {
  const root = getPromptElement(promptId);
  if (!root) {
    return null;
  }
  const buttons = Array.from(root.querySelectorAll('.card-actions button'));
  if (!buttons.length) {
    return null;
  }
  const last = buttons.at(-1);
  if (last.disabled) {
    return null;
  }
  return last;
}

function getPointerPos(e, type) {
  if (type === "touch") {
    const t = e.touches?.[0];
    return t ? { x: t.clientX, y: t.clientY } : null;
  }
  return { x: e.clientX, y: e.clientY };
}

function clampDragOffset(id, el) {
  if (!el || typeof el.getBoundingClientRect !== "function") return;

  const viewportW = window.innerWidth;
  const viewportH = window.innerHeight;
  const headerEl = el.querySelector?.(".prompt-taskbar");
  const headerHeight = headerEl ? headerEl.getBoundingClientRect().height : 40;
  const rect = el.getBoundingClientRect();
  const windowHeight = rect.height;
  const offset = getObjectProperty(dragOffsets.value, id) || { x: 0, y: 0 };
  const centerX = viewportW / 2 + offset.x;
  const centerY = viewportH / 2 + offset.y;

  const minCenterX = 0;
  const maxCenterX = viewportW;
  const minCenterY = windowHeight / 2;
  const maxCenterY = viewportH - headerHeight / 2;
  const clampedX = Math.max(minCenterX, Math.min(maxCenterX, centerX));
  const clampedY = Math.max(minCenterY, Math.min(maxCenterY, centerY));

  dragOffsets.value = setObjectProperty(dragOffsets.value, id, {
    x: clampedX - viewportW / 2,
    y: clampedY - viewportH / 2,
  });
}

function getPromptElement(id) {
  const windows = promptWindowRef.value;
  const prompt = prompts.value.find(p => p.id === id);
  if (!prompt) return null;
  const label = `${prompt.name}-prompt`;
  return Array.isArray(windows)
    ? windows.find(w => w?.getAttribute('aria-label') === label)
    : windows;
}

function onPointerDown(e, id, type) {
  makeTopPrompt(id);
  if (type === "mouse" && e.button !== 0) return;
  if (type === "touch") {
    const touchId = e.changedTouches?.[0]?.identifier;
    if (touchId !== undefined) {
      touchIds.value = setObjectProperty(touchIds.value, id, touchId);
    }
  }

  const pos = getPointerPos(e, type);
  if (!pos) return;

  let localDragOffsets = dragOffsets.value;
  const existingOffset = getObjectProperty(localDragOffsets, id);
  if (!existingOffset) {
    localDragOffsets = setObjectProperty(localDragOffsets, id, { x: 0, y: 0 });
    dragOffsets.value = localDragOffsets;
  }
  const offset = getObjectProperty(dragOffsets.value, id);
  dragStarts.value = setObjectProperty(dragStarts.value, id, {
    x: pos.x - offset.x,
    y: pos.y - offset.y,
  });
  draggingIds.value.add(id);

  const move = (moveEvent) => onPointerMove(moveEvent, id, type);
  const end = (endEvent) => onPointerEnd(endEvent, id, type, move, end);

  if (type === "mouse") {
    window.addEventListener("mousemove", move);
    window.addEventListener("mouseup", end);
  } else {
    window.addEventListener("touchmove", move, { passive: false });
    window.addEventListener("touchend", end, { passive: true });
    window.addEventListener("touchcancel", end, { passive: true });
  }
}

function onPointerMove(e, id, type) {
  const dragStart = getObjectProperty(dragStarts.value, id);
  if (!dragStart) return;
  let pos;
  if (type === "touch") {
    if (!e.touches) return;
    const t = Array.from(e.touches).find((touch) => touch.identifier === getObjectProperty(touchIds.value, id));
    if (!t) return;
    e.preventDefault();
    pos = { x: t.clientX, y: t.clientY };
  } else {
    pos = { x: e.clientX, y: e.clientY };
  }

  dragOffsets.value = setObjectProperty(dragOffsets.value, id, {
    x: pos.x - dragStart.x,
    y: pos.y - dragStart.y,
  });

  // Find the element for this prompt
  const windows = promptWindowRef.value;
  const el = Array.isArray(windows) ? windows.find(w => w?.getAttribute('aria-label') === `${prompts.value.find(p => p.id === id)?.name}-prompt`) : windows;
  if (el) clampDragOffset(id, el);
}

function onPointerEnd(_e, id, type, moveHandler, endHandler) {
  if (type === "touch") {
    touchIds.value = omitObjectProperty(touchIds.value, id);
    window.removeEventListener("touchmove", moveHandler);
    window.removeEventListener("touchend", endHandler);
    window.removeEventListener("touchcancel", endHandler);
  } else {
    window.removeEventListener("mousemove", moveHandler);
    window.removeEventListener("mouseup", endHandler);
  }
  dragStarts.value = omitObjectProperty(dragStarts.value, id);
  draggingIds.value.delete(id);
}

function startResize(e, id, edge) {
  const type = e.type === 'touchstart' ? 'touch' : 'mouse';
  const pos = getPointerPos(e, type);
  if (!pos) return;
  // Find the window
  const windows = promptWindowRef.value;
  const el = Array.isArray(windows)
    ? windows.find(w => w?.getAttribute('aria-label') === `${prompts.value.find(p => p.id === id)?.name}-prompt`)
    : windows;
  if (!el) return;
  // Capture current size (if not already fixed, set it)
  let localSizes = sizes.value;
  const existingSize = getObjectProperty(localSizes, id);
  if (!existingSize) {
    localSizes = setObjectProperty(localSizes, id, {
      width: el.offsetWidth,
      height: el.offsetHeight,
    });
    sizes.value = localSizes;
  }
  const currentSize = getObjectProperty(sizes.value, id);
  const dragOffset = getObjectProperty(dragOffsets.value, id) || { x: 0, y: 0 };
  // Initial values
  resizingId.value = id;
  resizingEdge.value = edge;
  resizeStart.value = {
    width: currentSize.width,
    height: currentSize.height,
    offsetX: dragOffset.x,
    offsetY: dragOffset.y,
    clientX: pos.x,
    clientY: pos.y,
  };

  const moveHandler = (moveEvent) => onResizeMove(moveEvent, type);
  const endHandler = (endEvent) => onResizeEnd(endEvent, type, moveHandler, endHandler);

  if (type === 'mouse') {
    window.addEventListener('mousemove', moveHandler);
    window.addEventListener('mouseup', endHandler);
  } else {
    window.addEventListener('touchmove', moveHandler, { passive: false });
    window.addEventListener('touchend', endHandler, { passive: true });
    window.addEventListener('touchcancel', endHandler, { passive: true });
  }
  e.preventDefault();
  e.stopPropagation();
}

function onResizeMove(e, type) {
  if (!resizingId.value) return;
  const pos = getPointerPos(e, type);
  if (!pos) return;
  if (type === 'touch') {
    e.preventDefault(); // prevent scrolling while resizing
  }

  const id = resizingId.value;
  const edge = resizingEdge.value;
  const start = resizeStart.value;

  const dx = pos.x - start.clientX;
  const dy = pos.y - start.clientY;

  let newWidth = start.width;
  let newHeight = start.height;
  let deltaOffsetX = 0;
  let deltaOffsetY = 0;

  const MIN_WIDTH = 200;
  const MIN_HEIGHT = 150;

  // Calculate new dimensions and the required offset change to keep opposite edges fixed
  // If not we'll have some weird behaviors when resizing.
  if (edge.includes('left')) {
    newWidth = Math.max(MIN_WIDTH, start.width - dx);
    deltaOffsetX = -(newWidth - start.width) / 2;   // right
  } else if (edge.includes('right')) {
    newWidth = Math.max(MIN_WIDTH, start.width + dx);
    deltaOffsetX = +(newWidth - start.width) / 2;   // left
  }
  if (edge.includes('top') && !edge.includes('left') && !edge.includes('right')) {
    // pure top edge, not part of a corner
    newHeight = Math.max(MIN_HEIGHT, start.height - dy);
    deltaOffsetY = -(newHeight - start.height) / 2; // bottom
  } else if (edge.includes('bottom') && !edge.includes('left') && !edge.includes('right')) {
    // pure bottom edge
    newHeight = Math.max(MIN_HEIGHT, start.height + dy);
    deltaOffsetY = +(newHeight - start.height) / 2; // top
  } else if (edge.includes('top-left')) {
    newWidth = Math.max(MIN_WIDTH, start.width - dx);
    newHeight = Math.max(MIN_HEIGHT, start.height - dy);
    deltaOffsetX = -(newWidth - start.width) / 2;
    deltaOffsetY = -(newHeight - start.height) / 2;
  } else if (edge.includes('top-right')) {
    newWidth = Math.max(MIN_WIDTH, start.width + dx);
    newHeight = Math.max(MIN_HEIGHT, start.height - dy);
    deltaOffsetX = +(newWidth - start.width) / 2;
    deltaOffsetY = -(newHeight - start.height) / 2;
  } else if (edge.includes('bottom-left')) {
    newWidth = Math.max(MIN_WIDTH, start.width - dx);
    newHeight = Math.max(MIN_HEIGHT, start.height + dy);
    deltaOffsetX = -(newWidth - start.width) / 2;
    deltaOffsetY = +(newHeight - start.height) / 2;
  } else if (edge.includes('bottom-right')) {
    newWidth = Math.max(MIN_WIDTH, start.width + dx);
    newHeight = Math.max(MIN_HEIGHT, start.height + dy);
    deltaOffsetX = +(newWidth - start.width) / 2;
    deltaOffsetY = +(newHeight - start.height) / 2;
  }
  // Update sizes
  sizes.value = setObjectProperty(sizes.value, id, { width: newWidth, height: newHeight });
  // Update drag
  dragOffsets.value = setObjectProperty(dragOffsets.value, id, {
    x: start.offsetX + deltaOffsetX,
    y: start.offsetY + deltaOffsetY,
  });
  // Clamp to viewport
  const windows = promptWindowRef.value;
  const el = Array.isArray(windows)
    ? windows.find(w => w?.getAttribute('aria-label') === `${prompts.value.find(p => p.id === id)?.name}-prompt`)
    : windows;
  if (el) clampDragOffset(id, el);
}

function onResizeEnd(_e, type, moveHandler, endHandler) {
  if (type === 'mouse') {
    window.removeEventListener('mousemove', moveHandler);
    window.removeEventListener('mouseup', endHandler);
  } else {
    window.removeEventListener('touchmove', moveHandler);
    window.removeEventListener('touchend', endHandler);
    window.removeEventListener('touchcancel', endHandler);
  }
  resizingId.value = null;
  resizingEdge.value = null;
  resizeStart.value = { width:0, height:0, offsetX:0, offsetY:0, clientX:0, clientY:0 };
}

watch(prompts, (newVal, oldVal) => {
  const prev = oldVal ?? [];
  const oldIds = new Set(prev.map((p) => p.id));
  const newIds = new Set(newVal.map((p) => p.id));
  for (const p of newVal) {
    if (!oldIds.has(p.id)) {
      triggerPromptBorderFlash(p.id);
      if (isEditorPrompt(p)) {
        ensureEditorPromptSize(p.id);
      }
    }
  }
  for (const id of oldIds) {
    if (!newIds.has(id)) {
      cleanupDragState(id);
    }
  }
}, { deep: true });

onMounted(() => {
  window.addEventListener('resize', handleWindowResize);
  // Bubble phase so prompt inputs (e.g. Rename) handle Enter before we trigger primary action
  window.addEventListener('keydown', onDocumentKeydown);
});

onBeforeUnmount(() => {
  window.removeEventListener('resize', handleWindowResize);
  window.removeEventListener('keydown', onDocumentKeydown);
  for (const tid of Object.values(flashBorderTimers.value)) { clearTimeout(tid); }
});
</script>

<style scoped>
/* Floating window base styles */
.floating-window {
  border-radius: var(--radius-lg);
  position: fixed;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  z-index: 6;
  max-width: 40em;
  width: 90%;
  max-height: 80vh;
  animation: .1s show forwards;
  display: flex !important;
  flex-direction: column;
  overflow: hidden;
  color: var(--textPrimary);
}

@keyframes show {
  from {
    opacity: 0;
  }
  to {
    opacity: 1;
  }
}

@keyframes prompt-border-flash {
  from {
    border-color: color-mix(in srgb, var(--primaryColor) 45%, var(--surfaceSecondary));
  }
  to {
    border-color: var(--surfaceSecondary);
  }
}

/* New prompt: soft border highlight (~0.5s); keep existing show fade */
.floating-window.prompt-open-flash {
  animation: show 0.20s forwards, prompt-border-flash 0.60s ease-out forwards;
}

.floating-window > :deep(.card-content) {
  position: relative;
  z-index: 1;
  padding: var(--space-4);
  padding-top: 4rem;
  padding-bottom: 4rem;
  margin-top: 1px;
  margin-bottom: 1px;
  flex: 1 1 auto;
  overflow: auto;
  min-height: 0;
  overscroll-behavior: contain;
}

/* No buttons variant - removes bottom padding */
.floating-window > :deep(.card-content.no-buttons) {
  padding-bottom: var(--space-4);
}

.floating-window > :deep(.card-content.prompt-panel) {
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.floating-window.editor-prompt:not([style*="height"]) {
  height: min(65vh, 80vh);
  min-height: 320px;
}

.floating-window > :deep(.card-actions) {
  position: absolute;
  z-index: 10;
  bottom: 0;
  left: 0;
  right: 0;
  display: flex;
  justify-content: flex-end;
  padding: var(--space-2) var(--space-4);
  height: auto;
  gap: var(--space-2);
  align-items: center;
  min-height: 3.25rem;
  box-sizing: border-box;
}

.floating-window :deep(.prompt-taskbar) {
  background-color: var(--panel-bg);
  backdrop-filter: var(--panel-blur);
}

.floating-window :deep(.card-actions) {
  background-color: var(--background);
  border-top: 1px solid var(--divider);
}

.floating-window.is-dragging {
  border-color: var(--primaryColor);
  user-select: none;
}

.floating-window.is-dragging > :deep(.card-content),
.floating-window.is-dragging > :deep(.card-actions) {
  pointer-events: none;
}

.floating-window.is-resizing {
  border-color: var(--primaryColor);
}

/* Block all interactions but allow move and resize */
.floating-window.blocked > :not(.prompt-taskbar, .resize-handles) {
  pointer-events: none;
}

.floating-window.blocked {
  cursor: not-allowed;
  user-select: none;
  opacity: 0.7;
  filter: brightness(0.90);
  transition: opacity 0.5s, filter 0.5s;
}

.prompt-close {
  position: relative;
  z-index: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 2em;
  height: 2em;
  padding: 0;
  border: none;
  border-radius: 50%;
  background: transparent;
  color: var(--textSecondary);
  cursor: pointer;
  transition: background 0.15s, filter 0.15s;
}

.prompt-close:disabled {
  cursor: not-allowed;
  opacity: 0.5;
}

.prompt-behind {
  filter: brightness(0.85);
  transition: filter 0.5s;
}

.prompt-taskbar {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  display: flex;
  align-items: center;
  cursor: grab;
  user-select: none;
  touch-action: none;
  transition: background 0.15s;
  background: var(--surfaceSecondary);
  height: 3em;
  z-index: 10;
  border-bottom: 1px solid var(--divider);
}

.prompt-taskbar:hover {
  background: color-mix(in srgb, var(--primaryColor) 12%, var(--alt-background));
}

.prompt-taskbar.is-dragging {
  cursor: grabbing;
  background: color-mix(in srgb, var(--primaryColor) 18%, var(--alt-background));
}

.prompt-close-right .prompt-close {
  order: 3;
}

.prompt-resize-corner {
  position: relative;
  z-index: 1;
  cursor: ne-resize;
  transition: opacity 0.2s ease;
  opacity: 0.5;
  flex-shrink: 0;
  margin-left: auto;
}

.prompt-close-right .prompt-resize-corner {
  order: -1;
  margin-left: 0;
  margin-right: auto;
}

.prompt-close:hover {
  background: var(--hoverOverlay);
  color: var(--textPrimary);
}

.prompt-close .material-symbols {
  font-size: var(--symbol-md);
}

.prompt-resize-corner-left {
  cursor: nw-resize;
}

.prompt-resize-corner:hover {
  opacity: 1;
}

.prompt-taskbar-drag {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: flex-start;
  pointer-events: none;
  padding: 0 var(--space-12);
}

/* Without a button on the left the title starts at the content. */

.prompt-close-right .prompt-taskbar-drag {
  padding-inline-start: var(--space-4);
}

.prompt-title {
  font-weight: var(--weight-bold);
  font-size: var(--text-lg);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  color: var(--textPrimary);
}

.resize-handles {
  position: absolute;
  inset: 0;
  pointer-events: none;
}

.resize-handle {
  position: absolute;
  pointer-events: auto;
  background: transparent;
  z-index: 20;
}

.resize-handle-top {
  top: -5px;
  left: 5px;
  right: 5px;
  height: 10px;
  cursor: n-resize;
}

.resize-handle-bottom {
  bottom: -5px;
  left: 5px;
  right: 5px;
  height: 10px;
  cursor: s-resize;
}

.resize-handle-left {
  left: -5px;
  top: 5px;
  bottom: 5px;
  width: 10px;
  cursor: w-resize;
}

.resize-handle-right {
  right: -5px;
  top: 5px;
  bottom: 5px;
  width: 10px;
  cursor: e-resize;
}

.resize-handle-top-left {
  top: -5px;
  left: -5px;
  width: 15px;
  height: 15px;
  cursor: nw-resize;
}

.resize-handle-top-right {
  top: -5px;
  right: -5px;
  width: 15px;
  height: 15px;
  cursor: ne-resize;
}

.resize-handle-bottom-left {
  bottom: -5px;
  left: -5px;
  width: 15px;
  height: 15px;
  cursor: sw-resize;
}

.resize-handle-bottom-right {
  bottom: -5px;
  right: -5px;
  width: 15px;
  height: 15px;
  cursor: se-resize;
}
</style>
