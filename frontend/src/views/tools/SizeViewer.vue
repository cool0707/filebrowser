<template>
  <div class="size-viewer">
    <div class="card size-viewer-config padding-normal">
      <div class="card-content">
        <PathPickerButton
          v-model:path="searchPath"
          v-model:source="selectedSource"
          aria-label="size-viewer-path"
          :show-files="false"
          :show-folders="true"
          :placeholder="t('sidebar.chooseSource')"
        />

        <h4>{{ t('fileSizeAnalyzer.largerThan') }}</h4>
        <input aria-label="Larger than size input" v-model.number="largerThanValue" type="number" min="0" placeholder="100" class="input" />

        <ToggleSwitch v-model="includeFoldersValue" :name="t('fileSizeAnalyzer.includeFolders')"
          :description="t('fileSizeAnalyzer.includeFoldersDescription')" aria-label="Include folders toggle" />

        <button
          type="button"
          aria-label="Analyze button"
          @click="fetchData"
          class="button"
          :disabled="loading"
        >
          <i v-if="loading" class="material-symbols spin">autorenew</i>
          <span v-else>{{ t('general.analyze') }}</span>
        </button>
      </div>
    </div>

    <div class="card size-viewer-results padding-normal">
      <div v-if="error" class="error-message">
        {{ error }}
      </div>

      <div v-if="results.length > 0">
        <div class="card-title">
          <h2>{{ t('general.results') }}</h2>
        </div>
        <div class="card-content">
          <div class="stats">
            <span>{{ t('fileSizeAnalyzer.totalFiles', { suffix: ': ' }) }}<strong>{{ results.length }}</strong></span>
            <span>{{ t('fileSizeAnalyzer.totalSize', { suffix: ': ' }) }}<strong>{{ humanSize(totalSize) }}</strong></span>
          </div>

          <div v-if="results.length < maxResults" class="success-message">
            <i class="material-symbols">check_circle</i>
            <div>
              <strong>{{ t('fileSizeAnalyzer.completeResults') }}</strong>
            </div>
          </div>
          <div v-else class="warning-message">
            <i class="material-symbols">warning</i>
            <div>
              <strong>{{ t('fileSizeAnalyzer.incompleteResults') }}</strong> {{ t('messages.incompleteResultsDetails', { max: maxResults }) }}
            </div>
          </div>

          <div class="treemap" :class="{ 'has-expanded': expandedItem !== null }">
            <!-- Overlay that blocks interaction with other items when one is expanded -->
            <div v-if="expandedItem !== null" class="treemap-overlay"
              @click="collapseExpanded"
              @contextmenu.prevent="handleOverlayRightClick">
            </div>

            <div v-for="(rect, index) in treemapRects" :key="index">
              <!-- Invisible hit area at original position - handles mouse events -->
              <div :aria-label="getDisplayPath(rect.item.path)" :class="['treemap-hit-area', { 'active': expandedItem === rect.item }]" :style="getRectStyle(rect)"
                @click="handleItemClick(rect.item)"
                @contextmenu.prevent="onRightClick($event, rect.item)"
                @touchstart="onTouchStart($event, rect.item)"
                @touchend="onTouchEnd"
                @touchmove="onTouchMove"
                @mouseenter="onItemHover($event, rect.item)"
                @mousemove="onItemMouseMove($event)"
                @mouseleave="onItemLeave">
              </div>

              <!-- Visual item - moves to center when expanded -->
              <div :class="['treemap-item', getTypeClass(rect.item.type), {
                'small-item': isSmallItem(rect.item),
                'expanded': expandedItem === rect.item,
                'dimmed': expandedItem !== null && expandedItem !== rect.item
              }]" :style="getRectStyle(rect)"
                @contextmenu.prevent>
                <div class="item-content" v-if="!isSmallItem(rect.item)">
                  <div class="item-name">{{ getDisplayPath(rect.item.path) }}</div>
                  <div class="item-size">{{ humanSize(rect.item.size) }}</div>
                  <div class="item-percentage">{{ t('fileSizeAnalyzer.percentageOfResults', { percentage: getPercentage(rect.item.size) }) }}</div>
                </div>
                <!-- Expanded content - shows when clicked (sticky) -->
                <div class="item-expanded" v-if="expandedItem === rect.item"
                  @contextmenu.prevent="onRightClick($event, rect.item)">
                  <div class="expanded-field">
                    <span class="field-label">{{ t('general.name', { suffix: ':' }) }}</span>
                    <span class="field-value">{{ getDisplayPath(rect.item.path) }}</span>
                  </div>
                  <div class="expanded-field">
                    <span class="field-label">{{ t('general.path', { suffix: ':' }) }}</span>
                    <span class="field-value">{{ getFullPath(rect.item.path) }}</span>
                  </div>
                  <div class="expanded-field">
                    <span class="field-label">{{ t('general.size', { suffix: ':' }) }}</span>
                    <span class="field-value">{{ humanSize(rect.item.size) }}</span>
                  </div>
                  <div class="expanded-field">
                    <span class="field-label">{{ t('general.type', { suffix: ':' }) }}</span>
                    <span class="field-value">{{ getTypeLabel(rect.item.type) }}</span>
                  </div>
                  <div class="expanded-field">
                    <span class="field-label">{{ t('fileSizeAnalyzer.relativePercentage', { suffix: ':' }) }}</span>
                    <span class="field-value">{{ t('general.percentage', { percentage: getPercentage(rect.item.size) }) }}</span>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <h4>{{ t('general.types') }}</h4>
          <div class="legend">
            <div class="legend-item">
              <span class="legend-color type-video"></span>
              <span>{{ t('fileTypes.video') }}</span>
            </div>
            <div class="legend-item">
              <span class="legend-color type-image"></span>
              <span>{{ t('fileTypes.image') }}</span>
            </div>
            <div class="legend-item">
              <span class="legend-color type-audio"></span>
              <span>{{ t('fileTypes.audio') }}</span>
            </div>
            <div class="legend-item">
              <span class="legend-color type-archive"></span>
              <span>{{ t('fileTypes.archive') }}</span>
            </div>
            <div class="legend-item">
              <span class="legend-color type-document"></span>
              <span>{{ t('fileTypes.document') }}</span>
            </div>
            <div class="legend-item">
              <span class="legend-color type-binary"></span>
              <span>{{ t('fileTypes.binary') }}</span>
            </div>
            <div v-if="includeFoldersValue" class="legend-item">
              <span class="legend-color type-directory"></span>
              <span>{{ t('general.folder') }}</span>
            </div>
            <div class="legend-item">
              <span class="legend-color type-other"></span>
              <span>{{ t('fileTypes.other') }}</span>
            </div>
          </div>
        </div>
      </div>

      <EmptyState v-else-if="!loading" icon="analytics" :text="t('fileSizeAnalyzer.emptyState')" />
    </div>
  </div>
</template>

<script setup vapor>
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from "vue";
import { useRoute } from "vue-router";
import { useI18n } from "@/i18n/index.ts";
import { toolsApi } from "@/api/index.js";
import { state, mutations } from "@/store/index.ts";
import {
  hideInteractiveTooltip,
  showHoverTooltip,
} from "@/utils/tooltipHelp.js";
import { getHumanReadableFilesize } from "@/utils/filesizes.js";
import { getTypeInfo } from "@/utils/mimetype.js";
import { globalVars } from "@/utils/constants.ts";
import ToggleSwitch from "@/components/settings/ToggleSwitch.vue";
import PathPickerButton from "@/components/files/PathPickerButton.vue";
import EmptyState from "@/components/EmptyState.vue";
import { replaceQuery } from "@/utils/url.js";

const props = defineProps({
  path: {
    type: String,
    default: "/",
  },
  source: {
    type: String,
    default: "",
  },
  largerThan: {
    type: Number,
    default: 100,
  },
  includeFolders: {
    type: Boolean,
    default: false,
  },
});

const { t } = useI18n();
const route = useRoute();

const searchPath = ref("/");
const selectedSource = ref("");
const largerThanValue = ref(100);
const includeFoldersValue = ref(false);
const loading = ref(false);
const error = ref(null);
const results = ref([]);
const isInitializing = ref(true);
const expandedItem = ref(null);
const touchHoldTimer = ref(null);
const tooltipHoverTimer = ref(null);
const tooltipMouseX = ref(0);
const tooltipMouseY = ref(0);
const maxResults = ref(200);

const sortedResults = computed(() => {
  // Sort by size descending for better treemap layout
  return [...results.value].sort((a, b) => b.size - a.size);
});

const totalSize = computed(() => results.value.reduce((sum, item) => sum + item.size, 0));

const treemapRects = computed(() => {
  if (sortedResults.value.length === 0) return [];
  // Calculate treemap layout
  const width = 1000; // Base width
  const height = 600; // Base height
  return squarify(sortedResults.value, { x: 0, y: 0, width, height });
});

async function fetchData() {
  loading.value = true;
  error.value = null;

  try {
    let query = `type:largerThan=${largerThanValue.value}`;
    if (!includeFoldersValue.value) {
      query += " type:file";
    }
    results.value = await toolsApi.search(
      searchPath.value,
      selectedSource.value,
      query,
      true // largest=true
    );
  } catch (err) {
    error.value = err.message || "Failed to fetch data";
    results.value = [];
  } finally {
    loading.value = false;
  }
}

function initializeFromQuery() {
  // Priority: URL query params > props > defaults
  const query = route.query;

  // Initialize searchPath: query > prop > default
  if (query.path !== undefined && query.path !== null) {
    searchPath.value = String(query.path);
  } else if (props.path) {
    searchPath.value = props.path;
  }

  // Initialize selectedSource: query > prop > default
  if (query.source !== undefined && query.source !== null) {
    selectedSource.value = String(query.source);
  } else if (props.source) {
    selectedSource.value = props.source;
  }

  // Initialize largerThanValue: query > prop > default
  if (query.largerThan !== undefined && query.largerThan !== null) {
    const parsed = Number.parseInt(query.largerThan, 10);
    if (!Number.isNaN(parsed)) {
      largerThanValue.value = parsed;
    }
  } else if (props.largerThan !== undefined) {
    largerThanValue.value = props.largerThan;
  }

  // Initialize includeFoldersValue: query > prop > default
  if (query.includeFolders !== undefined && query.includeFolders !== null) {
    const value = String(query.includeFolders);
    includeFoldersValue.value = value === 'true' || value === '1';
  } else if (props.includeFolders !== undefined) {
    includeFoldersValue.value = props.includeFolders;
  }
}

async function updateUrl() {
  if (!route.path.startsWith('/tools/sizeViewer')) return;
  // Use nextTick to avoid triggering updates during component lifecycle
  await nextTick();
  // Update URL query parameters to reflect current state
  // This ensures refreshing the page will restore the same configuration
  const query = {};

  // Include path if it's not the default "/"
  if (searchPath.value && searchPath.value !== "/") {
    query.path = searchPath.value;
  }

  // Include source if set
  if (selectedSource.value) {
    query.source = selectedSource.value;
  }

  // Include largerThan if not the default value of 100
  if (largerThanValue.value !== 100) {
    query.largerThan = String(largerThanValue.value);
  }

  // Include includeFolders if true
  if (includeFoldersValue.value) {
    query.includeFolders = 'true';
  }

  replaceQuery(query);
}

function isSmallItem(item) {
  // Calculate if item is too small to display text
  const percentage = (item.size / totalSize.value) * 100;
  // Items smaller than 1.5% of total are considered small
  return percentage < 1.5;
}

function squarify(items, container) {
  if (items.length === 0) return [];

  const rects = [];
  const totalValue = items.reduce((sum, item) => sum + item.size, 0);

  // Normalize sizes
  const normalized = items.map(item => ({
    item,
    value: (item.size / totalValue) * container.width * container.height
  }));

  squarifyRecursive(normalized, [], container, rects);
  return rects;
}

function squarifyRecursive(items, row, container, rects) {
  if (items.length === 0) {
    layoutRow(row, container, rects);
    return;
  }

  const item = items[0];
  const newRow = [...row, item];
  const remainingItems = items.slice(1);

  if (row.length === 0 || worst(newRow, container) <= worst(row, container)) {
    squarifyRecursive(remainingItems, newRow, container, rects);
  } else {
    layoutRow(row, container, rects);
    const newContainer = cutArea(row, container);
    squarifyRecursive(items, [], newContainer, rects);
  }
}

function worst(row, container) {
  if (row.length === 0) return Number.POSITIVE_INFINITY;

  const total = row.reduce((sum, item) => sum + item.value, 0);
  const min = Math.min(...row.map(item => item.value));
  const max = Math.max(...row.map(item => item.value));
  const w = Math.min(container.width, container.height);

  return Math.max(
    (w * w * max) / (total * total),
    (total * total) / (w * w * min)
  );
}

function layoutRow(row, container, rects) {
  const total = row.reduce((sum, item) => sum + item.value, 0);
  const width = container.width;
  const height = container.height;

  if (width >= height) {
    // Horizontal layout
    const rowWidth = total / height;
    let y = container.y;

    for (const item of row) {
      const itemHeight = item.value / rowWidth;
      rects.push({
        item: item.item,
        x: container.x,
        y: y,
        width: rowWidth,
        height: itemHeight
      });
      y += itemHeight;
    }
  } else {
    // Vertical layout
    const rowHeight = total / width;
    let x = container.x;

    for (const item of row) {
      const itemWidth = item.value / rowHeight;
      rects.push({
        item: item.item,
        x: x,
        y: container.y,
        width: itemWidth,
        height: rowHeight
      });
      x += itemWidth;
    }
  }
}

function cutArea(row, container) {
  const total = row.reduce((sum, item) => sum + item.value, 0);
  const width = container.width;
  const height = container.height;

  if (width >= height) {
    const rowWidth = total / height;
    return {
      x: container.x + rowWidth,
      y: container.y,
      width: width - rowWidth,
      height: height
    };
  } else {
    const rowHeight = total / width;
    return {
      x: container.x,
      y: container.y + rowHeight,
      width: width,
      height: height - rowHeight
    };
  }
}

function getRectStyle(rect) {
  return {
    position: 'absolute',
    left: `${(rect.x / 1000) * 100}%`,
    top: `${(rect.y / 600) * 100}%`,
    width: `${(rect.width / 1000) * 100}%`,
    height: `${(rect.height / 600) * 100}%`,
  };
}

function getTypeClass(type) {
  const typeInfo = getTypeInfo(type);
  const simpleType = typeInfo.simpleType;

  // Map simple types to CSS classes
  switch (simpleType) {
    case "directory":
      return "type-directory";
    case "video":
      return "type-video";
    case "image":
      return "type-image";
    case "audio":
      return "type-audio";
    case "archive":
      return "type-archive";
    case "pdf":
    case "document":
    case "text":
      return "type-document";
    case "binary":
      return "type-binary";
    default:
      return "type-other";
  }
}

function getDisplayPath(path) {
  // Show just the filename/directory name for cleaner display
  const parts = path.split("/").filter(p => p);
  return parts.at(-1) || path;
}

function humanSize(size) {
  return getHumanReadableFilesize(size);
}

function getFullPath(itemPath) {
  // Combine searchPath with the item's relative path
  let basePath = searchPath.value || "/";

  // Ensure basePath ends with / if it's not root
  if (basePath !== "/" && !basePath.endsWith("/")) {
    basePath = `${basePath}/`;
  }

  // Remove leading slash from itemPath if present (it's relative)
  const relativePath = itemPath.startsWith("/") ? itemPath.slice(1) : itemPath;

  // Combine paths
  let fullPath = basePath === "/" ? `/${relativePath}` : `${basePath}${relativePath}`;

  // Normalize: remove double slashes and ensure it starts with /
  fullPath = fullPath.replace(/\/+/g, "/");
  if (!fullPath.startsWith("/")) {
    fullPath = `/${fullPath}`;
  }

  return fullPath;
}

function handleItemClick(item) {
  // Toggle expanded view - sticky until clicked again
  if (expandedItem.value === item) {
    expandedItem.value = null;
  } else {
    expandedItem.value = item;
  }
}

function collapseExpanded() {
  // Collapse the currently expanded item
  expandedItem.value = null;
}

function handleOverlayRightClick(event) {
  // Prevent context menu on overlay and collapse
  if (event?.preventDefault) {
    event.preventDefault();
  }
  collapseExpanded();
}

function onRightClick(event, item) {
  if (event?.preventDefault) {
    event.preventDefault();
  }

  // Expand the item (sticky)
  expandedItem.value = item;

  // Build selected item object similar to ListingItem.vue
  const fullPath = getFullPath(item.path);
  const selectedItem = {
    name: getDisplayPath(item.path),
    isDir: item.type === "directory",
    source: selectedSource.value,
    type: item.type,
    size: item.size,
    modified: item.modified,
    created: item.created,
    path: fullPath,
    url: fullPath,
    index: 0,
  };

  mutations.resetSelected();
  mutations.addSelected(selectedItem);

  mutations.showPrompt({
    name: "ContextMenu",
    props: {
      posX: event.clientX,
      posY: event.clientY,
      showLimitedOptions: true,
    },
  });
}

function onTouchStart(event, item) {
  // Start timer for long press (500ms)
  touchHoldTimer.value = setTimeout(() => {
    // Simulate right-click behavior on long press
    const touch = event.touches[0];
    const syntheticEvent = {
      clientX: touch.clientX,
      clientY: touch.clientY,
      preventDefault: () => {}, // too late to cancel the original touchstart
    };
    onRightClick(syntheticEvent, item);
    touchHoldTimer.value = null;
  }, 500);
}

function onTouchEnd() {
  // Cancel timer if touch ends before long press
  if (touchHoldTimer.value) {
    clearTimeout(touchHoldTimer.value);
    touchHoldTimer.value = null;
  }
}

function onTouchMove() {
  // Cancel timer if touch moves (user is scrolling)
  if (touchHoldTimer.value) {
    clearTimeout(touchHoldTimer.value);
    touchHoldTimer.value = null;
  }
}

function getPercentage(size) {
  if (totalSize.value === 0) return 0;
  const percentage = (size / totalSize.value) * 100;
  // Round to 1 decimal place, but show as integer if whole number
  return percentage < 0.1 ? percentage.toFixed(2) : percentage.toFixed(1).replace(/\.0$/, '');
}

function getTypeLabel(type) {
  const typeInfo = getTypeInfo(type);
  const simpleType = typeInfo.simpleType;
  switch (simpleType) {
    case "directory": return t('general.folder');
    case "video": return t('fileTypes.video');
    case "image": return t('fileTypes.image');
    case "audio": return t('fileTypes.audio');
    case "archive": return t('fileTypes.archive');
    case "pdf": return t('fileTypes.document');
    case "document": return t('fileTypes.document');
    case "text": return t('fileTypes.document');
    case "binary": return t('fileTypes.binary');
    case "font": return t('fileTypes.other');
    default: return t('fileTypes.other');
  }
}

function onItemHover(event, item) {
  tooltipMouseX.value = event.clientX;
  tooltipMouseY.value = event.clientY;

  tooltipHoverTimer.value = setTimeout(() => {
    const displayPath = getDisplayPath(item.path);
    const size = humanSize(item.size);
    const tooltipContent = `${displayPath} (${size})`;
    showHoverTooltip(tooltipContent, {
      clientX: tooltipMouseX.value,
      clientY: tooltipMouseY.value,
    });
    tooltipHoverTimer.value = null;
  }, 500);
}

function onItemMouseMove(event) {
  tooltipMouseX.value = event.clientX;
  tooltipMouseY.value = event.clientY;
}

function onItemLeave() {
  if (tooltipHoverTimer.value) {
    clearTimeout(tooltipHoverTimer.value);
    tooltipHoverTimer.value = null;
  }
  hideInteractiveTooltip();
}

watch(searchPath, () => {
  if (!isInitializing.value) {
    void updateUrl();
  }
});

watch(selectedSource, () => {
  if (!isInitializing.value) {
    void updateUrl();
  }
});

watch(largerThanValue, () => {
  if (!isInitializing.value) {
    void updateUrl();
  }
});

watch(includeFoldersValue, () => {
  if (!isInitializing.value) {
    void updateUrl();
  }
});

// Watch route query params in case URL changes externally
watch(() => route.query, () => {
  if (!isInitializing.value) {
    initializeFromQuery();
  }
});

onMounted(() => {
  document.title = `${globalVars.name} - ${t('tools.title')} - ${t('fileSizeAnalyzer.title')}`;
  initializeFromQuery();
  // Set default source if not provided via props or query
  if (!selectedSource.value) {
    if (state.sources.current) {
      selectedSource.value = state.sources.current;
    } else if (Object.keys(state.sources.info || {}).length > 0) {
      selectedSource.value = Object.keys(state.sources.info)[0];
    }
  }
  // Mark initialization as complete and sync URL
  isInitializing.value = false;
});

onBeforeUnmount(() => {
  // Clean up touch hold timer
  if (touchHoldTimer.value) {
    clearTimeout(touchHoldTimer.value);
    touchHoldTimer.value = null;
  }
  // Clean up tooltip hover timer
  if (tooltipHoverTimer.value) {
    clearTimeout(tooltipHoverTimer.value);
    tooltipHoverTimer.value = null;
  }
});
</script>

<style scoped>
.size-viewer {
  max-width: 1200px;
  margin-left: auto;
  margin-right: auto;
  padding: var(--space-4);
}

.toggle-container {
  padding: var(--space-4) 0;
}

.size-viewer-results {
  margin-bottom: var(--space-8);
}

.button {
  margin-top: var(--space-4);
  display: flex;
  align-items: center;
  gap: var(--space-2);
}

.button .material-symbols {
  font-size: var(--symbol-md);
}

.error-message {
  background: color-mix(in srgb, var(--danger), transparent 90%);
  color: var(--icon-red);
  padding: var(--space-4);
  border-radius: var(--radius-sm);
  margin-bottom: var(--space-4);
  border: 1px solid color-mix(in srgb, var(--danger), transparent 60%);
}

.stats {
  display: flex;
  gap: var(--space-8);
  margin-bottom: var(--space-4);
}

.treemap {
  position: relative;
  margin-bottom: var(--space-8);
  width: 100%;
  height: 600px;
  background: var(--surfacePrimary);
  border-radius: var(--radius-sm);
  overflow: hidden;
}

.treemap.has-expanded {
  overflow: visible;
}

/* Overlay that blocks interaction with other items */
.treemap-overlay {
  position: absolute;
  inset: 0;
  background: var(--overlay);
  z-index: 50;
  cursor: pointer;
}

/* Invisible hit area that stays at original position */
.treemap-hit-area {
  position: absolute;
  z-index: 200;
  cursor: pointer;
  pointer-events: auto;
  background: transparent;
  border: none;
  outline: none;
}

/* When an item is expanded, disable hit areas for other items */
.treemap.has-expanded .treemap-hit-area:not(.active) {
  pointer-events: none;
  z-index: 1;
}

/* Active hit area stays interactive above overlay but below expanded content */
.treemap.has-expanded .treemap-hit-area.active {
  z-index: 150;
  pointer-events: none;
}

.treemap-item {
  border: 1px solid var(--divider);
  cursor: pointer;
  transition: left 0.4s cubic-bezier(0.4, 0, 0.2, 1), top 0.4s cubic-bezier(0.4, 0, 0.2, 1), width 0.4s cubic-bezier(0.4, 0, 0.2, 1), height 0.4s cubic-bezier(0.4, 0, 0.2, 1), opacity 0.4s cubic-bezier(0.4, 0, 0.2, 1), filter 0.4s cubic-bezier(0.4, 0, 0.2, 1);
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  overflow: visible;
  box-sizing: border-box;
  position: absolute;
  pointer-events: none;
}

.treemap-item.small-item {
  padding: 0;
}

.treemap-item.dimmed {
  opacity: 0.3;
  filter: brightness(0.5);
}

.treemap-item.expanded {
  z-index: 100;
  /* Fixed size: 50% of treemap width, centered */
  width: 50% !important;
  height: 50% !important;
  left: 25% !important;
  top: 25% !important;
  border: 2px solid var(--onColor);
  pointer-events: auto;
  box-shadow: var(--shadow-lg);
}

.item-content {
  text-align: center;
  color: var(--onColor);
  font-weight: var(--weight-normal);
  text-shadow: var(--shadow-text);
  width: 100%;
  padding: var(--space-2);
  overflow: hidden;
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: center;
  transition: opacity 0.2s ease;
}

.treemap-item.expanded .item-content {
  opacity: 0;
  pointer-events: none;
  transition: opacity 0.2s ease;
}

.item-name {
  font-size: var(--text-sm);
  margin-bottom: var(--space-1);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  max-width: 100%;
}

.item-size {
  font-size: var(--text-xs);
  opacity: 0.95;
  white-space: nowrap;
}

.item-percentage {
  font-size: var(--text-xs);
  opacity: 0.85;
  margin-top: var(--space-1);
  white-space: nowrap;
}

/* Expanded hover content */
.item-expanded {
  position: absolute;
  inset: 0;
  padding: var(--space-3);
  display: flex;
  flex-direction: column;
  justify-content: center;
  gap: var(--space-2);
  opacity: 0;
  transform: scale(0.9);
  transition: opacity 0.2s ease, transform 0.2s ease;
  pointer-events: none;
  z-index: 1;
}

.treemap-item.expanded .item-expanded {
  opacity: 1;
  transform: scale(1);
  pointer-events: auto;
  z-index: 200;
}

.expanded-field {
  display: flex;
  flex-direction: column;
  gap: var(--space-half);
  text-align: left;
}

.field-label {
  font-size: var(--text-xs);
  opacity: 0.85;
  font-weight: var(--weight-normal);
  text-transform: uppercase;
  letter-spacing: 0.05em;
  color: var(--onColor);
  text-shadow: var(--shadow-text);
}

.field-value {
  font-size: var(--text-xs);
  color: var(--onColor);
  font-weight: var(--weight-normal);
  text-shadow: var(--shadow-text);
  overflow-wrap: break-word;
  max-height: 3em;
  overflow: hidden;
  text-overflow: ellipsis;
  display: -webkit-box;
  line-clamp: 2;
  -webkit-box-orient: vertical;
}

.expanded-field:first-child .field-value {
  max-height: 1.5em;
  line-clamp: 1;
}

.expanded-field:nth-child(2) .field-value {
  max-height: 4em;
  line-clamp: 3;
}

/* Type colors - solid colors for utilitarian look */
.type-video {
  background: var(--blue)
}

.type-image {
  background: var(--icon-orange);
}

.type-audio {
  background: var(--icon-violet)
}

.type-archive {
  background: var(--icon-green)
}

.type-document {
  background: indigo;
}

.type-binary {
  background: var(--divider);
}

.type-directory {
  background: var(--primaryColor)
}

.type-other {
  background: var(--textSecondary);
}

.legend {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-4);
  margin-top: var(--space-2);
}

.legend-item {
  display: flex;
  align-items: center;
  gap: var(--space-2);
}

.legend-color {
  width: 20px;
  height: 20px;
  border-radius: var(--radius-sm);
}

/* Responsive adjustments */
@media (width <= 768px) {
  .size-viewer {
    padding: var(--space-4);
  }
  .treemap {
    height: 400px;
  }
  .item-size {
    font-size: var(--text-xs);
  }
  .stats {
    flex-direction: column;
    gap: var(--space-2);
  }
  .treemap-item.expanded {
    width: 50% !important;
    height: 50% !important;
    left: 25% !important;
    top: 25% !important;
    border: 2px solid var(--onColor);
    box-shadow: var(--shadow-lg);
  }
  .field-label {
    font-size: var(--text-xs);
  }
  .field-value {
    font-size: var(--text-xs);
  }
}
</style>
