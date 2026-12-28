<template>
  <SettingsTable
    class="activity-table-value-info"
    :header-title="label"
    :columns="columns"
    :items="rows"
    item-key="id"
    :aria-label="label"
  />
</template>

<script setup vapor>
import { computed } from "vue";
import SettingsTable from "@/components/settings/Table.vue";

const props = defineProps({
  label: {
    type: String,
    required: true,
  },
  value: {
    type: String,
    required: true,
  },
});

const columns = computed(() => [
  { key: "value", label: "", sortable: false, align: "left" },
]);

const rows = computed(() => [{ id: "value", value: props.value }]);
</script>

<style scoped>
.activity-table-value-info :deep(thead th),
.activity-table-value-info :deep(tbody td) {
  padding: var(--space-2);
}

.activity-table-value-info :deep(tbody td) {
  overflow-wrap: break-word;
  white-space: pre-wrap;
}
</style>
