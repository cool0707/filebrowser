<template>
  <SettingsTable
    class="activity-details-table"
    :header-title="headerTitle"
    :columns="columns"
    :items="rows"
    item-key="id"
    :aria-label="headerTitle"
  />
</template>

<script setup vapor>
import { computed } from "vue";
import { useI18n } from "@/i18n/index.ts";
import SettingsTable from "@/components/settings/Table.vue";
import { buildActivityDetailRows } from "@/utils/activityDetails.js";

const props = defineProps({
  row: {
    type: Object,
    required: true,
  },
  eventLabel: {
    type: String,
    default: "",
  },
});

const { t } = useI18n();

const headerTitle = computed(() => props.eventLabel || t("general.details"));

const columns = computed(() => [
  { key: "label", label: "", sortable: false, align: "left" },
  { key: "value", label: "", sortable: false, align: "left" },
]);

const rows = computed(() => buildActivityDetailRows(props.row));
</script>

<style scoped>
.activity-details-table :deep(thead th),
.activity-details-table :deep(tbody td) {
  padding: var(--space-2);
}

.activity-details-table :deep(tbody td:first-child) {
  font-weight: var(--weight-normal);
  color: var(--textSecondary);
  white-space: nowrap;
  vertical-align: top;
}

.activity-details-table :deep(tbody td:last-child) {
  overflow-wrap: break-word;
  white-space: pre-wrap;
}
</style>
