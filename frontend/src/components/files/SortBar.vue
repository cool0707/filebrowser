<template>
  <div class="sort-bar">
    <PickMenu :label="`${t('files.sortTitle')}: ${currentLabel}`" :title="t('files.sortTitle')" :groups="groups" @pick="pick">
      <span class="sort-label">{{ currentLabel }}</span>
      <i class="material-symbols">{{ sorting.asc ? "arrow_upward" : "arrow_downward" }}</i>
    </PickMenu>
  </div>
</template>

<script setup vapor lang="ts">
import { computed } from "vue";
import PickMenu, { type PickItem } from "@/components/PickMenu.vue";
import { useI18n } from "@/i18n/index.ts";
import { getters, mutations, state } from "@/store/index.ts";

const props = defineProps<{ hasDuration: boolean }>();

defineOptions({ name: "SortBar" });

const DATE_FIELDS = ["modified", "created"];

const { t } = useI18n();
const sorting = computed(() => getters.sorting());

/** The same fields ListingHeader has columns for */
const fields = computed(() => {
  const isListMode = ["list", "compact"].includes(getters.viewMode());
  return [
    { id: "name", label: t("general.name"), show: true },
    { id: "size", label: t("general.size"), show: true },
    { id: "modified", label: t("files.lastModified"), show: true },
    { id: "kind", label: t("general.type"), show: isListMode && state.user?.showTypeColumn },
    { id: "created", label: t("files.creationTime"), show: isListMode && state.user?.showCreationDateColumn },
    { id: "duration", label: t("files.duration"), show: props.hasDuration },
  ].filter((field) => field.show || field.id === sorting.value.by);
});

const currentLabel = computed(
  () => fields.value.find((field) => field.id === sorting.value.by)?.label ?? t("general.name"),
);

const groups = computed<PickItem[][]>(() => {
  const { by, asc } = sorting.value;
  const isDate = DATE_FIELDS.includes(by);
  const ascending = { id: "asc", label: isDate ? t("files.sortOldest") : t("files.sortAscending"), checked: asc };
  const descending = { id: "desc", label: isDate ? t("files.sortNewest") : t("files.sortDescending"), checked: !asc };
  return [
    fields.value.map(({ id, label }) => ({ id, label, checked: id === by })),
    isDate ? [descending, ascending] : [ascending, descending],
  ];
});

function pick(id: string) {
  let { by: field, asc } = sorting.value;
  if (id === "asc" || id === "desc") {
    asc = id === "asc";
  } else if (id !== field) {
    field = id;
    asc = !DATE_FIELDS.includes(id); // newest first
  }
  mutations.updateListingSortConfig({ field, asc });
  mutations.updateListingItems();
}
</script>

<style scoped>
.sort-bar {
  display: flex;
  height: 2.75em;
  color: var(--textPrimary);
}

.sort-bar :deep(.pick-trigger) {
  gap: var(--space-2);
  padding: 0 var(--space-2);
}

.sort-label {
  font-weight: var(--weight-normal);
}

.sort-bar i {
  font-size: var(--symbol-md);
}
</style>
