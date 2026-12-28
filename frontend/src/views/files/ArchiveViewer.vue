<template>
  <div class="archive-view listing-view-root">
    <nav v-if="!isMobile" class="archive-trail" :aria-label="t('general.navigation', { suffix: '' })">
      <template v-for="(link, i) in trail" :key="link.path">
        <i v-if="i > 0" class="material-symbols">keyboard_arrow_right</i>
        <router-link :to="link.url">{{ link.name }}</router-link>
      </template>
    </nav>

    <ArchiveFile
      v-if="openEntry"
      :key="openEntry.index"
      :item="openEntry"
      :source="source"
      :archivePath="archivePath"
      :canDownload="canDownload"
    />
    <h2 v-else-if="loading" class="message delayed">
      <LoadingSpinner size="medium" />
      <span>{{ t("general.loading", { suffix: "..." }) }}</span>
    </h2>
    <div v-else-if="error" class="archive-error">
      <i class="material-symbols">feedback</i>
      <p>{{ error }}</p>
      <a v-if="canDownload" class="button button--flat" :href="archiveUrl" target="_blank">{{ t("general.download", { suffix: "" }) }}</a>
    </div>
    <h2 v-else-if="items.length === 0" class="message">
      <i class="material-symbols-outlined">sentiment_dissatisfied</i>
      <span>{{ t("files.lonely") }}</span>
    </h2>

    <template v-else>
      <p v-if="truncated" class="archive-note">{{ t("files.archiveTruncated", { count: entries.length }) }}</p>
      <div class="archive-sort">
        <SortBar v-if="isMobile" :hasDuration="false" />
        <ListingHeader v-else />
      </div>
      <div class="listing-items" :class="viewMode">
        <component
          v-for="item in shownItems"
          :is="isBlocked(item) ? 'div' : 'router-link'"
          :key="item.path"
          :to="isBlocked(item) ? undefined : itemRoute(item)"
          class="listing-item clickable no-select"
          :class="{ 'mobile-item': isMobile, blocked: isBlocked(item) }"
          :aria-label="item.name"
          :data-dir="item.isDir"
        >
          <div>
            <span class="image-preview"><i :class="itemType(item).classes">{{ itemType(item).materialSymbol }}</i></span>
          </div>
          <div class="text">
            <p class="name"><span :title="item.name">{{ item.name }}</span></p>
            <p v-if="isMobile" class="details">
              <time v-if="item.modified" :datetime="item.modified">{{ getters.getTime(item.modified) }}</time>
              <span v-if="!item.isDir">{{ sizeLabel(item) }}</span>
            </p>
            <template v-else>
              <p class="size">{{ item.isDir ? "" : sizeLabel(item) }}</p>
              <p class="modified"><time :datetime="item.modified">{{ item.modified ? getters.getTime(item.modified) : "" }}</time></p>
            </template>
          </div>
          <i v-if="item.encrypted" class="material-symbols archive-action" :title="t('files.archiveProtected')">lock</i>
          <a
            v-else-if="canDownload && !item.isDir"
            class="archive-action"
            :href="entryUrl(item)"
            :download="item.name"
            :aria-label="`${t('general.download', { suffix: '' })}: ${item.name}`"
            @click.stop
          ><i class="material-symbols">file_download</i></a>
          <span v-else class="archive-action"></span>
        </component>
      </div>
      <div v-if="shownItems.length < items.length" ref="more" class="archive-more"></div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, shallowRef, useTemplateRef, watch } from "vue";
import { resourcesApi } from "@/api/index.js";
import LoadingSpinner from "@/components/LoadingSpinner.vue";
import ArchiveFile from "@/components/files/ArchiveFile.vue";
import ListingHeader from "@/components/files/ListingHeader.vue";
import SortBar from "@/components/files/SortBar.vue";
import { useI18n } from "@/i18n/index.ts";
import { getters, state } from "@/store/index.ts";
import {
  archiveFolder,
  archiveItems,
  archiveLinks,
  archiveOpenEntry,
  type ArchiveEntry,
  type ArchiveItem,
} from "@/utils/archiveTree.ts";
import { getHumanReadableFilesize } from "@/utils/filesizes.js";
import { getTypeInfo, getTypeInfoFromExt } from "@/utils/mimetype.js";
import { sortedItems } from "@/utils/sort.ts";

defineOptions({ name: "archiveViewer", inheritAttrs: false });

/** Rows added at a time, folders in an archive can be huge */
const PAGE = 300;

const { t } = useI18n();

const entries = shallowRef<ArchiveEntry[]>([]);
const truncated = ref(false);
const loading = ref(true);
const error = ref("");
const limit = ref(PAGE);
const more = useTemplateRef<HTMLElement>("more");

let controller: AbortController | null = null;

const source = computed(() => state.req.source ?? "");
const archivePath = computed(() => state.req.path ?? "");
const query = computed(() => state.route.query);
const folder = computed(() => archiveFolder(query.value));
const isMobile = computed(() => getters.isMobile());
const viewMode = computed(() => (getters.viewMode() === "compact" ? "compact" : "list"));
const canDownload = computed(() =>
  getters.isShare() ? !state.shareInfo?.disableDownload : !!getters.sourcePermissions().download,
);
const trail = computed(() => archiveLinks(state.req.name ?? "", state.route.path ?? "", query.value));
const archiveUrl = computed(() =>
  getters.isShare()
    ? resourcesApi.getDownloadURLPublic({ path: "", hash: state.shareInfo?.hash }, [archivePath.value])
    : resourcesApi.getDownloadURL(source.value, archivePath.value, false, false),
);

/** Folders first, in the order chosen for listings */
const items = computed(() => {
  const { by, asc } = getters.sorting();
  const field = ["name", "size", "modified"].includes(by) ? by : "name";
  const all = archiveItems(entries.value, folder.value);
  return [
    ...sortedItems(all.filter((item) => item.isDir), field, asc),
    ...sortedItems(all.filter((item) => !item.isDir), field, asc),
  ];
});
const shownItems = computed(() => items.value.slice(0, limit.value));

const openEntry = computed(() => {
  const index = archiveOpenEntry(query.value);
  return index === null ? undefined : items.value.find((item) => item.index === index && !item.isDir);
});

function isBlocked(item: ArchiveItem) {
  return item.encrypted && !item.isDir;
}

function itemRoute(item: ArchiveItem) {
  const path = state.route.path ?? "";
  if (item.isDir) return { path, query: { inside: item.path } };
  return { path, query: { ...(folder.value && { inside: folder.value }), entry: String(item.index) } };
}

function itemType(item: ArchiveItem) {
  return item.isDir ? getTypeInfo("directory") : getTypeInfoFromExt(item.name);
}

function sizeLabel(item: ArchiveItem) {
  return item.size < 0 ? "" : getHumanReadableFilesize(item.size);
}

function entryUrl(item: ArchiveItem) {
  return resourcesApi.getArchiveEntryURL(source.value, archivePath.value, item.index);
}

async function load() {
  controller?.abort();
  const current = new AbortController();
  controller = current;
  entries.value = [];
  error.value = "";
  loading.value = true;
  try {
    const listing = await resourcesApi.fetchArchiveListing(source.value, archivePath.value, current.signal);
    if (current.signal.aborted) return;
    entries.value = listing.entries;
    truncated.value = listing.truncated;
  } catch (err) {
    if (current.signal.aborted) return;
    const status = (err as { status?: number }).status;
    if (status === 423) error.value = t("files.archiveProtected");
    else if (status === 403) error.value = t("files.noPreview");
    else if (status) error.value = t("files.archiveUnreadable");
    else error.value = (err as Error).message; // no answer from the server
  }
  loading.value = false;
}

const observer = new IntersectionObserver(
  (seen) => {
    if (seen.some((entry) => entry.isIntersecting)) limit.value += PAGE;
  },
  { rootMargin: "800px" },
);

// Observing again reports at once when the end is still in view
watch([more, limit], ([element]) => {
  observer.disconnect();
  if (element) observer.observe(element);
}, { flush: "post" });

watch(folder, () => {
  limit.value = PAGE;
  document.querySelector(".scroll-wrapper")?.scrollTo({ top: 0 });
});

watch([source, archivePath, () => state.req.modified], load, { immediate: true });

onBeforeUnmount(() => {
  controller?.abort();
  observer.disconnect();
});
</script>

<style scoped>
.archive-view {
  display: flex;
  flex-direction: column;
  box-sizing: border-box;
  min-height: 100%;
  padding: 0 var(--space-3);
}

.archive-trail {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  padding: var(--space-2) var(--space-1);
}

.archive-trail a {
  padding: var(--space-1) var(--space-2);
  border-radius: var(--radius-md);
  color: inherit;
  overflow-wrap: anywhere;
}

.archive-trail a:hover {
  background: var(--surfaceSecondary);
}

.archive-trail i {
  opacity: 0.6;
}

.archive-sort {
  position: sticky;
  top: 0;
  z-index: 10;
  padding-top: var(--space-2);
  background: var(--background);
}

/* Leave room for the download button at the end of the rows */
.archive-sort :deep(.listing-item-header.desktop-view) {
  padding-right: calc(var(--listing-col-gap) + 2.75rem);
}

.archive-sort :deep(.placeholder) {
  display: none;
}

.listing-item {
  background: transparent;
  color: inherit;
}

.listing-item.blocked {
  cursor: default;
  opacity: 0.6;
}

.archive-action {
  display: flex;
  flex: 0 0 2.75rem;
  align-items: center;
  align-self: stretch;
  justify-content: center;
  color: inherit;
}

.archive-action,
.archive-action i {
  font-size: var(--text-2xl);
}

.archive-note {
  margin: var(--space-2);
  opacity: 0.8;
}

.archive-more {
  height: 1px;
}

.archive-error {
  margin: auto;
  padding: var(--space-8);
  text-align: center;
}

.archive-error > i {
  font-size: var(--symbol-2xl);
}
</style>
