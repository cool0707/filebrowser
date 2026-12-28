<template>
  <div class="card-content info-content">
    <div class="info-grid">
      <div class="info-section">
        <h3 class="section-title">{{ t("tools.activityViewer.eventSummary") }}</h3>
        <div v-for="item in summaryRows" :key="item.key" class="info-item">
          <strong>{{ item.label }}</strong>
          <span class="break-word detail-value">{{ item.value }}</span>
        </div>
      </div>

      <div v-if="detailRows.length > 0" class="info-section">
        <h3 class="section-title">{{ t("general.details") }}</h3>
        <SettingsTable
          class="activity-details-table"
          :columns="detailColumns"
          :items="detailRows"
          item-key="id"
          :aria-label="t('general.details')"
        />
      </div>
    </div>
  </div>
</template>

<script setup vapor>
import { computed } from "vue";
import { useI18n } from "@/i18n/index.ts";
import SettingsTable from "@/components/settings/Table.vue";
import { formatTimestamp } from "@/utils/moment.ts";
import {
  buildActivityDetailRows,
  activityEventLabel,
  activityRowPath,
  activityRowSource,
} from "@/utils/activityDetails.js";

const props = defineProps({
  promptId: {
    type: [String, Number],
    default: null,
  },
  row: {
    type: Object,
    required: true,
  },
});

const { t } = useI18n();

const eventLabel = computed(() => activityEventLabel(props.row.eventType));

const detailColumns = computed(() => [
  { key: "label", label: t("general.name"), sortable: false, align: "left" },
  { key: "value", label: t("general.value"), sortable: false, align: "left" },
]);

const summaryRows = computed(() => {
  const rows = [
    {
      key: "time",
      label: t("time.time"),
      value: formatTimestamp(props.row.createdAt * 1000),
    },
    {
      key: "username",
      label: t("general.username"),
      value: props.row.username || "—",
    },
    {
      key: "eventType",
      label: t("tools.activityViewer.eventType"),
      value: eventLabel.value,
    },
  ];
  const source = activityRowSource(props.row);
  if (source) {
    rows.push({
      key: "source",
      label: t("general.source"),
      value: source,
    });
  }
  const path = activityRowPath(props.row);
  if (path) {
    rows.push({
      key: "path",
      label: t("general.path"),
      value: path,
    });
  }
  if (props.row.ipAddress) {
    rows.push({
      key: "ipAddress",
      label: t("general.ipAddress"),
      value: props.row.ipAddress,
    });
  }
  return rows;
});

const detailRows = computed(() => buildActivityDetailRows(props.row));
</script>

<style scoped>
.info-content {
  height: 100%;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
}

.info-grid {
  display: grid;
  gap: var(--space-6);
  flex: 1;
}

.detail-value {
  flex: 1;
  color: var(--textSecondary);
  overflow-wrap: break-word;
  white-space: pre-wrap;
  user-select: text;
}

.break-word {
  overflow-wrap: break-word;
}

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

@media (width <= 768px) {
  .info-item strong {
    min-width: 100px;
  }
}
</style>
