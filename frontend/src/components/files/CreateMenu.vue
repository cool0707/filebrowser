<template>
  <div v-if="visible" class="create-menu no-select" :class="{ open }">
    <transition name="create-fade">
      <div v-if="open" class="create-scrim" @click="open = false" @contextmenu.prevent="open = false"></div>
    </transition>
    <transition name="create-fade">
      <div v-if="open" id="create-menu-items" class="create-items">
        <button
          v-for="action in actions"
          :key="action.id"
          type="button"
          class="create-item"
          :data-action="action.id"
          @click="run(action)"
        >
          <i class="material-symbols">{{ action.icon }}</i>
          <span>{{ action.label }}</span>
        </button>
      </div>
    </transition>
    <button
      type="button"
      class="create-toggle"
      :aria-label="open ? t('general.close') : t('general.create')"
      :aria-expanded="open"
      aria-controls="create-menu-items"
      @click="open = !open"
    >
      <i class="material-symbols">add</i>
    </button>
  </div>

  <!-- Outside the menu, so they are still there when the picker returns -->
  <input ref="fileInput" type="file" multiple hidden @change="onPicked" />
  <input ref="folderInput" type="file" webkitdirectory multiple hidden @change="onPicked" />
  <input ref="cameraInput" type="file" accept="image/*" capture="environment" hidden @change="onPicked" />
  <input ref="videoInput" type="file" accept="video/*" capture="environment" hidden @change="onPicked" />
</template>

<script setup vapor lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, useTemplateRef, watch } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { resourcesApi } from "@/api/index.js";
import { notify } from "@/notify/index.ts";
import { getters, mutations, state } from "@/store/index.ts";
import { getClipboardFiles } from "@/utils/clipboardFiles.ts";
import { goToItemNotificationButton } from "@/utils/notificationActions.js";
import { createMemoIn } from "@/utils/createMemo.ts";
import { joinPath } from "@/utils/url.js";

interface CreateAction {
  id: string;
  icon: string;
  label: string;
  run: () => void | Promise<void>;
}

defineOptions({ name: "CreateMenu" });

const { t } = useI18n();
const open = ref(false);
const fileInput = useTemplateRef<HTMLInputElement>("fileInput");
const folderInput = useTemplateRef<HTMLInputElement>("folderInput");
const cameraInput = useTemplateRef<HTMLInputElement>("cameraInput");
const videoInput = useTemplateRef<HTMLInputElement>("videoInput");

const visible = computed(
  () =>
    getters.isMobile() &&
    getters.currentView() === "listingView" &&
    state.shareInfo?.shareType !== "upload" &&
    !getters.isLoading() &&
    !getters.showOverlay() &&
    !getters.isSelectionMode() &&
    !!getters.sourcePermissions().create,
);

// Top to bottom; the most used ones end up next to the thumb
const actions = computed<CreateAction[]>(() => [
  { id: "camera", icon: "photo_camera", label: t("general.camera"), run: () => cameraInput.value?.click() },
  { id: "video", icon: "videocam", label: t("general.video"), run: () => videoInput.value?.click() },
  { id: "clipboard", icon: "content_paste", label: t("prompts.saveClipboard"), run: saveClipboard },
  { id: "new-memo", icon: "sticky_note_2", label: t("memo.new"), run: () => createMemoIn(state.req.path || "/", state.req.source) },
  { id: "new-file", icon: "note_add", label: t("prompts.newFile"), run: () => mutations.showPrompt({ name: "newFile" }) },
  { id: "upload-folder", icon: "drive_folder_upload", label: t("prompts.uploadFolder"), run: () => folderInput.value?.click() },
  { id: "upload", icon: "upload_file", label: t("general.upload"), run: () => fileInput.value?.click() },
  { id: "new-folder", icon: "create_new_folder", label: t("general.newFolder"), run: () => mutations.showPrompt({ name: "newDir" }) },
]);

function run(action: CreateAction) {
  open.value = false;
  void action.run();
}

function onPicked(event: Event) {
  const input = event.target as HTMLInputElement;
  const files = Array.from(input.files ?? []);
  input.value = "";
  if (files.length === 0) return;
  mutations.showPrompt({
    name: "upload",
    props: { initialItems: files, targetPath: state.req.path },
  });
}

async function saveClipboard() {
  // The folder can change while the browser asks for permission
  const folder = state.req.path || "/";
  const isShare = getters.isShare();
  const source = isShare ? state.shareInfo?.hash : state.req.source;
  const files = await getClipboardFiles();
  try {
    for (const file of files) {
      const path = joinPath(folder, file.name);
      if (isShare) {
        await resourcesApi.postPublic(source, path, file);
      } else {
        await resourcesApi.post(source, path, file);
      }
      state.pendingHighlight = { path, source };
      notify.showSuccess(`${t("prompts.newFileSuccess")} ${file.name}`, {
        icon: "content_paste",
        buttons: [goToItemNotificationButton(t("buttons.goToItem"), source, path, isShare)],
      });
    }
  } catch (err) {
    // The API already reports the errors the server answers with, except a full quota
    const status = (err as { status?: number }).status;
    if (!status || status === 507) notify.showError(err);
  }
  if (files.length > 0) mutations.setReload(true);
}

function onKeydown(event: KeyboardEvent) {
  if (event.key !== "Escape" || !open.value) return;
  event.stopPropagation();
  open.value = false;
}

watch([visible, () => state.route?.path], () => {
  open.value = false;
});

onMounted(() => document.addEventListener("keydown", onKeydown, true));
onBeforeUnmount(() => document.removeEventListener("keydown", onKeydown, true));
</script>

<style scoped>
.create-menu {
  --create-bottom: calc(4em + var(--safe-area-bottom));
  --create-right: calc(1em + var(--safe-area-right));
  position: relative;
  z-index: 3;
}

.create-menu.open {
  z-index: 1001;
}

.create-scrim {
  position: fixed;
  inset: 0;
  background: var(--overlay);
}

.create-toggle {
  position: fixed;
  right: var(--create-right);
  bottom: var(--create-bottom);
  display: flex;
  align-items: center;
  justify-content: center;
  width: 3.75em;
  height: 3.75em;
  padding: 0;
  border: none;
  border-radius: 50%;
  background: var(--primaryColor);
  color: var(--onPrimary);
  box-shadow: var(--shadow-md);
  cursor: pointer;
  transition: border-radius var(--fab-transition);
}

.open .create-toggle {
  border-radius: 50%;
}

.create-toggle i {
  font-size: var(--symbol-xl);
  transition: rotate var(--fab-transition);
}

.create-item i {
  font-size: var(--symbol-lg);
  color: var(--primaryColor);
}

.open .create-toggle i {
  rotate: 45deg;
}

.create-items {
  position: fixed;
  right: var(--create-right);
  bottom: calc(var(--create-bottom) + 4.5em);
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: var(--space-2);
  max-width: calc(100vw - 2em);
  max-height: calc(100dvh - var(--create-bottom) - 5.5em);
  overflow-y: auto;
}

.create-item {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  gap: var(--space-3);
  min-height: 3.25em;
  padding: 0 var(--space-6);
  border: none;
  border-radius: var(--radius-full);
  background: var(--background);
  color: var(--textPrimary);
  font: inherit;
  font-weight: var(--weight-normal);
  cursor: pointer;
}

.create-fade-enter-active,
.create-fade-leave-active {
  transition: opacity 0.15s ease;
}

.create-fade-enter-from,
.create-fade-leave-to {
  opacity: 0;
}
</style>

<style>
/* Keep the last rows clear of the create button */
@media (width <= 768px) {
  .listing-items {
    padding-bottom: 8.5em !important;
  }
}
</style>
