<template>
  <div class="listing-item-header card" :class="{ 'desktop-view': !isMobile }">
    <p
      :class="{ active: nameSorted }"
      class="name"
      role="button"
      tabindex="0"
      @click="sort('name')"
      @keydown.enter.prevent="sort('name')"
      @keydown.space.prevent="sort('name')"
      :title="t('files.sortByName')"
      :aria-label="t('files.sortByName')"
    >
      <span>{{ t("general.name") }}</span>
      <i class="material-symbols">{{ nameIcon }}</i>
    </p>

    <p
      :class="{ active: sizeSorted }"
      class="size"
      role="button"
      tabindex="0"
      @click="sort('size')"
      @keydown.enter.prevent="sort('size')"
      @keydown.space.prevent="sort('size')"
      :title="t('files.sortBySize')"
      :aria-label="t('files.sortBySize')"
    >
      <i class="material-symbols">{{ sizeIcon }}</i>
      <span>{{ t("general.size") }}</span>
    </p>

    <p
      :class="{ active: modifiedSorted }"
      class="modified"
      role="button"
      tabindex="0"
      @click="sort('modified')"
      @keydown.enter.prevent="sort('modified')"
      @keydown.space.prevent="sort('modified')"
      :title="t('files.sortByLastModified')"
      :aria-label="t('files.sortByLastModified')"
    >
      <i class="material-symbols">{{ modifiedIcon }}</i>
      <span>{{ t("files.lastModified") }}</span>
    </p>

    <p
      v-if="showKindColumn"
      :class="{ active: kindSorted }"
      class="kind"
      role="button"
      tabindex="0"
      @click="sort('kind')"
      @keydown.enter.prevent.stop="sort('kind')"
      @keydown.space.prevent.stop="sort('kind')"
      :title="t('files.sortByType')"
      :aria-label="t('files.sortByType')"
    >
      <span>{{ t("general.type") }}</span>
      <i class="material-symbols">{{ kindIcon }}</i>
    </p>

    <p
      v-if="showCreatedColumn"
      :class="{ active: createdSorted }"
      class="created"
      role="button"
      tabindex="0"
      @click="sort('created')"
      @keydown.enter.prevent.stop="sort('created')"
      @keydown.space.prevent.stop="sort('created')"
      :title="t('files.sortByCreationTime')"
      :aria-label="t('files.sortByCreationTime')"
    >
      <i class="material-symbols">{{ createdIcon }}</i>
      <span>{{ t("files.creationTime") }}</span>
    </p>

    <p
      v-if="hasDuration"
      :class="{ active: durationSorted }"
      class="duration"
      role="button"
      tabindex="0"
      @click="sort('duration')"
      @keydown.enter.prevent="sort('duration')"
      @keydown.space.prevent="sort('duration')"
      :title="t('files.sortByDuration')"
      :aria-label="t('files.sortByDuration')"
    >
      <i class="material-symbols">{{ durationIcon }}</i>
      <span>{{ t("files.duration") }}</span>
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

const nameSorted = computed(() => sortConfig.value.by === "name");
const sizeSorted = computed(() => sortConfig.value.by === "size");
const modifiedSorted = computed(() => sortConfig.value.by === "modified");
const createdSorted = computed(() => sortConfig.value.by === "created");
const kindSorted = computed(() => sortConfig.value.by === "kind");
const durationSorted = computed(() => sortConfig.value.by === "duration");
const ascOrdered = computed(() => sortConfig.value.asc);
const galleryView = computed(() => getters.viewMode() === "gallery");

const isListMode = computed(() => {
  const mode = getters.viewMode();
  return mode === "list" || mode === "compact";
});

const showKindColumn = computed(() => isListMode.value && !props.usePickerSorting && !props.useNavigationSorting && state.user?.showTypeColumn);
const showCreatedColumn = computed(() => isListMode.value && !props.usePickerSorting && !props.useNavigationSorting && state.user?.showCreationDateColumn);

const nameIcon = computed(() => {
  if (nameSorted.value && !ascOrdered.value) {
    return "arrow_upward";
  }
  return "arrow_downward";
});

const sizeIcon = computed(() => {
  if (sizeSorted.value && ascOrdered.value) {
    return "arrow_downward";
  }
  return "arrow_upward";
});

const modifiedIcon = computed(() => {
  if (modifiedSorted.value && ascOrdered.value) {
    return "arrow_downward";
  }
  return "arrow_upward";
});

const createdIcon = computed(() => {
  if (createdSorted.value && ascOrdered.value) {
    return "arrow_downward";
  }
  return "arrow_upward";
});

const kindIcon = computed(() => {
  if (kindSorted.value && ascOrdered.value) {
    return "arrow_downward";
  }
  return "arrow_upward";
});

const durationIcon = computed(() => {
  if (durationSorted.value && ascOrdered.value) {
    return "arrow_downward";
  }
  return "arrow_upward";
});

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

function sort(field) {
  let asc = false;
  if (
    (field === "name" && nameIcon.value === "arrow_upward") ||
    (field === "size" && sizeIcon.value === "arrow_upward") ||
    (field === "modified" && modifiedIcon.value === "arrow_upward") ||
    (field === "created" && createdIcon.value === "arrow_upward") ||
    (field === "kind" && kindIcon.value === "arrow_upward") ||
    (field === "duration" && durationIcon.value === "arrow_upward")
  ) {
    asc = true;
  }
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
  background: var(--surfacePrimary);
  border: 1px solid var(--divider);
  z-index: 999;
  padding: var(--space-3);
  width: 100%;
  box-sizing: border-box;
  margin-bottom: 0 !important;
  justify-content: space-between;
  user-select: none;
  color: var(--textSecondary);
}

p {
  margin: 0;
  cursor: pointer;
  box-sizing: border-box;
  display: flex;
  align-items: center;
  width: 100%;
}

span {
  vertical-align: middle;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  min-width: 0;
}

.name {
  flex: 1;
  min-width: 0;
}

.size,
.modified,
.duration {
  flex: 1;
  justify-content: flex-end;
  text-align: end;
}

/* Column widths are shared with the list/compact rows (see listing.css) so the
   header lines up with the items and the name column gets the remaining space. */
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

.desktop-view .size,
.desktop-view .modified,
.desktop-view .kind,
.desktop-view .created,
.desktop-view .duration {
  flex: 0 0 auto;
  padding-left: var(--listing-col-gap);
  justify-content: flex-end;
  text-align: right;
}

.desktop-view .size {
  width: var(--listing-col-size);
}

.desktop-view .modified {
  width: var(--listing-col-modified);
}

.desktop-view .kind {
  width: var(--listing-col-kind);
  padding-left: calc(var(--listing-col-gap) + 0.5rem);
  justify-content: flex-start;
  text-align: left;
}

.desktop-view .kind span {
  flex-shrink: 0;
}

.desktop-view .created {
  width: var(--listing-col-created);
}

.desktop-view .duration {
  width: var(--listing-col-duration);
}

i {
  font-size: var(--symbol-md);
  vertical-align: middle;
  margin-left: var(--space-half);
  opacity: 0;
  transition: opacity 0.1s ease;
  flex-shrink: 0;
}

.active i,
p:hover i,
.active:hover i {
  opacity: 1;
}

.active,
p:hover {
  color: var(--textPrimary);
}
</style>
