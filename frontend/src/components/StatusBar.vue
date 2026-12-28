<template>
  <div id="status-bar" :style="moveWithSidebar" :class="{ 'active': showStatusBar }" @contextmenu.prevent.stop @touchstart.stop @touchend.stop>
    <div class="status-content" @contextmenu.prevent.stop @touchstart.stop @touchend.stop>
      <!-- Left side: selection/directory info and stats for the editor and markdown viewer -->
      <div class="status-info">
        <template v-if="isEditorOrMarkdownView">
          <span>{{ editorStatsText }}</span>
        </template>
        <template v-else>
          <span v-if="selectedCount > 0" class="button">{{ selectedCount }}</span>
          <span v-if="selectedCount > 0">{{ selectedItemsText }}</span>
          <span v-else>{{ directoryInfoText }}</span>
        </template>
      </div>
      <!-- Right side: Slider to control the listing size or the font size in editor -->
      <div class="status-controls">
        <div v-if="showGallerySizeSlider" class="gallery-size-control">
          <span class="size-label">{{ t("general.size") }}</span>
          <input
            v-model="gallerySize"
            type="range"
            id="gallery-size"
            name="gallery-size"
            min="1"
            max="9"
            @input="updateGallerySize"
            @change="commitGallerySize"
          />
        </div>
        <div v-if="currentView === 'editor'" class="gallery-size-control">
          <span class="size-label">{{ t("general.size") }}</span>
          <input
            v-model="editorFontSize"
            type="range"
            min="8"
            max="24"
            step="1"
          />
          <!-- i18n-ignore -->
          <span class="size-label">{{ editorFontSize }}px</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup vapor>
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { getters, mutations, state } from "@/store/index.ts";
import { getHumanReadableFilesize } from "@/utils/filesizes.js";

const { t } = useI18n();

const gallerySize = ref(state.user?.gallerySize);

const currentView = computed(() => getters.currentView());
const isEditorOrMarkdownView = computed(() => getters.isEditorOrMarkdownView());
const showStatusBar = computed(() => getters.showStatusBar());
const showGallerySizeSlider = computed(() => getters.showGallerySizeSlider());

const selectedCount = computed(() => {
  // keep the main listing selection when a item from a FileList owns state.selected
  return (state.selected.find((entry) => typeof entry !== 'number')?.heldSelected ?? state.selected).length;
});

const numDirs = computed(() => getters.reqNumDirs());
const numFiles = computed(() => getters.reqNumFiles());

const totalDirectorySize = computed(() => {
  if (!Array.isArray(state.req?.items)) return 0;
  return state.req.items.reduce((total, item) => total + (item.size || 0), 0);
});

// Calculate total size of selected items
const totalSelectedSize = computed(() => {
  if (selectedCount.value === 0) return 0;
  const reqItems = Array.isArray(state.req?.items) ? state.req.items : [];
  let total = 0;
  const selected = state.selected.find((entry) => typeof entry !== 'number')?.heldSelected ?? state.selected;
  for (const entry of selected) {
    const item = typeof entry === 'number' ? reqItems.at(entry) : entry;
    if (item?.size) {
      total += item.size;
    }
  }
  return total;
});

// Total size
const displayTotalSize = computed(() => {
  const size = selectedCount.value > 0 ? totalSelectedSize.value : totalDirectorySize.value;
  return getHumanReadableFilesize(size);
});

// i18n labels with compile-time checked keys
const itemsSelectedLabel = computed(() => {
  if (selectedCount.value === 1) {
    return t("general.selectionSingle");
  }
  return t("general.selectionMultiple");
});

const foldersLabel = computed(() => numDirs.value === 1
  ? t("general.folder")
  : t("general.folders"));

const filesLabel = computed(() => numFiles.value === 1
  ? t("general.file")
  : t("general.files"));

// Complete text with raw characters moved from template
const selectedItemsText = computed(() => `${itemsSelectedLabel.value} (${displayTotalSize.value})`);

const directoryInfoText = computed(() => {
  const dirs = numDirs.value;
  const files = numFiles.value;
  const sizeText = `(${displayTotalSize.value})`;

  if (dirs === 0 && files === 0) {
    return t('files.lonely');
  }
  const parts = [];
  if (dirs > 0) parts.push(`${dirs} ${foldersLabel.value}`);
  if (files > 0) parts.push(`${files} ${filesLabel.value}`);

  return `${parts.join(' | ')} ${sizeText}`;
});

const moveWithSidebar = computed(() => {
  if (getters.isStickySidebar() && getters.isSidebarVisible()) {
    return {
      left: "var(--sidebar-width)",
    };
  }
  return {};
});

const editorStatsText = computed(() => {
  const { lines, words, chars } = state.editor.stats;
  const parts = [];
  if (words !== null) parts.push(t('editor.stats.words', { count: words }));
  if (chars !== null) parts.push(t('editor.stats.chars', { count: chars }));
  if (lines !== null) parts.push(t('editor.stats.lines', { count: lines }));
  return parts.join(' | ');
});

const editorFontSize = computed({
  get: () => {
    return state.editor.fontSize;
  },
  set: (value) => {
    mutations.setEditorFontSize(value);
  },
});

function updateGallerySize(event) {
  const newValue = Number.parseInt(event.target.value, 10);
  gallerySize.value = newValue;
}

function commitGallerySize() {
  mutations.setGallerySize(gallerySize.value);
  // Automatically adjust view mode based on gallery size
  adjustViewMode();
}

function adjustViewMode() {
  const currentMode = getters.viewMode();
  let newMode = currentMode;
  const size = gallerySize.value;

  // Gallery/Icons family - switch based on size
  if (currentMode === "gallery" || currentMode === "icons") {
    if (size <= 4) {
      newMode = "icons";
    } else {
      newMode = "gallery";
    }
  }

  // List/Compact family - switch based on size
  if (currentMode === "list" || currentMode === "compact") {
    if (size <= 3) {
      newMode = "compact";
    } else {
      newMode = "list";
    }
  }

  // Only update if the mode actually changed
  if (newMode !== currentMode) {
    mutations.updateDisplayPreferences({ viewMode: newMode });
    void mutations.updateCurrentUser({ viewMode: newMode });
  }
}

// Ctrl + Mouse Wheel to adjust the slider sizes
function handleWheel(event) {
  if (!(event.ctrlKey || event.metaKey)) return;

  const delta = event.deltaY > 0 ? 1 : -1; // Scroll down increases, up decreases

  const advSearch = (state.route.path || "").startsWith("/tools/advancedSearch");
  if (currentView.value === "listingView" || advSearch) {
    event.preventDefault();
    const newSize = Math.min(9, Math.max(1, gallerySize.value - delta));
    if (newSize !== gallerySize.value) {
      gallerySize.value = newSize;
      mutations.setGallerySize(newSize);
      adjustViewMode();
    }
  } else if (currentView.value === 'editor') {
    event.preventDefault();
    const newSize = Math.min(24, Math.max(8, editorFontSize.value - delta));
    if (newSize !== editorFontSize.value) {
      editorFontSize.value = newSize;
    }
  }
}

onMounted(() => {
  window.addEventListener('wheel', handleWheel, { passive: false });
});

onBeforeUnmount(() => {
  window.removeEventListener('wheel', handleWheel);
});
</script>

<style scoped>
#status-bar {
  background-color: var(--panel-bg);
  backdrop-filter: var(--panel-blur);
  height: 2.5em;
  display: flex;
  align-items: center;
  position: fixed;
  bottom: -2.5em;
  left: 0;
  right: 0;
  z-index: 2;
  overflow: hidden;
  margin: 0;
  padding: 0;
  transition: bottom 0.5s ease, left 0.22s cubic-bezier(0.2, 0, 0, 1), width 0.22s cubic-bezier(0.2, 0, 0, 1);
  pointer-events: none;
  border-top: 1px solid var(--divider);
}

#status-bar.active {
  bottom: 0;
  pointer-events: auto;
}

.status-content {
  display: flex;
  align-items: center;
  justify-content: space-between;
  width: 100%;
  padding: 0 var(--space-4);
  height: 100%;
  font-size: var(--text-xs);
  gap: var(--space-3);
}

.status-info {
  display: flex;
  align-items: center;
  color: var(--textSecondary);
  font-weight: var(--weight-normal);
  gap: var(--space-1);
  min-width: 0;
  white-space: nowrap;
  overflow: hidden;
}

.button {
  padding: 0 var(--space-2);
  font-size: var(--text-xs);
  font-weight: var(--weight-normal);
  cursor: unset;
  border-radius: var(--radius-full);
  min-width: 1.5rem;
  min-height: 1.5rem;
}

.status-controls {
  display: flex;
  align-items: center;
  gap: var(--space-6);
}

.gallery-size-control {
  display: flex;
  align-items: center;
  gap: var(--space-2);
}

.size-label {
  color: var(--textSecondary);
  font-size: var(--text-xs);
  white-space: nowrap;
}

input[type="range"] {
  accent-color: var(--primaryColor);
  width: 8em;
}

/* Mobile styles */
@media (width <= 768px) {
  #status-bar {
    height: 3em;
    bottom: -3em;
    border-top: 1px solid var(--divider);
  }
  #status-bar.active {
    bottom: 0;
    pointer-events: auto;
  }
  .status-content {
    padding: 0 var(--space-3);
    gap: var(--space-3);
  }
  .status-controls {
    gap: var(--space-3);
  }
  input[type="range"] {
    width: 6em;
  }
  .status-info {
    min-width: 0;
    white-space: nowrap;
    overflow: hidden;
  }
}
</style>
