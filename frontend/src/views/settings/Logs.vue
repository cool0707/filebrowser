<template>
  <div class="card-content">
    <p class="small">{{ t("settings.logsDescription") }}</p>
    <div class="log-filters">
      <input v-model="search" type="search" class="input" :placeholder="t('general.search', { suffix: '' })"
        :aria-label="t('general.search', { suffix: '' })" />
      <ExpandDropdown v-model="level" :options="levelOptions" :aria-label="t('settings.logs')" />
      <button type="button" class="button" :disabled="shown.length === 0" @click="download">
        {{ t("general.download", { suffix: "" }) }}
      </button>
    </div>
    <div class="settings-items">
      <ToggleSwitch v-model="showRequests" class="item" :name="t('settings.logsRequests')" />
    </div>
    <StatusMessage v-if="loading" loading />
    <EmptyState v-else-if="shown.length === 0" icon="terminal" :text="t('search.noResults')" />
    <ol v-else class="log-entries" reversed>
      <li v-for="entry in shown" :key="entry.id" class="log-entry" :class="`log-entry--${entry.level}`">
        <div class="log-entry__details">
          <span class="log-entry__level">{{ entry.level }}</span>
          <time :datetime="entry.time">{{ localTime(entry) }}</time>
          <span v-if="entry.source">{{ entry.source }}</span>
        </div>
        <div class="log-entry__message">{{ entry.message }}</div>
      </li>
    </ol>
  </div>
</template>

<script setup vapor lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, shallowRef } from "vue";
import { getLogs } from "@/api/settings.js";
import EmptyState from "@/components/EmptyState.vue";
import ExpandDropdown from "@/components/settings/ExpandDropdown.vue";
import ToggleSwitch from "@/components/settings/ToggleSwitch.vue";
import StatusMessage from "@/components/StatusMessage.vue";
import { useI18n } from "@/i18n/index.ts";
import { notify } from "@/notify/index.ts";
import { filterLogs, type LogEntry, type LogFilter, logsAsText, mergeLogs } from "@/utils/serverLogs.ts";

const POLL_INTERVAL_MS = 3000;

const { t } = useI18n();

const entries = shallowRef<LogEntry[]>([]);
const loading = ref(true);
const search = ref("");
const level = ref<LogFilter>("info");
const showRequests = ref(false);

const levelOptions = computed(() => [
  { value: "error", label: t("settings.logsErrors") },
  { value: "warning", label: t("settings.logsWarnings") },
  { value: "info", label: t("settings.logsNormal") },
  { value: "debug", label: t("settings.logsAll") },
]);

/** The newest first, so new entries show up without scrolling */
const shown = computed(() => filterLogs(entries.value, level.value, showRequests.value, search.value).reverse());

let timer: ReturnType<typeof setTimeout> | undefined;
let stopped = false;
let failed = false;

async function poll() {
  if (!document.hidden) {
    try {
      const added = await getLogs(entries.value.at(-1)?.id);
      if (added.length > 0) entries.value = mergeLogs(entries.value, added);
      failed = false;
    } catch (error) {
      // Once per outage, not every few seconds
      if (!failed && !stopped) notify.showErrorToast(error instanceof Error ? error.message : String(error));
      failed = true;
    }
    loading.value = false;
  }
  if (!stopped) timer = setTimeout(poll, POLL_INTERVAL_MS);
}

function localTime(entry: LogEntry) {
  return new Date(entry.time).toLocaleString();
}

function download() {
  const url = URL.createObjectURL(new Blob([logsAsText([...shown.value].reverse())], { type: "text/plain" }));
  const link = document.createElement("a");
  link.href = url;
  link.download = "filebrowser.log";
  link.click();
  URL.revokeObjectURL(url);
}

onMounted(poll);

onBeforeUnmount(() => {
  stopped = true;
  clearTimeout(timer);
});
</script>

<style scoped>
.log-filters {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-2);
  padding: var(--space-2) var(--space-4);
}

.log-filters .input {
  flex: 2 1 12rem;
  width: auto;
  margin: 0;
}

.log-filters .expand-dropdown {
  flex: 1 1 12rem;
  width: auto;
}

.log-entries {
  margin: var(--space-2) 0 0;
  padding: 0 var(--space-4);
  list-style: none;
  text-align: start;
}

.log-entry {
  padding: var(--space-2) 0;
  border-top: var(--borderWidth) solid var(--divider);
  content-visibility: auto;
  contain-intrinsic-height: auto 3rem;
}

.log-entry__details {
  display: flex;
  flex-wrap: wrap;
  gap: 0 var(--space-3);
  color: var(--textSecondary);
  font-size: var(--text-xs);
}

.log-entry__level {
  font-weight: var(--weight-bold);
  text-transform: uppercase;
}

.log-entry--warning .log-entry__level {
  color: var(--warningText);
}

.log-entry--error .log-entry__level {
  color: var(--dangerText);
}

.log-entry__message {
  overflow-wrap: anywhere;
  font-family: monospace;
  font-size: var(--text-sm);
  white-space: pre-wrap;
}
</style>
