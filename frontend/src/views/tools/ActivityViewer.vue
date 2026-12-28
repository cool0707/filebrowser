<template>
  <div class="activity-viewer">
    <div class="card activity-scope-card padding-normal">
      <div class="config-grid" :class="{ mobile: isMobile }">
        <div class="config-field">
          <h4>{{ t("tools.activityViewer.activityScope") }}</h4>
          <ExpandDropdown
            input-id="activity-scope"
            v-model="activityScope"
            :options="activityScopeOptions"
            all-value="all"
            @update:model-value="onScopeChange"
          />
        </div>

        <div class="config-field">
          <h4>{{ t("tools.activityViewer.timeRange") }}</h4>
          <ExpandDropdown
            v-model="timePreset"
            :options="timePresetOptions"
            @update:model-value="onTimePresetChange"
          />
        </div>

        <div v-if="timePreset === 'custom'" class="config-field config-field-wide">
          <h4>{{ t("tools.activityViewer.customRange") }}</h4>
          <div class="custom-range">
            <input v-model="customFrom" type="datetime-local" class="input" />
            <input v-model="customTo" type="datetime-local" class="input" />
          </div>
        </div>

        <div v-if="showUserFilter" class="config-field">
          <h4>{{ t("general.user") }}</h4>
          <ExpandDropdown
            v-model="selectedUsername"
            :options="usernameOptions"
            all-value=""
          />
        </div>

        <div class="config-field">
          <h4>{{ t("tools.activityViewer.viewType") }}</h4>
          <ExpandDropdown
            v-model="viewType"
            :options="viewTypeOptions"
            default-value="table"
          />
        </div>
      </div>
    </div>

    <div class="card activity-viewer-config padding-normal">
      <div class="card-content config-grid" :class="{ mobile: isMobile }">
        <div v-if="showEventTypeFilter" class="config-field">
          <h4>{{ t("tools.activityViewer.eventType") }}</h4>
          <ExpandDropdown
            v-model="selectedEventTypes"
            :options="eventTypeOptions"
            allow-multiple
            allow-search
            empty-means-all
          />
        </div>

        <div v-if="showTimeSeriesOptions" class="config-field">
          <h4>{{ t("tools.activityViewer.interval") }}</h4>
          <ExpandDropdown
            v-model="chartInterval"
            :options="chartIntervalOptions"
            default-value="hour"
          />
        </div>

        <div v-if="showChartOptions" class="config-field">
          <h4>{{ t("tools.activityViewer.splitBy") }}</h4>
          <ExpandDropdown
            v-model="splitBy"
            :options="splitByOptions"
            default-value="eventType"
          />
        </div>

        <div v-if="showFileFilters" class="config-field config-field-wide path-filters">
          <h4>{{ t("tools.activityViewer.pathFilter") }}</h4>
          <div class="config-field">
            <h4>{{ t("tools.activityViewer.pathFilterMode") }}</h4>
            <ExpandDropdown
              v-model="filePathFilterMode"
              :options="filePathFilterModeOptions"
              default-value="picker"
            />
          </div>
          <div v-if="filePathFilterMode === 'picker'" class="path-filter-picker">
            <PathPickerButton
              v-model:path="filterPath"
              v-model:source="filterSource"
              aria-label="activity-file-path"
              :show-files="true"
              :show-folders="true"
              :placeholder="t('sidebar.chooseSource')"
              @navigate="resetPageAndLoad"
            />
          </div>
          <div v-else class="path-filter-glob">
            <div class="glob-fields">
              <div class="config-field glob-field">
                <h4>{{ t("general.source") }}</h4>
                <ExpandDropdown
                  v-model="filterSource"
                  :options="filterSourceOptions"
                  default-value=""
                  :default-placeholder-if-empty="t('general.allSources')"
                />
              </div>
              <div class="config-field glob-field glob-field-wide">
                <h4>{{ t("tools.activityViewer.pathGlob") }}</h4>
                <!-- i18n-ignore -->
                <input
                  v-model="filterPathGlob"
                  type="text"
                  class="input"
                  placeholder="/docs/*"
                />
              </div>
            </div>
          </div>
        </div>

        <div v-if="showShareFilters" class="config-field config-field-wide path-filters">
          <h4>{{ t("tools.activityViewer.shareFilter") }}</h4>
          <SharePickerButton
            v-model:shareHash="filterShareHash"
            aria-label="activity-share-picker"
            :placeholder="activityAllSharesLabel()"
            @selected="resetPageAndLoad"
          />
        </div>

        <div v-if="viewType === 'table'" class="config-field">
          <h4>{{ t("tools.activityViewer.tableColumns") }}</h4>
          <ExpandDropdown
            v-model="selectedOptionalColumns"
            :options="optionalTableColumnOptions"
            allow-multiple
            allow-search
            :default-placeholder-if-empty="tableColumnsPlaceholder"
          />
        </div>

        <div class="config-actions">
          <button type="button" class="button" @click="loadData" :disabled="loading">
            <i v-if="loading" class="material-symbols spin">autorenew</i>
            <span v-else>{{ t("buttons.refresh") }}</span>
          </button>
          <button
            v-if="viewType === 'table'"
            type="button"
            class="button button--outline"
            @click="exportCsv"
            :disabled="loading"
          >
            {{ t("tools.activityViewer.exportCsv") }}
          </button>
        </div>
      </div>
    </div>

    <section class="activity-viewer-results">
      <errors v-if="error" :errorCode="error.status" />

      <div v-if="loading && !hasResults" class="loading-state">
        <i class="material-symbols spin">progress_activity</i>
      </div>

      <div v-else-if="viewType === 'table'" class="results-table">
        <div v-if="totalEvents > 0" class="results-stats">
          <span>{{ t("tools.activityViewer.totalEvents", { suffix: ": " }) }}<strong>{{ totalEvents }}</strong></span>
          <span v-if="totalEvents > items.length">
            {{ t("tools.activityViewer.showingPage", { shown: items.length, total: totalEvents, page: currentPage, pages: totalPages }) }}
          </span>
        </div>
        <div class="results-table-scroll">
          <settings-table
            :columns="tableColumns"
            :items="items"
            item-key="id"
            default-sort-key="createdAt"
            default-sort-dir="desc"
            :loading="loading"
            row-clickable
            :aria-label="t('tools.activityViewer.name')"
            :lonely-message="!loading && items.length === 0 ? t('files.lonely') : undefined"
            @row-click="openEventDetails"
          >
          <template #cell-createdAt="{ row, column }">
            <ActivityTableValueCell
              :value="row.createdAt"
              :display="formatTime(row.createdAt)"
              :label="column.label"
            />
          </template>
          <template #cell-eventType="{ row, column }">
            <ActivityTableValueCell
              :value="row.eventType"
              variant="eventType"
              :badge-class="eventTypeBadgeClass(row.eventType)"
              :display="eventTypeLabel(row.eventType)"
              :label="column.label"
            />
          </template>
          <template #cell-username="{ row, column }">
            <ActivityTableValueCell :value="row.username" :label="column.label" />
          </template>
          <template #cell-source="{ row, column }">
            <ActivityTableValueCell :value="row.source" :label="column.label" />
          </template>
          <template #cell-path="{ row, column }">
            <ActivityTableValueCell :value="row.path" :label="column.label" />
          </template>
          <template #cell-shareHash="{ row, column }">
            <ActivityTableValueCell :value="row.shareHash" :label="column.label" />
          </template>
          <template #cell-tokenDisplay="{ row, column }">
            <ActivityTableValueCell :value="row.tokenDisplay" :label="column.label" />
          </template>
          <template #cell-ipAddress="{ row, column }">
            <ActivityTableValueCell :value="row.ipAddress" :label="column.label" />
          </template>
          <template #cell-details="{ row }">
            <div
              v-if="hasRowDetails(row)"
              class="details-cell-wrap"
              @mouseenter="showDetailsTooltip($event, row)"
              @mouseleave="hideDetailsTooltip"
            >
              <div class="details-badges">
                <span
                  v-for="badge in detailBadges(row)"
                  :key="badge.id"
                  class="detail-badge border-radius"
                >{{ badge.text }}</span>
              </div>
            </div>
            <span v-else class="details-muted">—</span>
          </template>
          </settings-table>
        </div>
        <div v-if="totalPages > 1" class="pagination">
          <button
            type="button"
            class="button button--outline"
            :disabled="loading || currentPage <= 1"
            @click="goToPage(currentPage - 1)"
          >
            {{ t("general.previous") }}
          </button>
          <span class="page-label">{{ t("tools.activityViewer.pageOf", { page: currentPage, pages: totalPages }) }}</span>
          <button
            type="button"
            class="button button--outline"
            :disabled="loading || currentPage >= totalPages"
            @click="goToPage(currentPage + 1)"
          >
            {{ t("general.next") }}
          </button>
        </div>
      </div>

      <div v-else-if="showChartPanel" class="results-chart">
        <div class="results-stats">
          <span>{{ t("tools.activityViewer.totalEvents", { suffix: ": " }) }}<strong>{{ totalEventCount }}</strong></span>
        </div>
        <div class="chart-panel border-radius">
          <canvas
            :key="chartMountKey"
            ref="chartCanvas"
            :aria-label="chartAriaLabel"
          />
        </div>
      </div>

      <div v-else-if="viewType !== 'table' && !loading" class="results-empty">
        <StatusMessage class="lonely-message" />
        <p class="results-empty-hint">{{ t("files.lonely") }}</p>
      </div>
    </section>
  </div>
</template>

<script>
import {
  ArcElement,
  BarController,
  BarElement,
  CategoryScale,
  Chart,
  Legend,
  LineController,
  LineElement,
  LinearScale,
  PieController,
  PointElement,
  Title,
  Tooltip,
  Filler,
} from "chart.js";
import { getObjectProperty } from "@/utils/object.js";
import {
  filterEventTypesForScope,
  formatEventTypeQueryValue,
  formatActivityViewerQueryString,
  normalizeEventTypeQueryValue,
} from "@/utils/activityViewerQuery.js";

function queryValuePresent(value) {
  return value !== undefined && value !== null;
}

function queryParamString(query, key) {
  const value = getObjectProperty(query, key);
  if (!queryValuePresent(value)) {
    return "";
  }
  if (key === "eventType") {
    return formatEventTypeQueryValue(normalizeEventTypeQueryValue(value));
  }
  return String(value);
}

const FILE_EVENT_TYPES = [
  "download",
  "move",
  "copy",
  "rename",
  "upload",
  "fileModify",
  "delete",
  "bulkDelete",
  "archive",
  "unarchive",
];

const ACCESS_EVENT_TYPES = [
  "accessCreate",
  "accessUpdate",
  "accessDelete",
];

const QUOTA_EVENT_TYPES = [
  "quotaCreate",
  "quotaUpdate",
  "quotaDelete",
];

const SHARE_EVENT_TYPES = [
  "shareCreate",
  "shareUpdate",
  "shareDelete",
];

const AUTH_EVENT_TYPES = [
  "login",
  "logout",
  "signup",
  "passkeyRegister",
  "passkeyDelete",
  "tokenCreate",
  "tokenDelete",
];

const TOOL_EVENT_TYPES = [
  "duplicateFinder",
];

const ADMIN_EVENT_TYPES = [
  "userCreate",
  "userUpdate",
  "userDelete",
];

const EVENT_TYPES = [
  ...FILE_EVENT_TYPES,
  ...ACCESS_EVENT_TYPES,
  ...QUOTA_EVENT_TYPES,
  ...SHARE_EVENT_TYPES,
  ...AUTH_EVENT_TYPES,
  ...TOOL_EVENT_TYPES,
  ...ADMIN_EVENT_TYPES,
];

const CHART_COLORS = [
  "#4e79a7",
  "#f28e2b",
  "#e15759",
  "#76b7b2",
  "#59a14f",
  "#edc948",
  "#b07aa1",
  "#ff9da7",
  "#9c755f",
  "#bab0ac",
];

function hexToRgba(hex, alpha) {
  const normalized = hex.replace("#", "");
  const r = Number.parseInt(normalized.slice(0, 2), 16);
  const g = Number.parseInt(normalized.slice(2, 4), 16);
  const b = Number.parseInt(normalized.slice(4, 6), 16);
  return `rgba(${r}, ${g}, ${b}, ${alpha})`;
}

function cssColorWithAlpha(color, alpha) {
  const trimmed = (color || "").trim();
  if (!trimmed) {
    return `rgba(128, 128, 128, ${alpha})`;
  }
  if (trimmed.startsWith("rgba(")) {
    return trimmed.replace(/,\s*[\d.]+\)$/, `, ${alpha})`);
  }
  if (trimmed.startsWith("rgb(")) {
    return trimmed.replace("rgb(", "rgba(").replace(")", `, ${alpha})`);
  }
  if (trimmed.startsWith("#")) {
    return hexToRgba(trimmed, alpha);
  }
  return trimmed;
}

function chartThemeStyles() {
  const themeEl = document.querySelector("#main") || document.body;
  return getComputedStyle(themeEl);
}

function truncateChartLabel(text, max = 16) {
  if (!text || text.length <= max) {
    return text || "";
  }
  return `${text.slice(0, max - 1)}…`;
}

const pieSliceLabelsPlugin = {
  id: "activityPieSliceLabels",
  afterDatasetDraw(chart, args) {
    if (chart.config.type !== "pie") {
      return;
    }

    const { ctx } = chart;
    if (!ctx) {
      return;
    }
    const dataset = chart.data.datasets[args.index];
    const labels = chart.data.labels || [];
    const total = dataset.data.reduce((sum, value) => sum + Number(value || 0), 0);
    if (total <= 0) {
      return;
    }

    for (const [index, arc] of args.meta.data.entries()) {
      const value = Number(dataset.data.at(index) || 0);
      if (value <= 0) {
        continue;
      }

      const percentage = (value / total) * 100;
      if (percentage < 3.5) {
        continue;
      }

      const { x, y } = arc.tooltipPosition();
      const label = truncateChartLabel(String(labels.at(index) || ""), 14);
      const valueLine = `${value} (${percentage.toFixed(1)}%)`;

      ctx.save();
      ctx.textAlign = "center";
      ctx.textBaseline = "middle";
      ctx.fillStyle = "#ffffff";
      ctx.shadowColor = "rgba(0, 0, 0, 0.5)";
      ctx.shadowBlur = 4;
      ctx.font = "600 11px system-ui, -apple-system, sans-serif";
      if (label) {
        ctx.fillText(label, x, y - 9);
      }
      ctx.font = "500 10px system-ui, -apple-system, sans-serif";
      ctx.fillText(valueLine, x, label ? y + 8 : y);
      ctx.restore();
    }
  },
};

Chart.register(
  BarController,
  BarElement,
  LineController,
  LineElement,
  PointElement,
  PieController,
  ArcElement,
  CategoryScale,
  LinearScale,
  Title,
  Tooltip,
  Legend,
  Filler,
  pieSliceLabelsPlugin,
);

const TIME_SERIES_VIEWS = new Set(["chart", "line"]);

const VALID_RANGES = new Set(["1h", "24h", "7d", "30d", "custom"]);

const VALID_VIEWS = new Set(["table", "chart", "line", "pie", "summary"]);

const VALID_INTERVALS = new Set(["minute", "hour", "day"]);

const VALID_SPLITS = new Set(["eventType", "user", "none"]);

const VALID_SCOPES = new Set(["all", "files", "access", "quotas", "shares"]);

const ANONYMOUS_USERNAME = "anonymous";

const ACTIVITY_QUERY_KEYS = [
  "range",
  "scope",
  "from",
  "to",
  "eventType",
  "username",
  "source",
  "path",
  "pathGlob",
  "shareSource",
  "sharePath",
  "shareHash",
  "view",
  "interval",
  "splitBy",
  "page",
  "rows",
];
</script>

<script setup vapor>
import { computed, nextTick, onBeforeUnmount, onMounted, ref, useTemplateRef, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useI18n } from "@/i18n/index.ts";
import { toolsApi, usersApi } from "@/api/index.js";
import ActivityDetailsInfo from "@/components/tools/ActivityDetailsInfo.vue";
import ActivityTableValueCell from "@/components/tools/ActivityTableValueCell.vue";
import SettingsTable from "@/components/settings/Table.vue";
import Errors from "@/views/Errors.vue";
import {
  hideInteractiveTooltip,
  showHoverComponentTooltip,
} from "@/utils/tooltipHelp.js";
import { getters, mutations, state } from "@/store/index.ts";
import i18n, { toStandardLocale } from "@/i18n/index.ts";
import {
  buildActivityDetailBadges,
  activityEventLabel,
  activityEventTypeBadgeClass,
  activityTokenDisplay,
  activityChartTitle,
  hasActivityDetails,
  normalizeActivityTableRow,
  ACTIVITY_OPTIONAL_ROW_KEYS,
  parseActivityRowsParam,
  formatActivityRowsParam,
  optionalColumnsFromRowsState,
  rowsStateFromOptionalColumns,
  allOptionalColumnsSelected,
  formatOptionalColumnsParam,
} from "@/utils/activityDetails.js";
import {
  generateActivityTimeline,
  activityBucketLookup,
  chartAxisMaxTicks,
  chartBarLayout,
  clampActivityChartInterval,
  activityChartIntervalAllowed,
} from "@/utils/activityChartTime.js";
import { formatTimestamp } from "@/utils/moment.ts";
import ExpandDropdown from "@/components/settings/ExpandDropdown.vue";
import SharePickerButton from "@/components/tools/SharePickerButton.vue";
import PathPickerButton from "@/components/files/PathPickerButton.vue";
import { globalVars } from "@/utils/constants.ts";
import StatusMessage from "@/components/StatusMessage.vue";

const { t } = useI18n();
const route = useRoute();
const router = useRouter();
const chartCanvasRef = useTemplateRef("chartCanvas");

const loading = ref(false);
const error = ref(null);
const items = ref([]);
const totalEvents = ref(0);
const statsBuckets = ref([]);
const viewType = ref("table");
const activityScope = ref("all");
const timePreset = ref("24h");
const customFrom = ref("");
const customTo = ref("");
const selectedEventTypes = ref([]);
const selectedUsername = ref("");
const anonymousUsername = ref(ANONYMOUS_USERNAME);
const filterSource = ref("");
const filterPath = ref("");
const filterPathGlob = ref("");
const filterShareHash = ref("");
const filePathFilterMode = ref("picker");
const chartInterval = ref("hour");
const splitBy = ref("eventType");
const currentPage = ref(1);
const totalPages = ref(1);
const users = ref([]);
const chart = ref(null);
const chartMountKey = ref(0);
const chartRenderToken = ref(0);
const isInitializing = ref(true);
const skipNextRouteQuerySync = ref(false);
const loadRequestId = ref(0);
const loadDebounceTimer = ref(null);
const selectedOptionalColumns = ref([...ACTIVITY_OPTIONAL_ROW_KEYS]);

const visibleEventTypes = computed(() => {
  if (activityScope.value === "files") return FILE_EVENT_TYPES;
  if (activityScope.value === "access") return ACCESS_EVENT_TYPES;
  if (activityScope.value === "quotas") return QUOTA_EVENT_TYPES;
  if (activityScope.value === "shares") return [...SHARE_EVENT_TYPES, "download"];
  return EVENT_TYPES;
});

const showEventTypeFilter = computed(() => activityScope.value === "all");

const showFileFilters = computed(() => activityScope.value === "files"
  || activityScope.value === "access"
  || activityScope.value === "quotas");

const showShareFilters = computed(() => activityScope.value === "shares");
const isMobile = computed(() => getters.isMobile());
const showUserFilter = computed(() => state.user?.permissions?.admin === true);
const isDarkMode = computed(() => getters.isDarkMode());
const sourceNames = computed(() => Object.keys(state.sources?.info || {}).sort());

const activityScopeOptions = computed(() => ["all", "files", "access", "quotas", "shares"].map((scope) => ({
  value: scope,
  label: activityScopeLabel(scope),
})));

const timePresetOptions = computed(() => [
  { value: "1h", label: t("tools.activityViewer.last1h") },
  { value: "24h", label: t("tools.activityViewer.last24h") },
  { value: "7d", label: t("tools.activityViewer.last7d") },
  { value: "30d", label: t("tools.activityViewer.last30d") },
  { value: "custom", label: t("tools.activityViewer.customRange") },
]);

const usernameOptions = computed(() => [
  { value: "", label: t("general.allUsers") },
  { value: anonymousUsername.value, label: t("general.anonymous") },
  ...users.value.map((user) => ({
    value: user.username,
    label: user.username,
  })),
]);

const viewTypeOptions = computed(() => [
  { value: "chart", label: t("tools.activityViewer.chartView") },
  { value: "line", label: t("tools.activityViewer.lineView") },
  { value: "pie", label: t("tools.activityViewer.pieView") },
  { value: "summary", label: t("tools.activityViewer.summaryView") },
  { value: "table", label: t("tools.activityViewer.tableView") },
]);

const eventTypeOptions = computed(() => visibleEventTypes.value.map((eventType) => ({
  value: eventType,
  label: eventTypeLabel(eventType),
})));

const chartIntervalOptions = computed(() => [
  {
    value: "minute",
    label: chartIntervalDisplayLabel("minute"),
    disabled: !chartIntervalAllowed.value.minute,
  },
  {
    value: "hour",
    label: chartIntervalDisplayLabel("hour"),
    disabled: !chartIntervalAllowed.value.hour,
  },
  {
    value: "day",
    label: chartIntervalDisplayLabel("day"),
  },
]);

const splitByOptions = computed(() => {
  const options = [
    { value: "eventType", label: t("tools.activityViewer.eventType") },
  ];
  if (showUserFilter.value) {
    options.push({ value: "user", label: t("general.user") });
  }
  if (showTimeSeriesOptions.value) {
    options.push({
      value: "none",
      label: t("tools.activityViewer.splitByTotal"),
    });
  }
  return options;
});

const filePathFilterModeOptions = computed(() => [
  { value: "picker", label: t("general.browse") },
  { value: "glob", label: t("tools.activityViewer.pathFilterPattern") },
]);

const filterSourceOptions = computed(() => [
  { value: "", label: t("general.allSources") },
  ...sourceNames.value.map((name) => ({ value: name, label: name })),
]);

const optionalTableColumnOptions = computed(() => ACTIVITY_OPTIONAL_ROW_KEYS.map((key) => ({
  value: key,
  label: optionalRowLabel(key),
})));

const tableColumnsPlaceholder = computed(() => t("tools.activityViewer.tableColumns"));
const showChartOptions = computed(() => viewType.value !== "table");
const showTimeSeriesOptions = computed(() => TIME_SERIES_VIEWS.has(viewType.value));

const effectiveInterval = computed(() => {
  if (!showTimeSeriesOptions.value) {
    return "none";
  }
  const range = queryRange.value.to - queryRange.value.from;
  return clampActivityChartInterval(chartInterval.value, range);
});

const chartIntervalAllowed = computed(() => {
  const range = queryRange.value.to - queryRange.value.from;
  return activityChartIntervalAllowed(range);
});

const tableColumns = computed(() => {
  const cols = [
    {
      key: "createdAt",
      label: t("time.time"),
      sortable: true,
      sortFn: (a, b) => (a.createdAt || 0) - (b.createdAt || 0),
    },
    {
      key: "username",
      label: t("general.username"),
      sortable: true,
    },
    {
      key: "eventType",
      label: t("tools.activityViewer.eventType"),
      sortable: true,
    },
  ];
  const optionalDefs = {
    source: {
      key: "source",
      label: t("general.source"),
      sortable: true,
    },
    path: {
      key: "path",
      label: t("general.path"),
      sortable: true,
    },
    shareHash: {
      key: "shareHash",
      label: t("general.hash"),
      sortable: true,
    },
    tokenName: {
      key: "tokenDisplay",
      label: t("prompts.token"),
      sortable: true,
    },
    details: {
      key: "details",
      label: t("general.details"),
      sortable: false,
    },
    ipAddress: {
      key: "ipAddress",
      label: t("general.ipAddress"),
      sortable: true,
    },
  };
  const enabled = new Set(selectedOptionalColumns.value);
  if (enabled.has("source")) cols.push(optionalDefs.source);
  if (enabled.has("path")) cols.push(optionalDefs.path);
  if (enabled.has("shareHash")) cols.push(optionalDefs.shareHash);
  if (enabled.has("tokenName")) cols.push(optionalDefs.tokenName);
  if (enabled.has("details")) cols.push(optionalDefs.details);
  if (enabled.has("ipAddress")) cols.push(optionalDefs.ipAddress);
  return cols;
});

const queryRange = computed(() => {
  const now = Math.floor(Date.now() / 1000);
  if (timePreset.value === "1h") {
    return { from: now - 3600, to: now };
  }
  if (timePreset.value === "24h") {
    return { from: now - 86400, to: now };
  }
  if (timePreset.value === "7d") {
    return { from: now - 7 * 86400, to: now };
  }
  if (timePreset.value === "30d") {
    return { from: now - 30 * 86400, to: now };
  }
  const fromRaw = customFrom.value ? Math.floor(new Date(customFrom.value).getTime() / 1000) : now - 86400;
  const toRaw = customTo.value ? Math.floor(new Date(customTo.value).getTime() / 1000) : now;
  const from = Number.isFinite(fromRaw) ? fromRaw : now - 86400;
  const to = Number.isFinite(toRaw) ? toRaw : now;
  return { from, to };
});

const filterParams = computed(() => {
  const params = {
    ...queryRange.value,
    scope: activityScope.value,
    limit: 500,
    page: currentPage.value,
  };
  if (selectedEventTypes.value.length > 0) {
    params.eventType = formatEventTypeQueryValue(selectedEventTypes.value);
  }
  if (showUserFilter.value && selectedUsername.value) {
    params.username = selectedUsername.value;
  }
  if (showFileFilters.value) {
    if (filePathFilterMode.value === "picker") {
      if (filterSource.value) {
        params.source = filterSource.value;
      }
      if (filterPath.value && filterPath.value !== "/") {
        params.path = filterPath.value;
      }
    } else if (filterSource.value) {
      params.source = filterSource.value;
      if (filterPathGlob.value) {
        params.pathGlob = filterPathGlob.value;
      }
    }
  } else if (activityScope.value === "shares") {
    if (filterSource.value) {
      params.source = filterSource.value;
    }
    if (filterPath.value && filterPath.value !== "/") {
      params.path = filterPath.value;
    }
  }
  if (showShareFilters.value && filterShareHash.value) {
    params.shareHash = filterShareHash.value;
  }
  if (viewType.value !== "table") {
    params.interval = effectiveInterval.value;
    params.splitBy = splitBy.value;
  }
  return params;
});

const hasResults = computed(() => viewType.value === "table" ? items.value.length > 0 : hasChartData.value);
const hasChartData = computed(() => (statsBuckets.value || []).some((b) => b.count > 0));
const showChartPanel = computed(() => viewType.value !== "table" && !loading.value && hasChartData.value);
const totalEventCount = computed(() => (statsBuckets.value || []).reduce((sum, b) => sum + b.count, 0));
const chartAriaLabel = computed(() => viewTypeOptions.value.find((option) => option.value === viewType.value)?.label ?? "");
const chartTitle = computed(() => activityChartTitle({ viewType: viewType.value, splitBy: splitBy.value }));

function formatTime(ts) {
  return formatTimestamp(ts * 1000);
}

function destroyChartInstance() {
  const instance = chart.value;
  chart.value = null;
  if (!instance) {
    return;
  }
  try {
    instance.stop();
  } catch {
    // Chart may already be torn down.
  }
  try {
    instance.destroy();
  } catch {
    // Ignore destroy errors during rapid view switches.
  }
}

function destroyChart() {
  chartRenderToken.value += 1;
  destroyChartInstance();
  chartMountKey.value += 1;
}

function scheduleChartRender() {
  const token = ++chartRenderToken.value;
  void nextTick().then(() => {
    requestAnimationFrame(() => {
      if (!isCurrentChartRenderToken(token)) {
        return;
      }
      renderChart();
    });
  });
}

function isCurrentChartRenderToken(token) {
  return chartRenderToken.value === token;
}

function onScopeChange() {
  if (!eventTypesAllowed(selectedEventTypes.value)) {
    selectedEventTypes.value = filterEventTypesForScope(
      selectedEventTypes.value,
      visibleEventTypes.value,
    );
  }
  if (activityScope.value === "files" || activityScope.value === "all" || activityScope.value === "access" || activityScope.value === "quotas") {
    filterShareHash.value = "";
  }
  if (activityScope.value === "shares") {
    filterSource.value = "";
    filterPath.value = "";
    filterPathGlob.value = "";
  }
  resetPageAndLoad();
  if (!isInitializing.value) {
    updateUrl();
  }
}

function onTimePresetChange() {
  if (timePreset.value === "1h" && TIME_SERIES_VIEWS.has(viewType.value)) {
    chartInterval.value = "minute";
  }
  clampChartInterval();
  if (timePreset.value !== "custom") {
    resetPageAndLoad();
    if (!isInitializing.value) {
      updateUrl();
    }
  }
}

function clampChartInterval() {
  return syncChartIntervalToRange();
}

function syncChartIntervalToRange() {
  const range = queryRange.value.to - queryRange.value.from;
  const clamped = clampActivityChartInterval(chartInterval.value, range);
  if (clamped === chartInterval.value) {
    return false;
  }
  chartInterval.value = clamped;
  return true;
}

function resetPageAndLoad() {
  currentPage.value = 1;
  void loadData();
}

function debouncedResetPageAndLoad() {
  clearTimeout(loadDebounceTimer.value);
  loadDebounceTimer.value = setTimeout(() => {
    resetPageAndLoad();
  }, 350);
}

function goToPage(page) {
  if (page < 1 || page > totalPages.value) return;
  currentPage.value = page;
  void loadData();
  updateUrl();
}

function routeQueryChanged(newQuery = {}, oldQuery = {}) {
  return ACTIVITY_QUERY_KEYS.some((key) => {
    return queryParamString(newQuery, key) !== queryParamString(oldQuery, key);
  });
}

function inferActivityScopeFromQuery(query) {
  if (queryValuePresent(query.shareSource)
    || queryValuePresent(query.sharePath)
    || queryValuePresent(query.shareHash)) {
    return "shares";
  }
  const eventTypes = normalizeEventTypeQueryValue(query.eventType);
  if (eventTypes.some((type) => ACCESS_EVENT_TYPES.includes(type))) {
    return "access";
  }
  if (eventTypes.some((type) => QUOTA_EVENT_TYPES.includes(type))) {
    return "quotas";
  }
  if (queryValuePresent(query.source)
    || queryValuePresent(query.path)
    || queryValuePresent(query.pathGlob)) {
    return "files";
  }
  return null;
}

async function applyRouteQuery() {
  initializeFromQuery();
  clampChartInterval();
  await loadData();
}

function fetchAdminUsers() {
  if (!showUserFilter.value) {
    users.value = [];
    return Promise.resolve();
  }
  return usersApi.getAllUsers()
    .then((localUsers) => {
      users.value = localUsers;
    })
    .catch(() => {
      users.value = [];
    });
}

function initializeFromQuery() {
  const query = route.query;

  if (queryValuePresent(query.range) && VALID_RANGES.has(String(query.range))) {
    timePreset.value = String(query.range);
  }
  if (queryValuePresent(query.scope) && VALID_SCOPES.has(String(query.scope))) {
    activityScope.value = String(query.scope);
  } else {
    const inferredScope = inferActivityScopeFromQuery(query);
    if (inferredScope) {
      activityScope.value = inferredScope;
    }
  }
  if (queryValuePresent(query.from)) {
    customFrom.value = String(query.from);
  }
  if (queryValuePresent(query.to)) {
    customTo.value = String(query.to);
  }
  if (queryValuePresent(query.eventType)) {
    selectedEventTypes.value = parseEventTypesFromQuery(query.eventType);
  } else {
    selectedEventTypes.value = [];
  }
  if (showUserFilter.value && queryValuePresent(query.username)) {
    selectedUsername.value = String(query.username);
  } else {
    selectedUsername.value = "";
  }
  if (queryValuePresent(query.source)) {
    filterSource.value = String(query.source);
  }
  if (queryValuePresent(query.path)) {
    filterPath.value = String(query.path);
  }
  if (queryValuePresent(query.pathGlob)) {
    filterPathGlob.value = String(query.pathGlob);
    filePathFilterMode.value = "glob";
  }
  if (queryValuePresent(query.shareHash)) {
    filterShareHash.value = String(query.shareHash);
  }
  if (queryValuePresent(query.view) && VALID_VIEWS.has(String(query.view))) {
    viewType.value = String(query.view);
  }
  if (queryValuePresent(query.interval) && VALID_INTERVALS.has(String(query.interval))) {
    chartInterval.value = String(query.interval);
  }
  if (queryValuePresent(query.splitBy) && VALID_SPLITS.has(String(query.splitBy))) {
    const split = String(query.splitBy);
    if (split === "user" && !showUserFilter.value) {
      splitBy.value = "eventType";
    } else {
      splitBy.value = split;
    }
  }
  clampUserFiltersForRole();
  if (queryValuePresent(query.page)) {
    const page = Number.parseInt(query.page, 10);
    if (!Number.isNaN(page) && page >= 1) {
      currentPage.value = page;
    }
  }
  const enabledRows = parseActivityRowsParam(query.rows);
  selectedOptionalColumns.value = optionalColumnsFromRowsState(enabledRows);
}

function updateUrl() {
  if (!route.path.startsWith("/tools/activityViewer")) return;

  void nextTick().then(async () => {
    const query = {};

    if (timePreset.value !== "24h") {
      query.range = timePreset.value;
    }
    if (activityScope.value !== "all") {
      query.scope = activityScope.value;
    }
    if (timePreset.value === "custom") {
      if (customFrom.value) query.from = customFrom.value;
      if (customTo.value) query.to = customTo.value;
    }
    const eventType = formatEventTypeQueryValue(selectedEventTypes.value);
    if (eventType) {
      query.eventType = eventType;
    }
    if (showUserFilter.value && selectedUsername.value) {
      query.username = selectedUsername.value;
    }
    if (showFileFilters.value) {
      if (filePathFilterMode.value === "picker") {
        if (filterSource.value) {
          query.source = filterSource.value;
        }
        if (filterPath.value && filterPath.value !== "/") {
          query.path = filterPath.value;
        }
      } else {
        if (filterSource.value) {
          query.source = filterSource.value;
        }
        if (filterPathGlob.value) {
          query.pathGlob = filterPathGlob.value;
        }
      }
    } else if (activityScope.value === "shares") {
      if (filterSource.value) {
        query.source = filterSource.value;
      }
      if (filterPath.value && filterPath.value !== "/") {
        query.path = filterPath.value;
      }
    }
    if (showShareFilters.value && filterShareHash.value) {
      query.shareHash = filterShareHash.value;
    }
    if (viewType.value !== "table") {
      query.view = viewType.value;
    }
    if (viewType.value !== "table" && chartInterval.value !== "hour") {
      query.interval = chartInterval.value;
    }
    if (viewType.value !== "table" && splitBy.value !== "eventType") {
      const includeSplit = splitBy.value === "none"
        || (splitBy.value === "user" && showUserFilter.value);
      if (includeSplit) {
        query.splitBy = splitBy.value;
      }
    }
    if (viewType.value === "table" && currentPage.value > 1) {
      query.page = String(currentPage.value);
    }
    if (viewType.value === "table" && !allOptionalColumnsSelected(selectedOptionalColumns.value)) {
      const rows = formatOptionalColumnsParam(selectedOptionalColumns.value);
      if (rows) {
        query.rows = rows;
      }
    }

    const newQueryString = formatActivityViewerQueryString(query);
    const currentQuery = route.query || {};
    const filteredEntries = Object.entries(currentQuery)
      .filter(([_, value]) => value !== null && value !== undefined)
      .map(([key, value]) => [key, String(value)]);
    const currentQueryString = formatActivityViewerQueryString(
      Object.fromEntries(filteredEntries),
    );

    if (newQueryString !== currentQueryString) {
      skipNextRouteQuerySync.value = true;
      try {
        await router.replace({
          path: route.path,
          query: Object.keys(query).length > 0 ? query : undefined,
        });
      } catch {
        skipNextRouteQuerySync.value = false;
      }
    }
  });
}

function openEventDetails(row) {
  mutations.showPrompt({
    name: "ActivityEventDetails",
    props: { row },
  });
}

function detailBadges(row) {
  return buildActivityDetailBadges(row);
}

function hasRowDetails(row) {
  return hasActivityDetails(row);
}

function showDetailsTooltip(event, row) {
  showHoverComponentTooltip({
    component: ActivityDetailsInfo,
    componentProps: {
      row,
      eventLabel: eventTypeLabel(row.eventType),
    },
    event,
    width: "22rem",
  });
}

function hideDetailsTooltip() {
  hideInteractiveTooltip();
}

function chartTheme() {
  const root = chartThemeStyles();
  const text = root.getPropertyValue("--textPrimary").trim() || "#333333";
  const textMuted = root.getPropertyValue("--textSecondary").trim() || "#666666";
  const divider = root.getPropertyValue("--divider").trim() || "lightgray";
  const surface = root.getPropertyValue("--surfacePrimary").trim()
    || root.getPropertyValue("--background").trim()
    || "#ffffff";
  return {
    text,
    textMuted,
    divider,
    surface,
    gridLine: cssColorWithAlpha(textMuted, 0.15),
    tooltipBg: surface,
  };
}

function chartPluginOptions(theme, { title = "", showLegend = true, tooltipCallbacks = null } = {}) {
  const tooltip = {
    backgroundColor: theme.tooltipBg,
    titleColor: theme.text,
    bodyColor: theme.text,
    borderColor: theme.divider,
    borderWidth: 1,
    padding: 12,
    cornerRadius: 10,
    displayColors: true,
    titleFont: { family: '"Roboto", sans-serif' },
    bodyFont: { family: '"Roboto", sans-serif' },
  };
  if (tooltipCallbacks) {
    tooltip.callbacks = tooltipCallbacks;
  }
  return {
    legend: showLegend
      ? {
          position: "bottom",
          labels: {
            boxWidth: 12,
            boxHeight: 12,
            padding: 18,
            color: theme.text,
            font: { size: 12, weight: "500", family: '"Roboto", sans-serif' },
            usePointStyle: true,
            pointStyle: "circle",
          },
        }
      : { display: false },
    title: {
      display: Boolean(title),
      text: title,
      color: theme.text,
      font: { size: 15, weight: "600", family: '"Roboto", sans-serif' },
      padding: { top: 4, bottom: 18 },
      align: "start",
    },
    tooltip,
  };
}

function pieChartPluginOptions(theme, { title = "", totalCount = 0 } = {}) {
  const formatShare = (value) => {
    const count = Number(value) || 0;
    if (totalCount <= 0) {
      return "0%";
    }
    return `${Math.round((count / totalCount) * 100)}%`;
  };
  const base = chartPluginOptions(theme, {
    title,
    tooltipCallbacks: {
      label(context) {
        const value = Number(context.raw || 0);
        return `${value} (${formatShare(value)})`;
      },
    },
  });
  return {
    ...base,
    legend: {
      position: "bottom",
      labels: {
        boxWidth: 12,
        boxHeight: 12,
        padding: 18,
        color: theme.text,
        font: { size: 12, weight: "500", family: '"Roboto", sans-serif' },
        usePointStyle: true,
        pointStyle: "circle",
        generateLabels(chart) {
          const dataset = chart.data.datasets[0];
          return chart.getDatasetMeta(0).data.map((_arc, index) => {
            const value = Number(dataset.data[index] || 0);
            const text = `${chart.data.labels[index]} (${formatShare(value)})`;
            return {
              text,
              fillStyle: dataset.backgroundColor[index],
              strokeStyle: dataset.borderColor[index],
              lineWidth: dataset.borderWidth,
              hidden: !chart.getDataVisibility(index),
              fontColor: theme.text,
              index,
            };
          });
        },
      },
    },
  };
}

function stackedBarBorderRadius(ctx, barRadius, stacked) {
  const { chart, datasetIndex, dataIndex } = ctx;
  const value = Number(chart.data.datasets[datasetIndex].data[dataIndex] || 0);
  if (value <= 0) {
    return 0;
  }
  const topOnly = { topLeft: barRadius, topRight: barRadius, bottomLeft: 0, bottomRight: 0 };
  if (!stacked) {
    return topOnly;
  }
  const datasets = chart.data.datasets;
  let topIndex = -1;
  for (let i = datasets.length - 1; i >= 0; i -= 1) {
    if (Number(datasets[i].data[dataIndex] || 0) > 0) {
      topIndex = i;
      break;
    }
  }
  return datasetIndex === topIndex ? topOnly : 0;
}

function axisScaleOptions(theme, { stacked = false, beginAtZero = true, bucketCount = 0 } = {}) {
  return {
    x: {
      stacked,
      border: { display: false },
      grid: { display: false },
      ticks: {
        color: theme.textMuted,
        font: { size: 11, family: '"Roboto", sans-serif' },
        maxRotation: 45,
        padding: 8,
        autoSkip: true,
        maxTicksLimit: bucketCount > 0 ? chartAxisMaxTicks(bucketCount) : 12,
      },
    },
    y: {
      stacked,
      beginAtZero,
      border: { display: false },
      grid: {
        color: theme.gridLine,
        drawBorder: false,
        lineWidth: 1,
      },
      ticks: {
        precision: 0,
        color: theme.textMuted,
        font: { size: 11, family: '"Roboto", sans-serif' },
        padding: 8,
      },
    },
  };
}

function createLineFillGradient(ctx, color, height) {
  const gradient = ctx.createLinearGradient(0, 0, 0, height || 400);
  gradient.addColorStop(0, hexToRgba(color, 0.28));
  gradient.addColorStop(1, hexToRgba(color, 0.02));
  return gradient;
}

async function loadData() {
  if (viewType.value !== "table" && syncChartIntervalToRange()) {
    return;
  }
  const requestId = ++loadRequestId.value;
  chartRenderToken.value += 1;
  destroyChartInstance();
  loading.value = true;
  error.value = null;
  try {
    if (viewType.value === "table") {
      const listRes = await toolsApi.activityList(filterParams.value);
      if (requestId !== loadRequestId.value) return;
      items.value = (listRes.items || []).map((row) => {
        const normalized = normalizeActivityTableRow(row);
        return {
          ...normalized,
          tokenDisplay: activityTokenDisplay(normalized),
        };
      });
      totalEvents.value = listRes.total || 0;
      totalPages.value = listRes.totalPages || 1;
      currentPage.value = listRes.page || currentPage.value;
      statsBuckets.value = [];
    } else {
      const statsRes = await toolsApi.activityGrouped(filterParams.value);
      if (requestId !== loadRequestId.value) return;
      statsBuckets.value = statsRes.buckets || [];
      items.value = [];
      totalEvents.value = 0;
    }
  } catch (e) {
    if (requestId !== loadRequestId.value) return;
    error.value = e;
    if (viewType.value !== "table") {
      statsBuckets.value = [];
    }
  } finally {
    if (requestId === loadRequestId.value) {
      loading.value = false;
      if (showChartPanel.value) {
        scheduleChartRender();
      }
    }
  }
}

function exportCsv() {
  const params = { ...filterParams.value };
  delete params.interval;
  delete params.splitBy;
  delete params.groupBy;
  const rows = formatActivityRowsParam(rowsStateFromOptionalColumns(selectedOptionalColumns.value));
  if (rows) {
    params.rows = rows;
  }
  const url = toolsApi.activityExportUrl(params);
  const a = document.createElement("a");
  a.href = url;
  a.download = "";
  a.rel = "noopener noreferrer";
  document.body.appendChild(a);
  a.click();
  a.remove();
}

function chartLocale() {
  return toStandardLocale(i18n.global.locale.value);
}

function formatAxisLabelForSpan(date, spanSec, interval, locale) {
  if (spanSec <= 3600) {
    return new Intl.DateTimeFormat(locale, {
      hour: "numeric",
      minute: "2-digit",
    }).format(date);
  }
  if (spanSec <= 2 * 86400) {
    if (interval === "day") {
      return new Intl.DateTimeFormat(locale, {
        month: "short",
        day: "numeric",
      }).format(date);
    }
    return new Intl.DateTimeFormat(locale, {
      month: "short",
      day: "numeric",
      hour: "numeric",
    }).format(date);
  }
  if (spanSec <= 14 * 86400) {
    return new Intl.DateTimeFormat(locale, {
      weekday: "short",
      month: "short",
      day: "numeric",
    }).format(date);
  }
  return new Intl.DateTimeFormat(locale, {
    month: "short",
    day: "numeric",
    year: "numeric",
  }).format(date);
}

function colorForIndex(idx) {
  return CHART_COLORS[idx % CHART_COLORS.length];
}

function colorForSeriesKey(_seriesKey, idx) {
  return colorForIndex(idx);
}

function bucketSeriesKey(bucket) {
  return bucket.seriesKey || bucket.eventType || "total";
}

function seriesDisplayLabel(seriesKey, buckets) {
  if (splitBy.value === "user") {
    const match = buckets.find((b) => bucketSeriesKey(b) === seriesKey);
    return match?.seriesLabel || seriesKey;
  }
  if (seriesKey === "total") {
    return t("tools.activityViewer.totalEvents");
  }
  return eventTypeLabel(seriesKey);
}

function formatBucketLabel(bucketTs) {
  const n = Number(bucketTs);
  if (n === 0) {
    return t("tools.activityViewer.ungrouped");
  }

  const date = new Date(n * 1000);
  const locale = chartLocale();
  const interval = effectiveInterval.value;

  if (timePreset.value === "custom") {
    const span = queryRange.value.to - queryRange.value.from;
    return formatAxisLabelForSpan(date, span, interval, locale);
  }

  if (timePreset.value === "1h") {
    return new Intl.DateTimeFormat(locale, {
      hour: "numeric",
      minute: "2-digit",
    }).format(date);
  }

  if (timePreset.value === "24h") {
    if (interval === "day") {
      return new Intl.DateTimeFormat(locale, {
        month: "short",
        day: "numeric",
      }).format(date);
    }
    if (interval === "minute") {
      return new Intl.DateTimeFormat(locale, {
        hour: "numeric",
        minute: "2-digit",
      }).format(date);
    }
    return new Intl.DateTimeFormat(locale, {
      hour: "numeric",
    }).format(date);
  }

  if (timePreset.value === "7d") {
    if (interval === "hour") {
      return new Intl.DateTimeFormat(locale, {
        weekday: "short",
        hour: "numeric",
      }).format(date);
    }
    return new Intl.DateTimeFormat(locale, {
      weekday: "short",
      month: "short",
      day: "numeric",
    }).format(date);
  }

  if (timePreset.value === "30d") {
    if (interval === "hour") {
      return new Intl.DateTimeFormat(locale, {
        month: "short",
        day: "numeric",
        hour: "numeric",
      }).format(date);
    }
    return new Intl.DateTimeFormat(locale, {
      month: "short",
      day: "numeric",
    }).format(date);
  }

  return formatTime(n);
}

function eventTypeLabel(eventType) {
  return activityEventLabel(eventType);
}

function eventTypeBadgeClass(eventType) {
  return activityEventTypeBadgeClass(eventType);
}

function activityScopeLabel(scope) {
  if (scope === "files") {
    return t("tools.activityViewer.scopeFiles");
  }
  if (scope === "access") {
    return t("tools.activityViewer.scopeAccess");
  }
  if (scope === "quotas") {
    return t("quotas.title");
  }
  if (scope === "shares") {
    return t("tools.activityViewer.scopeShares");
  }
  return t("tools.activityViewer.scopeAll");
}

function activityAllSharesLabel() {
  return t("general.allShares");
}

function chartIntervalDisplayLabel(interval) {
  if (interval === "minute") {
    return t("time.minute", { prefix: "1 " });
  }
  if (interval === "hour") {
    return t("time.hour", { prefix: "1 " });
  }
  if (interval === "day") {
    return t("time.day", { prefix: "1 " });
  }
  return interval;
}

function optionalRowLabel(key) {
  switch (key) {
    case "source":
      return t("general.source");
    case "path":
      return t("general.path");
    case "shareHash":
      return t("general.hash");
    case "tokenName":
      return t("prompts.token");
    case "details":
      return t("general.details");
    case "ipAddress":
      return t("general.ipAddress");
    default:
      return key;
  }
}

function clampUserFiltersForRole() {
  if (showUserFilter.value) {
    return;
  }
  selectedUsername.value = "";
  if (splitBy.value === "user") {
    splitBy.value = "eventType";
  }
}

function parseEventTypesFromQuery(eventType) {
  return filterEventTypesForScope(
    normalizeEventTypeQueryValue(eventType),
    visibleEventTypes.value,
  );
}

function eventTypesAllowed(value) {
  const types = Array.isArray(value)
    ? value
    : normalizeEventTypeQueryValue(value);
  if (types.length === 0) {
    return true;
  }
  return types.every((type) => visibleEventTypes.value.includes(type));
}

function buildTimeSeriesChart(canvas) {
  const buckets = statsBuckets.value || [];
  const interval = effectiveInterval.value;
  const { from, to } = queryRange.value;
  const timeline = generateActivityTimeline(from, to, interval);
  const timelineKeys = timeline.map(String);
  const seriesKeys = [...new Set(buckets.map((b) => bucketSeriesKey(b)))];
  const isLine = viewType.value === "line";
  const chartLabels = timeline.map((ts) => formatBucketLabel(ts));
  const theme = chartTheme();
  const ctx = canvas.getContext("2d");
  const chartHeight = canvas.parentElement?.clientHeight || 400;
  const chartWidth = canvas.parentElement?.clientWidth || 960;
  const lookup = activityBucketLookup(buckets, (row) => bucketSeriesKey(row));
  const stacked = splitBy.value !== "none" && !isLine;
  const barLayout = chartBarLayout(timeline.length, chartWidth);
  const barRadius = barLayout.barRadius;

  const datasets = seriesKeys.map((seriesKey, idx) => {
    const color = colorForSeriesKey(seriesKey, idx);
    const data = timelineKeys.map((bucketKey) => lookup.get(`${bucketKey}:${seriesKey}`) || 0);
    const label = seriesDisplayLabel(seriesKey, buckets);
    return isLine
      ? {
          label,
          data,
          borderColor: color,
          backgroundColor: ctx
            ? createLineFillGradient(ctx, color, chartHeight)
            : hexToRgba(color, 0.15),
          borderWidth: 2.5,
          pointBackgroundColor: color,
          pointBorderColor: theme.surface,
          pointBorderWidth: 2,
          pointRadius: data.map((value) => (value > 0 ? 4 : 0)),
          pointHoverRadius: 6,
          tension: 0.35,
          fill: true,
        }
      : {
          label,
          data,
          backgroundColor: hexToRgba(color, 0.88),
          borderColor: color,
          borderWidth: 1,
          borderRadius: (chartCtx) => stackedBarBorderRadius(chartCtx, barRadius, stacked),
          borderSkipped: false,
          minBarLength: 0,
          stack: stacked ? "activity" : undefined,
        };
  });

  const localChartTitle = chartTitle.value;
  return {
    type: isLine ? "line" : "bar",
    data: { labels: chartLabels, datasets },
    options: {
      responsive: true,
      maintainAspectRatio: false,
      interaction: { mode: "index", intersect: false },
      plugins: chartPluginOptions(theme, { title: localChartTitle }),
      datasets: {
        bar: {
          barPercentage: barLayout.barPercentage,
          categoryPercentage: barLayout.categoryPercentage,
        },
      },
      scales: axisScaleOptions(theme, { stacked, bucketCount: timeline.length }),
    },
  };
}

function buildDimensionTotals() {
  const totals = new Map();
  for (const b of statsBuckets.value || []) {
    const key = bucketSeriesKey(b);
    const label = seriesDisplayLabel(key, statsBuckets.value);
    const prev = totals.get(key);
    totals.set(key, {
      label,
      count: (prev?.count || 0) + b.count,
    });
  }
  return [...totals.entries()]
    .map(([key, { label, count }]) => ({ key, label, count }))
    .sort((a, b) => b.count - a.count);
}

function buildPieChart(_canvas) {
  const totals = buildDimensionTotals();
  const totalCount = totals.reduce((sum, entry) => sum + entry.count, 0);
  const theme = chartTheme();
  const localChartTitle = chartTitle.value;
  return {
    type: "pie",
    data: {
      labels: totals.map((t) => t.label),
      datasets: [{
        data: totals.map((t) => t.count),
        backgroundColor: totals.map((t, idx) => hexToRgba(colorForSeriesKey(t.key, idx), 0.9)),
        borderColor: theme.divider,
        borderWidth: 2,
        hoverOffset: 10,
      }],
    },
    options: {
      responsive: true,
      maintainAspectRatio: false,
      layout: { padding: { top: 8, bottom: 4 } },
      plugins: pieChartPluginOptions(theme, { title: localChartTitle, totalCount }),
    },
  };
}

function buildSummaryChart(_canvas) {
  const totals = buildDimensionTotals();
  const theme = chartTheme();
  const localChartTitle = chartTitle.value;
  return {
    type: "bar",
    data: {
      labels: totals.map((t) => t.label),
      datasets: [{
        label: t("tools.activityViewer.totalEvents"),
        data: totals.map((t) => t.count),
        backgroundColor: totals.map((t, idx) => hexToRgba(colorForSeriesKey(t.key, idx), 0.88)),
        borderColor: totals.map((t, idx) => colorForSeriesKey(t.key, idx)),
        borderWidth: 1,
        borderRadius: 6,
        borderSkipped: false,
      }],
    },
    options: {
      indexAxis: "y",
      responsive: true,
      maintainAspectRatio: false,
      plugins: chartPluginOptions(theme, { title: localChartTitle, showLegend: false }),
      datasets: {
        bar: {
          barPercentage: 0.65,
          categoryPercentage: 0.85,
        },
      },
      scales: {
        x: {
          beginAtZero: true,
          border: { display: false },
          grid: {
            color: theme.gridLine,
            drawBorder: false,
            lineWidth: 1,
          },
          ticks: { precision: 0, color: theme.textMuted, font: { size: 11 }, padding: 8 },
        },
        y: {
          border: { display: false },
          grid: { display: false },
          ticks: { color: theme.textMuted, font: { size: 11 }, padding: 8 },
        },
      },
    },
  };
}

function renderChart(retryCount = 0) {
  const renderToken = chartRenderToken.value;
  if (loading.value || viewType.value === "table" || !hasChartData.value) {
    destroyChartInstance();
    return;
  }

  const canvas = chartCanvasRef.value;
  if (!canvas || typeof canvas.getContext !== "function" || !canvas.isConnected) {
    if (retryCount < 5 && isCurrentChartRenderToken(renderToken)) {
      void nextTick().then(() => {
        requestAnimationFrame(() => {
          if (isCurrentChartRenderToken(renderToken)) {
            renderChart(retryCount + 1);
          }
        });
      });
    }
    return;
  }

  const ctx = canvas.getContext("2d");
  if (!ctx) {
    return;
  }

  destroyChartInstance();

  let config;
  if (viewType.value === "pie") {
    config = buildPieChart(canvas);
  } else if (viewType.value === "summary") {
    config = buildSummaryChart(canvas);
  } else {
    config = buildTimeSeriesChart(canvas);
  }

  if (!config?.data?.datasets?.length) {
    return;
  }
  if (!isCurrentChartRenderToken(renderToken)) {
    return;
  }

  chart.value = new Chart(canvas, config);
}

watch(() => route.query, (newQuery, oldQuery) => {
  if (isInitializing.value) {
    return;
  }
  if (skipNextRouteQuerySync.value) {
    skipNextRouteQuerySync.value = false;
    return;
  }
  if (!routeQueryChanged(newQuery, oldQuery)) {
    return;
  }
  void applyRouteQuery().then(() => {
    updateUrl();
  });
}, { deep: true });

watch(activityScope, () => {
  if (!isInitializing.value) {
    updateUrl();
  }
});

watch(viewType, () => {
  chartRenderToken.value += 1;
  destroyChartInstance();
  let splitByWillReload = false;
  if (viewType.value === "table") {
    if (!isInitializing.value && items.value.length === 0) {
      void loadData();
    }
  } else if (!TIME_SERIES_VIEWS.has(viewType.value) && splitBy.value === "none") {
    splitBy.value = "eventType";
    splitByWillReload = true;
  }
  if (!isInitializing.value) {
    updateUrl();
    if (viewType.value !== "table" && !splitByWillReload) {
      void loadData();
    }
  }
});

watch(chartInterval, () => {
  if (isInitializing.value || viewType.value === "table") {
    return;
  }
  if (syncChartIntervalToRange()) {
    return;
  }
  updateUrl();
  loadData();
});

watch(splitBy, () => {
  if (!isInitializing.value && viewType.value !== "table") {
    updateUrl();
    loadData();
  }
});

watch(timePreset, () => {
  clampChartInterval();
  if (!isInitializing.value) {
    updateUrl();
  }
});

watch(customFrom, () => {
  if (!isInitializing.value && timePreset.value === "custom") {
    resetPageAndLoad();
    updateUrl();
  }
});

watch(customTo, () => {
  if (!isInitializing.value && timePreset.value === "custom") {
    resetPageAndLoad();
    updateUrl();
  }
});

watch(selectedEventTypes, () => {
  if (!isInitializing.value) {
    updateUrl();
    resetPageAndLoad();
  }
}, { deep: true });

watch(selectedUsername, () => {
  if (!isInitializing.value) {
    updateUrl();
    resetPageAndLoad();
  }
});

watch(filterSource, () => {
  if (!isInitializing.value) {
    updateUrl();
    resetPageAndLoad();
  }
});

watch(filterPath, () => {
  if (!isInitializing.value) {
    updateUrl();
    resetPageAndLoad();
  }
});

watch(filterPathGlob, () => {
  if (!isInitializing.value) {
    updateUrl();
    debouncedResetPageAndLoad();
  }
});

watch(filterShareHash, () => {
  if (!isInitializing.value) {
    updateUrl();
    resetPageAndLoad();
  }
});

watch(filePathFilterMode, () => {
  if (!isInitializing.value) {
    filterPath.value = "";
    filterPathGlob.value = "";
    updateUrl();
  }
});

watch(selectedOptionalColumns, () => {
  if (!isInitializing.value) {
    updateUrl();
  }
}, { deep: true });

watch(isDarkMode, () => {
  if (!isInitializing.value && showChartPanel.value) {
    scheduleChartRender();
  }
});

onMounted(async () => {
  document.title = `${globalVars.name} - ${t("tools.title")} - ${t("tools.activityViewer.name")}`;
  void fetchAdminUsers();
  await applyRouteQuery();
  isInitializing.value = false;
  updateUrl();
});

onBeforeUnmount(() => {
  clearTimeout(loadDebounceTimer.value);
  destroyChart();
});
</script>

<style scoped>
.activity-viewer {
  max-width: 1200px;
  margin-left: auto;
  margin-right: auto;
  padding: var(--space-4);
}

.activity-scope-card {
  margin-bottom: var(--space-4);
}

.path-filter-picker {
  margin-top: var(--space-3);
}

.path-filter-picker :deep(.unified-path-picker) {
  max-width: 100%;
}

.path-filter-glob {
  margin-top: var(--space-3);
}

.glob-fields {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-3);
}

.glob-field {
  flex: 1;
  min-width: 10rem;
}

.glob-field-wide {
  flex: 2;
  min-width: 14rem;
}

.activity-viewer-results {
  margin-top: var(--space-4);
  margin-bottom: var(--space-8);
}

.results-table {
  min-width: 0;
}

.results-table-scroll {
  max-width: 100%;
}

.results-table-scroll :deep(.settings-table) {
  width: 100%;
  table-layout: fixed;
}

.results-table-scroll :deep(.settings-table tbody td) {
  overflow: hidden;
  max-width: 0;
}

@media (width <= 768px) {
  .results-table-scroll {
    overflow-x: auto;
    width: 100%;
    max-width: 1000px;
  }
  .results-table-scroll :deep(.settings-table) {
    width: max-content;
    min-width: 100%;
    max-width: 1000px;
    table-layout: auto;
  }
  .results-table-scroll :deep(.settings-table thead th),
  .results-table-scroll :deep(.settings-table tbody td) {
    white-space: nowrap;
    max-width: none;
  }
}

.results-table-scroll :deep(.table-value-cell) {
  display: block;
  max-width: 100%;
  min-width: 0;
  overflow: hidden;
}

.results-table-scroll :deep(.table-value-badge),
.results-table-scroll :deep(.detail-badge) {
  display: inline-block;
  box-sizing: border-box;
  max-width: 100%;
  min-width: 0;
  vertical-align: top;
  padding: var(--space-half) var(--space-2);
  border: 1px solid var(--divider);
  font-size: var(--text-xs);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  color: var(--textPrimary, inherit);
  background: transparent;
}

.results-table-scroll :deep(.details-muted) {
  font-size: var(--text-sm);
  color: var(--textSecondary);
}

.results-stats {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: var(--space-3) var(--space-8);
  margin-bottom: var(--space-3);
  font-size: var(--text-base);
  color: var(--textSecondary);
}

.results-chart {
  margin-top: var(--space-1);
}

.results-empty {
  text-align: center;
  padding: var(--space-12) var(--space-6) 4rem;
}

.results-empty-hint {
  margin: 0;
  font-size: var(--text-base);
  color: var(--textSecondary);
}

.results-empty .lonely-message {
  margin-bottom: var(--space-2);
}

.config-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(12rem, 1fr));
  gap: var(--space-4);
  align-items: end;
}

.config-grid.mobile {
  grid-template-columns: 1fr;
}

.config-field {
  min-width: 0;
}

.config-field-wide {
  grid-column: 1 / -1;
}

.custom-range {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-2);
  grid-column: 1 / -1;
}

.custom-range .input {
  flex: 1;
  min-width: 10rem;
}

.config-actions {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-2);
  align-items: center;
  grid-column: 1 / -1;
  margin-top: var(--space-2);
}

.button {
  display: flex;
  align-items: center;
  gap: var(--space-2);
}

.button .material-symbols {
  font-size: var(--symbol-md);
}

.pagination {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: var(--space-4);
  margin-top: var(--space-4);
}

.page-label {
  opacity: 0.85;
}

.details-cell-wrap {
  max-width: 100%;
  min-width: 0;
  overflow: hidden;
}

.details-badges {
  display: flex;
  flex-wrap: nowrap;
  gap: var(--space-1);
  overflow: hidden;
  max-width: 100%;
  min-width: 0;
}

.results-table-scroll :deep(.details-badges .detail-badge) {
  display: inline-block;
  flex: 1 1 0;
  min-width: 0;
  max-width: 100%;
  vertical-align: top;
}

.details-muted {
  font-size: var(--text-sm);
  color: var(--textSecondary);
}

.results-table-scroll :deep(.event-type-badge) {
  display: inline-block;
  box-sizing: border-box;
  max-width: 100%;
  min-width: 0;
  vertical-align: top;
  padding: var(--space-half) var(--space-2);
  font-size: var(--text-sm);
  font-weight: var(--weight-normal);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.results-table-scroll :deep(.event-type-badge--delete) {
  background: color-mix(in srgb, var(--danger) 18%, transparent);
  color: var(--dangerText);
}

.results-table-scroll :deep(.event-type-badge--create) {
  background: color-mix(in srgb, var(--primaryColor) 18%, transparent);
  color: var(--primaryText);
}

.results-table-scroll :deep(.event-type-badge--change) {
  background: color-mix(in srgb, var(--warning) 18%, transparent);
  color: var(--warningText);
}

.results-table-scroll :deep(.event-type-badge--auth) {
  background: color-mix(in srgb, var(--icon-violet) 18%, transparent);
  color: var(--textPrimary);
}

.results-table-scroll :deep(.event-type-badge--default) {
  background: var(--surfaceSecondary);
  color: var(--textSecondary);
}

.chart-panel {
  position: relative;
  width: 100%;
  height: 440px;
  padding: var(--space-4) var(--space-6) var(--space-4);
  border: 1px solid var(--divider);
  background: var(--surfacePrimary);
  color: var(--textPrimary);
  overflow: hidden;
}

.chart-panel canvas {
  width: 100% !important;
  height: 100% !important;
}

.loading-state {
  display: flex;
  justify-content: center;
  align-items: center;
  min-height: 200px;
}

@media (width <= 768px) {
  .activity-viewer {
    padding: var(--space-4);
  }
  .chart-panel {
    height: 320px;
    padding: var(--space-4);
  }
  .results-stats {
    flex-direction: column;
    gap: var(--space-2);
  }
}
</style>
