<template>
  <div class="listing-item-header" :class="{ 'desktop-view': !isMobile }">
    <p
      v-for="column in columns"
      :key="column.field"
      :class="[column.field, { active: column.active }]"
      role="button"
      tabindex="0"
      @click="sort(column)"
      @keydown.enter.prevent.stop="sort(column)"
      @keydown.space.prevent.stop="sort(column)"
      :title="column.title"
      :aria-label="column.title"
    >
      <span>{{ column.label }}</span>
      <i class="material-symbols">{{ column.icon }}</i>
    </p>
    <span v-if="quickDownloadEnabled" class="placeholder"></span>
  </div>
</template>

<script setup vapor>
import { computed } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { state, getters, mutations } from "@/store/index.ts";

const props = defineProps({
  hasDuration: {
    type: Boolean,
    default: false,
  },
  /** When true, sort via pickerSorting (destination pickers) instead of the main listing sort. */
  usePickerSorting: {
    type: Boolean,
    default: false,
  },
  useNavigationSorting: {
    type: Boolean,
    default: false,
  },
});

const { t } = useI18n();

const isMobile = computed(() => getters.isMobile());

const sortConfig = computed(() => {
  if (props.useNavigationSorting) return getters.navigationSorting();
  return props.usePickerSorting ? getters.pickerSorting() : getters.sorting();
});

const galleryView = computed(() => getters.viewMode() === "gallery");

const isListMode = computed(() => {
  const mode = getters.viewMode();
  return mode === "list" || mode === "compact";
});

const showKindColumn = computed(() => isListMode.value && !props.usePickerSorting && !props.useNavigationSorting && state.user?.showTypeColumn);
const showCreatedColumn = computed(() => isListMode.value && !props.usePickerSorting && !props.useNavigationSorting && state.user?.showCreationDateColumn);

const columns = computed(() => [
  { field: "name", label: t("general.name"), title: t("files.sortByName"), show: true },
  { field: "size", label: t("general.size"), title: t("files.sortBySize"), show: true },
  { field: "modified", label: t("files.lastModified"), title: t("files.sortByLastModified"), show: true },
  { field: "kind", label: t("general.type"), title: t("files.sortByType"), show: showKindColumn.value },
  { field: "created", label: t("files.creationTime"), title: t("files.sortByCreationTime"), show: showCreatedColumn.value },
  { field: "duration", label: t("files.duration"), title: t("files.sortByDuration"), show: props.hasDuration },
].filter((column) => column.show).map((column) => {
  const active = sortConfig.value.by === column.field;
  // A click turns the order of the sorted column around; the others show the order they would start with
  const nextAsc = active ? !sortConfig.value.asc : column.field !== "name";
  const shownAsc = active ? sortConfig.value.asc : nextAsc;
  return { ...column, active, nextAsc, icon: shownAsc ? "arrow_upward" : "arrow_downward" };
}));

const quickDownloadEnabled = computed(() => {
  if (props.usePickerSorting || props.useNavigationSorting) {
    return false;
  }
  if (getters.isMobile()) {
    return false
  }
  if (getters.isShare()) {
    return state.shareInfo?.quickDownload;
  }
  return state.user?.quickDownload && !galleryView.value;
});

function sort({ field, nextAsc: asc }) {
  // Commit the updateSort mutation
  if (props.useNavigationSorting) {
    mutations.updateNavigationSortConfig({ field, asc });
    return;
  }
  if (props.usePickerSorting) {
    mutations.updatePickerSortConfig({ field, asc });
    return;
  }
  mutations.updateListingSortConfig({ field, asc });
  mutations.updateListingItems();
}
</script>

<style scoped>
.listing-item-header {
  display: flex;
  box-sizing: border-box;
  width: 100%;
  height: 3rem;
  padding: 0 var(--space-2);
  border-bottom: 1px solid var(--divider);
  color: var(--textPrimary);
  font-size: var(--text-sm);
  user-select: none;
}

p {
  display: flex;
  flex: 0 0 auto;
  align-items: center;
  gap: var(--space-1);
  box-sizing: border-box;
  margin: 0;
  cursor: pointer;
}

span {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

/* Column widths are shared with the list/compact rows (see listing.css) so the
   header lines up with the items and the name column gets the remaining space. */
.name {
  flex: 1;
  min-width: 0;
}

.size,
.modified,
.kind,
.created,
.duration {
  padding-left: var(--listing-col-gap);
}

.size {
  width: var(--listing-col-size);
}

.modified {
  width: var(--listing-col-modified);
}

.kind {
  width: var(--listing-col-kind);
}

.created {
  width: var(--listing-col-created);
}

.duration {
  width: var(--listing-col-duration);
}

.desktop-view {
  /* same right inset as the list/compact rows */
  padding-right: var(--listing-col-gap);
}

/* With quick download the rows end in a ~2.4rem download icon after the inset */
.desktop-view:has(> .placeholder) {
  padding-right: 0;
}

.desktop-view > .placeholder {
  flex: 0 0 auto;
  width: calc(var(--listing-col-gap) + 2.4rem);
}

i {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  width: 1.5rem;
  height: 1.5rem;
  border-radius: 50%;
  font-size: var(--symbol-sm);
  opacity: 0;
  transition: opacity 0.2s ease, background-color 0.2s ease;
}

.active i {
  background: var(--selectedBackground);
  opacity: 1;
}

p:focus-visible i {
  opacity: 1;
}

@media (hover: hover) {
  p:hover i {
    opacity: 1;
  }

  p:not(.active):hover i {
    background: var(--hoverOverlay);
  }
}
</style>
