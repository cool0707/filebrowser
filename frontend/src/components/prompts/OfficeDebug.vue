<template>
  <div class="card-content no-buttons">
    <div class="debug-tooltip">
      <div class="debug-header">
        <h3 class="debug-title">🔧 {{ t("onlyoffice.debugTitle") }}</h3>
      </div>
      <div class="debug-section debug-section-basic">
        <div class="debug-section-header">
          <strong class="debug-section-title">⚙️ {{ t("onlyoffice.basicConfiguration") }}</strong>
        </div>
        {{ t("onlyoffice.onlyOffice") }} {{ t("general.path", { suffix: ":" }) }} {{ onlyOfficeUrl }}<br/>
        {{ t("onlyoffice.internalUrl") }}: {{ internalUrlInfo.message }}<br/>
        {{ t("general.path", { suffix: ":" }) }} {{ baseURL }}<br/>
        {{ t("general.source", { suffix: ":" }) }} {{ source }}<br/>
        {{ t("general.path", { suffix: ":" }) }} {{ path }}<br/>
        {{ t("general.name", { suffix: ":" }) }} {{ filename }}<br/>
        {{ isShare ? `${shareHashLabel()}: ${shareHash}` : t("onlyoffice.userRequest") }}<br/>
      </div>

      <div v-if="clientConfig?.document" class="debug-section debug-section-config">
        <div class="debug-section-header">
          <strong class="debug-section-title">🔧 {{ t("onlyoffice.configurationDetails") }}</strong>
        </div>
        {{ t("onlyoffice.documentKey") }}: {{ clientConfig.document.key }}<br/>
        {{ t("onlyoffice.fileType") }}: {{ clientConfig.document.fileType }}<br/>
        {{ t("onlyoffice.editMode") }}: {{ clientConfig.editorConfig ? clientConfig.editorConfig.mode : 'N/A' }}<br/>
        {{ t("onlyoffice.downloadURL") }}: {{ clientConfig.document.url ? `${clientConfig.document.url.slice(0, 80)}...` : 'N/A' }}<br/>
        {{ t("onlyoffice.callbackURL") }}: {{ clientConfig.editorConfig?.callbackUrl ? `${clientConfig.editorConfig.callbackUrl.slice(0, 80)}...` : 'N/A' }}<br/>
        <br/>
        <strong>{{ t("onlyoffice.networkFlow") }}:</strong><br/>
        {{ t("onlyoffice.browser") }} ({{ windowOrigin }}) ↔ {{ t("onlyoffice.onlyOffice") }}: {{ onlyOfficeUrl }}<br/>
        {{ t("onlyoffice.onlyOffice") }} → {{ t("onlyoffice.fileBrowser") }}: {{ downloadDomain }}<br/>
      </div>

      <div class="debug-section">
        <strong>{{ t("onlyoffice.processSteps") }}:</strong><br/>
        <div v-for="(step, i) in debugInfo" :key="i">
          {{ step.text }}
          <template v-for="(line, j) in step.lines" :key="j">
            <br/>
            <strong v-if="line.label">{{ line.label }}</strong> {{ typeof line === "string" ? line : line.text }}
          </template>
          <template v-if="step.link">
            <br/>
            <a :href="wikiLink" target="_blank" rel="noopener noreferrer">📖 {{ t("onlyoffice.troubleshootingGuide") }}</a>
          </template>
        </div>
      </div>

      <div v-if="onlyOfficeLogs.length > 0" class="debug-section debug-section-logs">
        <div class="debug-section-header-logs">
          <strong class="debug-section-title-logs">📋 {{ t("onlyoffice.backendLogs") }}</strong>
          <span class="debug-section-counter">{{ onlyOfficeLogs.length }} {{ t("onlyoffice.entries") }}</span>
        </div>
        <div v-for="log in displayedLogs" :key="log.id" class="debug-log-entry">
          <span class="debug-log-level" :style="{ color: getLogLevelColor(log.level) }">[{{ log.level }}]</span>
          <span class="debug-log-timestamp">{{ formatTimestamp(log.timestamp) }}</span>
          <span class="debug-log-component">[{{ log.component }}]</span>
          <span class="debug-log-message">{{ log.message }}</span>
        </div>
      </div>
      <div v-else class="debug-section">
        {{ noLogsMessage }}
      </div>

      <div v-if="overallStatus === 'error'" class="debug-status-error">
        <strong>❌ {{ t("onlyoffice.errorDetected") }}</strong><br/>
        {{ t("onlyoffice.integrationFailed") }}<br/>
        <a :href="wikiLink" target="_blank" rel="noopener noreferrer">
          📖 {{ t("onlyoffice.troubleshootingGuide") }}
        </a>
      </div>
      <div v-else-if="overallStatus === 'success'" class="debug-status-success">
        <strong>🎉 {{ t("onlyoffice.documentInitialized") }}</strong><br/>
        {{ t("onlyoffice.integrationSuccess") }}
      </div>
    </div>
  </div>
</template>

<script setup vapor>
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { state, getters } from "@/store/index.ts";
import { globalVars } from "@/utils/constants.ts";
import { officeApi } from "@/api/index.js";
import { events } from "@/notify/index.ts";

const props = defineProps({
  promptId: {
    type: [String, Number],
    default: null,
  },
  onlyOfficeUrl: {
    type: String,
    required: true,
  },
  source: {
    type: String,
    required: true,
  },
  path: {
    type: String,
    required: true,
  },
});

const wikiLink = "https://filebrowserquantum.com/en/docs/integrations/office/troubleshooting/";

const { t } = useI18n();

const debugInfo = ref([{ text: `⏳ ${t("onlyoffice.startingInit")}` }]);
const clientConfig = ref({ document: null, editorConfig: null });
const hasErrors = ref(false);
const onlyOfficeLogs = ref([]);
const documentId = ref(null);
const sseConnection = ref(null);

const baseURL = computed(() => globalVars.baseURL);
const filename = computed(() => props.path.split('/').pop() || "");
const isShare = computed(() => getters.isShare());
const shareHash = computed(() => state.shareInfo?.hash || "");
const windowOrigin = computed(() => window.location.origin);

const internalUrlInfo = computed(() => {
  if (clientConfig.value?.document?.url) {
    try {
      const docUrlOrigin = new URL(clientConfig.value.document.url).origin;
      const windowOrigin = window.location.origin;

      if (docUrlOrigin !== windowOrigin) {
        return {
          isSet: true,
          message: `${docUrlOrigin}`
        };
      } else {
        return {
          isSet: false,
          message: "Not set, using window.location"
        };
      }
    } catch (_e) {
      return {
        isSet: false,
        message: "⚠️ Error parsing document URL"
      };
    }
  }
  return {
    isSet: false,
    message: "Analyzing..."
  };
});

const downloadDomain = computed(() => {
  if (clientConfig.value?.document?.url) {
    try {
      return new URL(clientConfig.value.document.url).origin;
    } catch (_e) {
      return 'N/A';
    }
  }
  return 'N/A';
});

const displayedLogs = computed(() => onlyOfficeLogs.value.slice(-10));

const noLogsMessage = computed(() => !state.user.permissions.admin
  ? t("onlyoffice.logsNotAvailable")
  : t("onlyoffice.waitingForLogs"));

const overallStatus = computed(() => {
  if (hasErrors.value) {
    return "error";
  } else if (debugInfo.value.some((step) => step.text.includes("🎉"))) {
    return "success";
  }
  return "";
});

function shareHashLabel() {
  return t("general.shareHash");
}

async function initializeDebugger() {
  try {
    updateDebugStatus(`✅ ${t("onlyoffice.configCheck")}`);

    const configData = await officeApi.getConfig(state.req);
    clientConfig.value = configData;

    if (clientConfig.value.document?.key) {
      documentId.value = clientConfig.value.document.key;
    }

    updateDebugStatus(`✅ ${t("onlyoffice.apiRequest")}`);
    updateDebugStatus(`✅ ${t("onlyoffice.serverConnection")}`);

    setTimeout(() => {
      checkOnlyOfficeServer();
    }, 100);

  } catch (error) {
    console.error("Error during OnlyOffice setup:", error);
    const errorMsg = (error && typeof error === 'object' && 'message' in error) ? error.message : String(error);
    updateDebugStatus({ text: `❌ ${t("onlyoffice.setupError")}: ${errorMsg}`, link: true });
  }
}

function updateDebugStatus(message) {
  debugInfo.value = [...debugInfo.value, typeof message === "string" ? { text: message } : message];
}

function checkOnlyOfficeServer() {
  const testUrl = `${props.onlyOfficeUrl}/web-apps/apps/api/documents/api.js`;
  updateDebugStatus(`🔄 ${t("onlyoffice.testingConnectivity")}`);

  const originalConsoleError = console.error;
  let detectedNetworkError = false;

  console.error = (...args) => {
    originalConsoleError.apply(console, args);

    const errorStr = args.join(' ');
    if (errorStr.includes('ERR_CONNECTION_REFUSED') && errorStr.includes(props.onlyOfficeUrl)) {
      detectedNetworkError = true;
      hasErrors.value = true;

      const errorMsg = {
        text: "❌ OnlyOffice Server Connection Refused",
        lines: [
          { label: "Failed URL:", text: errorStr.match(/GET ([^\s]+)/)?.[1] || testUrl },
          { label: "OnlyOffice Server:", text: props.onlyOfficeUrl },
          "",
          { label: "This means:" },
          "• OnlyOffice server is NOT RUNNING",
          "• Wrong OnlyOffice URL configured",
          "• Network/firewall blocking connection",
          "",
          { label: "To fix:" },
          "• Start OnlyOffice Document Server",
          `• Verify ${props.onlyOfficeUrl} is accessible`,
          "• Check Docker containers if using Docker",
        ],
        link: true,
      };

      updateDebugStatus(errorMsg);
    }
  };

  setTimeout(() => {
    fetch(testUrl, { method: 'HEAD', mode: 'no-cors' })
    .then(() => {
      if (!detectedNetworkError) {
        updateDebugStatus(`✅ ${t("onlyoffice.serverReachable")}`);
      }
    })
    .catch(() => {
      if (!detectedNetworkError) {
        hasErrors.value = true;
        updateDebugStatus({
          text: `❌ OnlyOffice server test failed: ${testUrl}`,
          lines: ["• Check if OnlyOffice server is running", "• Verify URL configuration"],
        });
      }
    });

    setTimeout(() => {
      console.error = originalConsoleError;

      if (!hasErrors.value && !detectedNetworkError) {
        updateDebugStatus(`✅ ${t("onlyoffice.documentDownload")}`);
        updateDebugStatus(`🎉 ${t("onlyoffice.editorSuccess")}`);
      }
    }, 4000);
  }, 1000);
}

function monitorCallbackIssues() {
  const originalFetch = window.fetch;
  window.fetch = (...args) => {
    return originalFetch.apply(window, args).then(response => {
      if (response.url.includes('onlyoffice/callback')) {
        if (response.status === 405) {
          hasErrors.value = true;
          updateDebugStatus({
            text: "❌ Callback Method Not Allowed (405)",
            lines: [
              { label: "Issue:", text: `OnlyOffice server is sending ${args[1]?.method || 'GET'} requests to callback URL` },
              { label: "Expected:", text: "POST requests" },
              { label: "Root Cause:", text: "OnlyOffice server configuration issue" },
              { label: "Solution:" },
              "• Check OnlyOffice server callback configuration",
              "• Verify callback URL is correctly set in OnlyOffice server",
              "• Ensure OnlyOffice server is using correct HTTP method",
              "• Check OnlyOffice server logs for callback configuration errors",
            ],
          });
        } else if (response.status === 400) {
          hasErrors.value = true;
          updateDebugStatus({
            text: "❌ Callback Bad Request (400)",
            lines: [
              { label: "Issue:", text: "OnlyOffice server sent invalid callback data" },
              { label: "Root Cause:", text: "OnlyOffice server → FileBrowser API communication problem" },
              { label: "Solution:" },
              "• Check OnlyOffice server logs for callback generation errors",
              "• Verify JWT secret matches between OnlyOffice and FileBrowser",
              "• Check OnlyOffice server callback URL configuration",
              "• Ensure OnlyOffice server can reach FileBrowser internal URL",
            ],
          });
        } else if (response.status === 500) {
          hasErrors.value = true;
          updateDebugStatus({
            text: "❌ Callback Internal Server Error (500)",
            lines: [
              { label: "Issue:", text: "FileBrowser API error processing OnlyOffice callback" },
              { label: "Root Cause:", text: "FileBrowser API configuration or processing issue" },
              { label: "Solution:" },
              "• Check FileBrowser server logs for callback processing errors",
              "• Verify FileBrowser API configuration",
              "• Check if OnlyOffice server is sending valid callback data",
              "• Ensure FileBrowser has proper permissions to save files",
            ],
          });
        }
      }
      return response;
    });
  };

  setTimeout(() => {
    window.fetch = originalFetch;
  }, 15000);
}

function setupOnlyOfficeLogStreaming() {
  if (!state.user.permissions.admin) {
    return;
  }

  if (state.user.permissions.admin && !state.user.permissions.realtime) {
    console.log('🔗 Starting SSE connection for OnlyOffice admin user');
    events.startOnlyOfficeSSE();
  }

  window.addEventListener('onlyOfficeLogEvent', handleOnlyOfficeLogEvent);
}

function handleOnlyOfficeLogEvent(event) {
  const logData = event.detail;

  if (!documentId.value || logData.documentId === documentId.value) {
    addOnlyOfficeLog(logData);
  }
}

function addOnlyOfficeLog(logData) {
  const logEntry = {
    id: Date.now() + Math.random(),
    timestamp: logData.timestamp,
    level: logData.logLevel,
    component: logData.component,
    message: logData.message,
    username: logData.username,
    sessionId: logData.sessionId
  };

  onlyOfficeLogs.value.push(logEntry);

  if (onlyOfficeLogs.value.length > 50) {
    onlyOfficeLogs.value = onlyOfficeLogs.value.slice(-50);
  }
}

function getLogLevelColor(level) {
  switch (level) {
    case 'ERROR': return 'var(--danger)';
    case 'WARN': return 'var(--warningText)';
    case 'INFO': return 'var(--successText)';
    case 'DEBUG': return 'var(--primaryText)';
    default: return '#666';
  }
}

function formatTimestamp(timestamp) {
  return new Date(timestamp).toLocaleTimeString();
}

onMounted(async () => {
  setupOnlyOfficeLogStreaming();
  monitorCallbackIssues();
  await initializeDebugger();
});

onBeforeUnmount(() => {
  if (sseConnection.value) {
    sseConnection.value.close();
    sseConnection.value = null;
  }
  window.removeEventListener('onlyOfficeLogEvent', handleOnlyOfficeLogEvent);

  if (state.user.permissions.admin && !state.user.permissions.realtime) {
    console.log('🔌 Cleaning up OnlyOffice SSE connection');
    events.stopSSE();
  }
});
</script>

<style scoped>
.debug-tooltip {
  font-family: monospace;
  font-size: var(--text-xs);
  line-height: 1.4;
}

.debug-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: var(--space-2);
}

.debug-title {
  margin: 0;
  color: var(--primaryText);
}

.debug-section {
  margin-bottom: var(--space-4);
  padding: var(--space-2);
  border-radius: var(--radius-sm);
}

.debug-section-basic {
  background: var(--surfaceSecondary);
  color: var(--textPrimary);
}

.debug-section-config {
  background: var(--surfaceSecondary);
  color: var(--textPrimary);
}

.debug-section-logs {
  background: var(--surfacePrimary);
  max-height: 200px;
  overflow-y: auto;
}

.debug-section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: var(--space-2);
  padding-bottom: var(--space-1);
  border-bottom: 1px solid var(--divider);
}

.debug-section-header-logs {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: var(--space-2);
  padding-bottom: var(--space-1);
  border-bottom: 1px solid var(--divider);
}

.debug-section-title {
  color: var(--textPrimary);
}

.debug-section-title-logs {
  color: var(--primaryText);
}

.debug-section-counter {
  font-size: var(--text-xs);
  color: var(--textSecondary);
}

.debug-log-entry {
  margin: var(--space-half) 0;
  font-size: var(--text-xs);
  font-family: monospace;
  padding: var(--space-half) var(--space-1);
  border-radius: var(--radius-sm);
  background: var(--background);
  color: var(--textPrimary);
}

.debug-log-level {
  font-weight: var(--weight-normal);
}

.debug-log-timestamp {
  color: var(--textSecondary);
  margin-left: var(--space-1);
}

.debug-log-component {
  color: var(--primaryText);
  margin-left: var(--space-1);
}

.debug-log-message {
  margin-left: var(--space-1);
}

.debug-status-success {
  margin-top: var(--space-4);
  padding: var(--space-2);
  background: color-mix(in srgb, var(--success) 12%, transparent);
  border-radius: var(--radius-sm);
  color: var(--successText);
}

.debug-status-error {
  margin-top: var(--space-4);
  padding: var(--space-2);
  background: color-mix(in srgb, var(--danger) 12%, transparent);
  border-radius: var(--radius-sm);
  color: var(--dangerText);
}

.debug-status-error :deep(a) {
  color: var(--primaryText);
}

.card-content {
  overflow-y: auto;
}
</style>
