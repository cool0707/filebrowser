<template>
  <div ref="root" class="listing-view-root no-select" :style="{ 'padding-top': isMobile ? '3.4em' : '7.25rem' }">
    <StatusMessage v-if="loading" loading />
    <StatusMessage v-else-if="error" icon="error" :text="error" />
    <StatusMessage v-else-if="files.length === 0" />
    <div
      v-else
      ref="list"
      class="listing-items"
      :class="[viewMode, { 'rectangle-selecting': isRectangleSelecting, virtualized: virtual.active.value }]"
      :style="itemStyles"
    >
      <div v-if="isRectangleSelecting" class="selection-rectangle" :style="rectangleStyle"></div>
      <div><h2>{{ t("general.files") }}</h2></div>
      <div
        class="file-items firstGroup lastGroup"
        data-virtual-group="files"
        :style="virtual.group('files').style"
        role="group"
        :aria-label="t('general.files')"
      >
        <Item
          v-for="item in virtual.group('files').items"
          :key="itemKey(item)"
          :index="item.index"
          :name="item.name"
          :is-dir="false"
          :source="item.source"
          :modified="item.modified"
          :created="item.created"
          :type="item.type"
          :size="item.size"
          :path="item.path"
          :reduced-opacity="false"
          :has-preview="item.hasPreview"
          :has-duration="false"
          :read-only="true"
          :force-files-api="true"
        />
      </div>
    </div>
  </div>
</template>

<script setup vapor lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, useTemplateRef, watch } from "vue";
import { useRoute } from "vue-router";
import { resourcesApi } from "@/api/index.js";
import Item from "@/components/files/ListingItem.vue";
import StatusMessage from "@/components/StatusMessage.vue";
import { useListingContextMenu } from "@/composables/useListingContextMenu.ts";
import { useListingKeyboard } from "@/composables/useListingKeyboard.ts";
import { useListingLayout } from "@/composables/useListingLayout.ts";
import { useListingVirtualization } from "@/composables/useListingVirtualization.ts";
import { useMouseSelection } from "@/composables/useRectangleSelection.ts";
import { useSearchRequest } from "@/composables/useSearchRequest.ts";
import { useI18n } from "@/i18n/index.ts";
import { eventBus } from "@/store/eventBus.ts";
import { getters, mutations, state } from "@/store/index.ts";
import type { FileListItem, fileListItemIndex, ReqObject } from "@/store/types.ts";
import { selectAndScrollToIndex } from "@/utils/listing/selectAndScroll.ts";
import { goToItem, isSameItem } from "@/utils/url.js";

/** The files of all sources that were added or changed last. The same for everyone who can see them. */
defineOptions({ name: "recentView", inheritAttrs: false });

const { t } = useI18n();
const route = useRoute();
const root = useTemplateRef<HTMLElement>("root");
const list = useTemplateRef<HTMLElement>("list");
const { run } = useSearchRequest();

const loading = ref(true);
const error = ref("");

const isMobile = computed(() => getters.isMobile());
const viewMode = computed(() => getters.viewMode());
const source = computed(() => getters.recentSource());
const files = computed(() => getters.reqItems().files ?? []);
const isActive = () => getters.isRecent();

const { itemStyles, numColumns } = useListingLayout({ container: list });
const virtual = useListingVirtualization({
  container: list,
  groups: () => [{ key: "files", items: files.value }],
  columnsHint: () => numColumns.value,
  register: true,
});
const { isRectangleSelecting, rectangleStyle } = useMouseSelection({
  container: root,
  bounds: list,
  items: () => files.value,
  isActive,
  hitTest: virtual.handle.hitTest,
});

useListingKeyboard({
  container: root,
  items: () => files.value,
  isActive,
  // Every source has its own permissions
  canModify: () =>
    (state.selected as number[]).every((index) => !!getters.sourcePermissions(state.req.items.at(index)?.source).modify),
  ignoreEditableTargets: true,
  parentNavigation: false,
  virtual: virtual.handle,
  openItem: (item) => {
    mutations.rememberMixedList(item);
    goToItem(item.source, item.path, null);
  },
});

useListingContextMenu(root, {
  // The menu has nothing to offer for the page itself
  beforeOpen: () => state.selected.length > 0,
});

function itemKey(item: FileListItem) {
  return `${item.source}::${item.path}`;
}

function show(items: FileListItem[]) {
  // The places in the list change, so the selection follows the files
  const selected = new Set(
    (state.selected as number[]).map((index) => state.req.items?.at(index)).filter((item) => !!item).map(itemKey),
  );
  const { multiple } = state;
  mutations.replaceRequest({
    type: "directory",
    path: "/",
    name: t("general.recentlyUpdated"),
    source: "",
    items: [...items],
  } as ReqObject);
  const indexes = (state.req.items as fileListItemIndex[])
    .filter((item) => selected.has(itemKey(item)))
    .map((item) => item.index);
  if (indexes.length > 0) {
    mutations.setMultiple(multiple);
    mutations.setSelected(indexes);
  }
  loading.value = false;
  error.value = "";
  void highlightPending();
}

/** The file that was open is selected again */
async function highlightPending() {
  const target = state.pendingHighlight;
  if (!target) return;
  await nextTick();
  state.pendingHighlight = null;
  const index = (state.req?.items ?? []).findIndex((item) => isSameItem(item, target));
  if (index !== -1) selectAndScrollToIndex(index, true);
}

function load() {
  const key = source.value;
  return run<FileListItem[]>(
    (signal) => resourcesApi.fetchRecent(key, signal),
    (items) => {
      state.searchResults = { kind: "recent", key, items };
      show(items);
    },
    (reason) => {
      loading.value = false;
      error.value = (reason as Error)?.message || t("errors.internal");
    },
  );
}

function refresh() {
  void load();
}

watch(source, () => {
  mutations.resetSelected();
  loading.value = true;
  void load();
});

watch(() => state.reload, (reload) => {
  if (!reload) return;
  mutations.setReload(false);
  void load();
});

onMounted(() => {
  mutations.resetSelected();
  // Back from a file the list is there at once, and brought up to date
  const last = state.searchResults;
  if (last?.kind === "recent" && last.key === source.value && state.pendingHighlight) show(last.items);
  void load();
  for (const event of ["itemsDeleted", "itemsMoved", "itemsRenamed"]) eventBus.on(event, refresh);
});

onBeforeUnmount(() => {
  for (const event of ["itemsDeleted", "itemsMoved", "itemsRenamed"]) eventBus.off(event, refresh);
  // The next page must not take these files for the ones of a folder
  if (!route.path.startsWith("/recent")) mutations.replaceRequest({ items: [] } as unknown as ReqObject);
});
</script>

<style scoped>
.listing-view-root {
  display: flex;
  flex-direction: column;
  min-height: 100%;
  box-sizing: border-box;
  padding: 0 var(--space-1);
}

.listing-view-root:has(.listing-items:is(.list, .compact)) {
  padding: 0 var(--space-3);
}

.listing-items {
  position: relative;
  flex: 1;
}
</style>
