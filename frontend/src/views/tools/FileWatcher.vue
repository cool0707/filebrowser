<template>
  <div class="file-watcher">
    <div class="card file-watcher-config padding-normal">
      <div class="card-content config-row" :class="{ 'mobile': isMobile }">
        <div class="config-item file-picker">
          <PathPickerButton
            class="file-picker-button"
            v-model:path="filePath"
            v-model:source="selectedSource"
            :aria-label="t('general.file')"
            :show-files="true"
            :show-folders="true"
            :placeholder="t('tools.fileWatcher.chooseFile')"
          />
        </div>
        <div class="config-row-second" :class="{ 'mobile': isMobile }">
          <div class="config-item interval-select">
            <ExpandDropdown
              v-model="selectedInterval"
              :options="availableIntervals"
              :disabled="watching"
              :aria-label="t('general.interval')"
            />
          </div>
          <div class="config-item lines-input">
            <label class="lines-label" for="file-watcher-lines">{{ t('general.lines',{suffix: ':'}) }}</label>
            <input id="file-watcher-lines" class="sizeInput input" v-model.number="selectedLines" type="number" min="1" max="50"
              :placeholder="t('general.number')" :disabled="watching" />
          </div>
          <div class="config-item play-button">
            <button
              type="button"
              @click="toggleWatch"
              class="button"
              :disabled="!watching && !canStart"
            >
              <i v-if="watching" class="material-symbols">pause</i>
              <i v-else class="material-symbols">play_arrow</i>
            </button>
          </div>
        </div>
      </div>
    </div>

    <div class="card">
      <div class="card-content file-watcher-output">
        <div class="terminal-header border-radius" :class="{ 'mobile': isMobile }">
          <div class="header-row header-row-first">
            <div class="header-left"></div>
            <div v-if="fileName" class="header-center">
              <span class="header-filename">{{ fileName }}</span>
              <span v-if="fileSize" class="header-filesize">({{ fileSize }})</span>
            </div>
            <div class="header-right"></div>
          </div>
          <!-- Mobile: separate row for last modified -->
          <div v-if="isMobile && fileModified" class="header-row header-row-second-mobile">
            <div class="header-center-mobile">
              <span class="header-label">{{ t('files.lastModified',{suffix: ':'}) }}</span>
              <span class="header-value">{{ fileModified }}</span>
            </div>
          </div>
          <!-- Desktop: combined row OR Mobile: third row -->
          <div class="header-row" :class="isMobile ? 'header-row-third-mobile' : 'header-row-second'">
            <div class="header-left">
              <span class="header-label">{{ t('general.latency',{suffix: ':'}) }}</span>
              <span class="header-value" :class="latencyClass">
                {{ watching ? `${currentLatency}ms` : '-' }}
              </span>
            </div>
            <div v-if="!isMobile && fileModified" class="header-center">
              <span class="header-label">{{ t('files.lastModified',{suffix: ':'}) }}</span>
              <span class="header-value">{{ fileModified }}</span>
            </div>
            <div v-if="lastUpdateTime" class="header-right">
              <span class="header-label">{{ t('general.lastUpdate',{suffix: ':'}) }}</span>
              <span class="header-value">{{ getRelativeUpdateTime }}</span>
            </div>
          </div>
        </div>
        <div ref="terminalOutput" class="terminal-output border-radius">
          <div v-for="(line, index) in outputLines" :key="index" class="terminal-line">
            <span class="terminal-text">{{ line.text }}</span>
          </div>
          <EmptyState v-if="outputLines.length === 0 && !watching" icon="terminal" :text="t('tools.fileWatcher.emptyState')" />
        </div>
      </div>
    </div>
  </div>
</template>

<script setup vapor>
import { computed, nextTick, onBeforeUnmount, onMounted, ref, useTemplateRef, watch } from "vue";
import { useRoute } from "vue-router";
import { useI18n } from "@/i18n/index.ts";
import { state, getters } from "@/store/index.ts";
import { toolsApi } from "@/api/index.js";
import { getHumanReadableFilesize } from "@/utils/filesizes.js";
import { formatTimestamp, fromNow } from "@/utils/moment.ts";
import { notify } from "@/notify/index.ts";
import PathPickerButton from "@/components/files/PathPickerButton.vue";
import ExpandDropdown from "@/components/settings/ExpandDropdown.vue";
import { globalVars } from "@/utils/constants.ts";
import EmptyState from "@/components/EmptyState.vue";
import { replaceQuery } from "@/utils/url.js";

const { t } = useI18n();
const route = useRoute();
const terminalOutputRef = useTemplateRef("terminalOutput");

const selectedSource = ref("");
const filePath = ref("/");
const selectedInterval = ref(5);
const selectedLines = ref(10);
const watching = ref(false);
const outputLines = ref([]);
const pollInterval = ref(null);
const useRealtime = ref(false);
const eventSource = ref(null);
const isInitializing = ref(true);
const currentLatency = ref(0);
const fileSize = ref(null);
const fileName = ref(null);
const fileModified = ref(null);
const lastUpdateTime = ref(null);
const updateTimer = ref(null);
const currentTime = ref(Date.now());
const latencyPingInterval = ref(null);

const isMobile = computed(() => getters.isMobile());
const userPermissions = computed(() => state.user?.permissions);

const canStart = computed(() => {
  // Can start watching if we have source, path, and not already watching
  // Allow both files and directories to be watched
  return selectedSource.value && filePath.value && !watching.value;
});

const availableIntervals = computed(() => {
  const realtimePerm = state.user?.permissions?.realtime;
  const hasRealtime = realtimePerm === true;
  return [
    { value: 1, label: "1s", disabled: !hasRealtime },
    { value: 2, label: "2s", disabled: !hasRealtime },
    { value: 5, label: "5s", disabled: false },
    { value: 10, label: "10s", disabled: false },
    { value: 15, label: "15s", disabled: false },
    { value: 30, label: "30s", disabled: false },
  ];
});

const getRelativeUpdateTime = computed(() => {
  if (!lastUpdateTime.value) return '';
  // Use currentTime to force re-computation every second
  void currentTime.value; // This creates a dependency
  return fromNow(lastUpdateTime.value, state.user?.locale || 'en');
});

const latencyClass = computed(() => {
  // Check watching state first - if not watching, always return inactive
  if (watching.value === false || !watching.value) {
    return 'latency-inactive'; // Gray for inactive
  }
  // Only check latency thresholds when actively watching
  if (currentLatency.value < 300) return 'latency-good'; // Green
  if (currentLatency.value < 1000) return 'latency-ok'; // Yellow
  return 'latency-slow'; // Red
});

function validateInterval(interval) {
  const realtimePerm = state.user?.permissions?.realtime;
  const hasRealtime = realtimePerm === true;
  // If user doesn't have realtime permissions and interval is 1 or 2, change to 5
  if (!hasRealtime && (interval === 1 || interval === 2)) {
    return 5;
  }
  return interval;
}

function initializeFromQuery() {
  const query = route.query;

  // Update filePath from URL - if path is in URL, use it; otherwise keep current or default to "/"
  if (query.path !== undefined && query.path !== null && query.path !== '') {
    filePath.value = String(query.path);
  } else if (query.path === '') {
    // Explicitly empty path in URL means reset
    filePath.value = "/";
  }

  if (query.source !== undefined && query.source !== null) {
    selectedSource.value = String(query.source);
  }

  if (query.interval !== undefined && query.interval !== null) {
    const parsed = Math.trunc(Number(query.interval));
    if (Number.isFinite(parsed) && parsed > 0) {
      // Validate interval based on permissions
      selectedInterval.value = validateInterval(parsed);
    }
  } else {
    // If no interval in query, validate current interval
    selectedInterval.value = validateInterval(selectedInterval.value);
  }

  if (query.lines !== undefined && query.lines !== null) {
    const parsed = Math.trunc(Number(query.lines));
    if (!Number.isNaN(parsed) && parsed >= 1 && parsed <= 50) {
      selectedLines.value = parsed;
    }
  }
}

async function updateUrl() {
  if (!route.path.startsWith('/tools/fileWatcher')) return;
  await nextTick();
  const query = {};

  if (filePath.value && filePath.value !== "/") {
    query.path = filePath.value;
  }

  if (selectedSource.value) {
    query.source = selectedSource.value;
  }

  if (selectedInterval.value !== 5) {
    query.interval = String(selectedInterval.value);
  }

  if (selectedLines.value !== 10) {
    query.lines = String(selectedLines.value);
  }

  replaceQuery(query);
}

async function toggleWatch() {
  if (watching.value) {
    stopWatch();
  } else {
    await startWatch();
  }
}

async function startWatch() {
  if (!canStart.value) {
    return;
  }

  // Validate interval before starting - ensure it's valid for current user permissions
  selectedInterval.value = validateInterval(selectedInterval.value);

  watching.value = true;
  outputLines.value = [];
  currentLatency.value = 0;
  fileSize.value = null;
  fileName.value = null;
  fileModified.value = null;
  lastUpdateTime.value = null;

  // Check if user has realtime permissions - if so, always use SSE regardless of interval
  const realtimePerm = state.user?.permissions?.realtime;
  const hasRealtime = realtimePerm === true;
  const localUseRealtime = hasRealtime;

  useRealtime.value = localUseRealtime;

  if (localUseRealtime) {
    // Use dedicated SSE connection for realtime updates
    startSSEWatch();
  } else {
    // Use REST API polling
    await fetchFileContent(false);
    pollInterval.value = setInterval(() => {
      void fetchFileContent(false);
    }, selectedInterval.value * 1000);
  }
}

function stopWatch() {
  watching.value = false;
  if (pollInterval.value) {
    clearInterval(pollInterval.value);
    pollInterval.value = null;
  }
  if (eventSource.value) {
    eventSource.value.close();
    eventSource.value = null;
  }
  if (latencyPingInterval.value) {
    clearInterval(latencyPingInterval.value);
    latencyPingInterval.value = null;
  }
}

function startSSEWatch() {
  // Start latency pinging at the same interval as SSE events
  startLatencyPing();

  // Create EventSource connection using the API
  eventSource.value = toolsApi.fileWatcherSSE(
    selectedSource.value,
    filePath.value,
    selectedLines.value,
    selectedInterval.value,
    (event) => {
      try {
        const parsed = JSON.parse(event.data);

        // Check if the data is wrapped in eventType/message format (from events system)
        let data = parsed;
        if (parsed.eventType === 'fileWatch' && parsed.message) {
          // The message is a JSON string that needs to be parsed
          data = typeof parsed.message === 'string' ? JSON.parse(parsed.message) : parsed.message;
        }

        // Handle connection status messages
        if (data.status) {
          if (data.status === 'shutdown') {
            notify.showError('Server is shutting down');
            stopWatch();
          } else if (data.status === 'error') {
            const errorMsg = data.error || 'SSE connection error';
            console.error('[FileWatcher] SSE error:', errorMsg);
            notify.showError(errorMsg);
            stopWatch();
          }
          return;
        }

        // Handle file watch data
        handleFileWatchEvent(data);
      } catch (err) {
        console.error('[FileWatcher] Error parsing SSE event:', err, 'Raw data:', event.data);
        notify.showError('Failed to parse server response');
        stopWatch();
      }
    },
    (error) => {
      console.error('[FileWatcher] SSE connection error:', error);
      notify.showError('Lost connection to server');
      stopWatch();
    }
  );
}

async function fetchFileContent() {
  const startTime = Date.now();
  try {
    const data = await toolsApi.fileWatcher(selectedSource.value, filePath.value, selectedLines.value);

    const latency = Date.now() - startTime;
    currentLatency.value = latency;

    // Process the file watch data
    processFileWatchData(data);
  } catch (err) {
    const errorMsg = err.message || "Failed to fetch file content";
    notify.showError(errorMsg);
    stopWatch();
  }
}

function handleFileWatchEvent(data) {
  // Process the file watch data
  processFileWatchData(data);
}

function processFileWatchData(data) {
  // Update last update time
  lastUpdateTime.value = new Date();

  // Update file metadata from response
  if (data.metadata) {
    if (data.metadata.name) {
      fileName.value = data.metadata.name;
    }
    if (data.metadata.size > 0) {
      fileSize.value = getHumanReadableFilesize(data.metadata.size);
    }
    if (data.metadata.modified) {
      fileModified.value = formatTimestamp(data.metadata.modified, state.user?.locale || 'en');
    }
  }

  // Handle text files or metadata
  if (data.isText && (data.contents || data.content)) {
    // Text file - show content
    const content = data.contents || data.content;
    const lines = content.split('\n');
    replaceOutputLines(lines);
  } else if (!data.isText && data.metadata) {
    // Non-text file or directory - show metadata
    const metadataLines = formatMetadata(data.metadata);
    replaceOutputLines(metadataLines);
  }

  // Scroll to bottom
  void nextTick().then(() => {
    scrollToBottom();
  });
}

function formatMetadata(metadata) {
  // Format file metadata into display lines
  const lines = [];
  lines.push(`${t('general.name', { suffix: ': ' })}${metadata.name}`);
  lines.push(`${t('general.path', { suffix: ': ' })}${filePath.value}`);
  lines.push(`${t('general.source', { suffix: ': ' })}${selectedSource.value}`);
  if (metadata.type) {
    lines.push(`${t('general.type', { suffix: ': ' })}${metadata.type || 'unknown'}`);
  }
  if (metadata.modified) {
    lines.push(`${t('files.lastModified', { suffix: ': ' })}${formatTimestamp(metadata.modified, state.user?.locale || 'en')}`);
  }
  return lines;
}

function replaceOutputLines(lines) {
  // Replace all output lines with new content
  outputLines.value = lines.map((line) => ({
    text: line,
    timestamp: Date.now(),
  }));

  // Keep only last 1000 lines to prevent memory issues
  if (outputLines.value.length > 1000) {
    outputLines.value = outputLines.value.slice(-1000);
  }
}

function scrollToBottom() {
  const terminal = terminalOutputRef.value;
  if (terminal) {
    terminal.scrollTop = terminal.scrollHeight;
  }
}

function startLatencyPing() {
  // Clear any existing interval
  if (latencyPingInterval.value) {
    clearInterval(latencyPingInterval.value);
  }

  // Ping health endpoint immediately
  void pingHealthEndpoint();

  // Start pinging at the same interval as SSE events
  latencyPingInterval.value = setInterval(() => {
    void pingHealthEndpoint();
  }, selectedInterval.value * 1000);
}

async function pingHealthEndpoint() {
  const startTime = Date.now();
  try {
    await toolsApi.fileWatcherLatencyCheck();
    const roundTripLatency = Date.now() - startTime;
    // Use half of round-trip latency as estimate for one-way latency
    currentLatency.value = Math.round(roundTripLatency / 2);
  } catch (err) {
    console.error('[FileWatcher] Latency ping failed:', err);
    // Don't update latency on error, keep previous value
  }
}

// Spacebar key shortcut to toggle watch
function handleKeydown(event) {
  if (event.keyCode === 32 || event.key === ' ') {
    // Don't trigger if we are typing, since someone can be editing a Link in the sidebar
    const activeElement = document.activeElement;
    const isInputFocused = activeElement && (activeElement.tagName === 'INPUT' || activeElement.tagName === 'TEXTAREA');
    if (!isInputFocused) {
      event.preventDefault();
      void toggleWatch();
    }
  }
}

watch(filePath, async () => {
  if (!isInitializing.value) {
    void updateUrl();
    // If watching, restart with new path
    if (watching.value) {
      stopWatch();
      await nextTick();
      await startWatch();
    }
  }
});

watch(selectedSource, async () => {
  if (!isInitializing.value) {
    void updateUrl();
    // If watching, restart with new source
    if (watching.value) {
      stopWatch();
      await nextTick();
      await startWatch();
    }
  }
});

watch(selectedInterval, async (newVal) => {
  // Validate interval - if user doesn't have realtime and selected 1 or 2, change to 5
  const validated = validateInterval(newVal);
  if (validated !== newVal) {
    selectedInterval.value = validated;
    return; // Don't proceed with update, let the watcher fire again with corrected value
  }

  if (!isInitializing.value) {
    void updateUrl();
  }

  // If watching and interval changed, restart watching
  if (watching.value) {
    stopWatch();
    await nextTick();
    await startWatch();
  }
});

watch(selectedLines, () => {
  if (!isInitializing.value) {
    void updateUrl();
  }
});

watch(() => route.query, () => {
  if (!isInitializing.value) {
    initializeFromQuery();
  }
});

// Watch for user permission changes and validate interval
watch(userPermissions, () => {
  if (!isInitializing.value) {
    selectedInterval.value = validateInterval(selectedInterval.value);
  }
});

onMounted(() => {
  document.title = `${globalVars.name} - ${t('tools.title')} - ${t('tools.fileWatcher.name')}`;
  // Initialize from URL query parameters
  initializeFromQuery();

  // Validate and correct interval based on permissions
  selectedInterval.value = validateInterval(selectedInterval.value);

  // Set default source if not provided
  if (!selectedSource.value) {
    if (state.sources.current) {
      selectedSource.value = state.sources.current;
    } else if (state.sources.info && Object.keys(state.sources.info).length > 0) {
      selectedSource.value = Object.keys(state.sources.info)[0];
    }
  }

  // Mark initialization as complete
  isInitializing.value = false;

  // Start timer to update relative time every second
  updateTimer.value = setInterval(() => {
    currentTime.value = Date.now();
  }, 1000);

  document.addEventListener('keydown', handleKeydown);
});

onBeforeUnmount(() => {
  stopWatch();
  // Clear update timer
  if (updateTimer.value) {
    clearInterval(updateTimer.value);
    updateTimer.value = null;
  }
  // Clear latency ping interval
  if (latencyPingInterval.value) {
    clearInterval(latencyPingInterval.value);
    latencyPingInterval.value = null;
  }
  // Clear event listener
  document.removeEventListener('keydown', handleKeydown);
});
</script>

<style scoped>
.file-watcher {
  max-width: 1200px;
  margin-left: auto;
  margin-right: auto;
  padding: var(--space-4);
}

.file-watcher-config {
  margin-bottom: var(--space-8);
}

.searchContext {
  margin-bottom: 0 !important;
}

.config-row {
  display: flex;
  align-items: center;
  gap: var(--space-3);
  flex-wrap: nowrap;
  min-width: 0;
  padding: var(--space-4) !important;
}

.config-row.mobile {
  flex-direction: column;
  align-items: stretch;
}

.config-row-second {
  display: flex;
  align-items: center;
  gap: var(--space-3);
  flex: 0 0 auto;
}

.config-row-second.mobile {
  width: 100%;
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto auto;
  gap: var(--space-2);
  align-items: center;
}

.config-item {
  display: flex;
  align-items: center;
}

.config-item.lines-input {
  flex-direction: row;
  align-items: center;
  gap: var(--space-2);
}

.lines-label {
  font-size: var(--text-sm);
  color: var(--textSecondary);
  white-space: nowrap;
  margin: 0;
  flex-shrink: 0;
}

.file-picker-button {
  width: 100%;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  display: flex;
  align-items: center;
  gap: var(--space-2);
}

.file-picker {
  flex: 1 1 auto;
  min-width: 0;
}

.config-item.interval-select {
  min-width: 0;
}

.config-row.mobile .file-picker {
  width: 100%;
}

.file-watcher-output {
  width: 100%;
  padding: 0 !important;
}

.status-indicator {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  color: var(--textSecondary);
  font-size: var(--text-sm);
}

.terminal-header {
  display: flex;
  flex-direction: column;
  padding: var(--space-3) var(--space-4);
  background: var(--surfacePrimary);
  border-bottom: 1px solid var(--divider);
  margin-bottom: 0;
  font-size: var(--text-sm);
  border-bottom-left-radius: 0;
  border-bottom-right-radius: 0;
  gap: var(--space-2);
}

.header-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  position: relative;
}

.header-row-first {
  min-height: 1.5rem;
}

.header-row-second {
  min-height: 1.5rem;
  padding-top: var(--space-1);
}

.header-row-second-mobile {
  min-height: 1.5rem;
  padding-top: var(--space-1);
  justify-content: center;
}

.header-row-third-mobile {
  min-height: 1.5rem;
  padding-top: var(--space-1);
}

.header-center-mobile {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  justify-content: center;
  width: 100%;
}

.header-left,
.header-center,
.header-right {
  display: flex;
  align-items: center;
  gap: var(--space-2);
}

.header-center {
  position: absolute;
  left: 50%;
  transform: translateX(-50%);
  white-space: nowrap;
}

.header-right {
  justify-content: flex-end;
  margin-left: auto;
}

.header-filename {
  font-weight: var(--weight-normal);
  color: var(--textPrimary);
}

.header-filesize {
  color: var(--textSecondary);
}

.header-label {
  color: var(--textSecondary);
  font-weight: var(--weight-normal);
}

.header-value {
  color: var(--textPrimary);
  font-weight: var(--weight-normal);
}

.header-value.latency-good {
  color: var(--icon-green);
}

.header-value.latency-ok {
  color: var(--icon-deep-orange);
}

.header-value.latency-slow {
  color: var(--icon-red);
}

.header-value.latency-inactive {
  color: var(--textSecondary);
}

.terminal-output {
  font-family: 'Courier New', Consolas, Monaco, monospace;
  font-size: var(--text-sm);
  padding: var(--space-4);
  min-height: 100px;
  overflow: auto;
  border-top-left-radius: 0;
  border-top-right-radius: 0;
  background: var(--iconBackground);
  color: var(--textPrimary);
}

.terminal-line {
  display: flex;
  align-items: flex-start;
  gap: var(--space-2);
  margin-bottom: var(--space-half);
  line-height: 1.5;
  white-space: nowrap;
}

.terminal-text {
  white-space: nowrap;
}

@media (width <= 768px) {
  .file-watcher {
    padding: var(--space-4);
  }
  .config-row {
    flex-direction: column;
    align-items: stretch;
    gap: var(--space-2);
  }
  .config-item.file-picker {
    width: 100% !important;
  }
  .config-item.file-picker .file-picker-button {
    width: 100%;
  }
  .config-row-second {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto auto;
    gap: var(--space-2);
    width: 100%;
  }
  .config-item.interval-select,
  .config-item.lines-input,
  .config-item.play-button {
    flex: 1;
    width: auto !important;
    align-items: center;
  }
  .terminal-output {
    font-size: var(--text-xs);
    min-height: 100px;
  }
}

@media (width <= 1100px) {
  .config-row:not(.mobile) {
    flex-direction: column;
    align-items: stretch;
    gap: var(--space-2);
  }

  .config-row:not(.mobile) .config-row-second {
    width: 100%;
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto auto;
    gap: var(--space-2);
  }

}
</style>
