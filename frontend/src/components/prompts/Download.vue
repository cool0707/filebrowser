<template>
  <div v-if="!hasDownloads && currentPrompt && currentPrompt.confirm" class="card-content">
    <p>{{ t("prompts.downloadMessage") }}</p>

    <button
      type="button"
      v-for="(ext, format) in formats"
      :key="format"
      class="button button--outline button--block"
      :aria-label="`Download as ${format}`"
      @click="handleFormatSelect(format)"
      v-focus
    >
      {{ ext }}
    </button>
  </div>
  <div v-if="!hasDownloads && (!currentPrompt?.confirm)" class="card-content lonely-message">
    <span>{{ t("files.lonely") }}</span>
  </div>
  <div v-if="hasDownloads" class="card-content">
    <div ref="list" class="download-list">
      <div data-virtual-group="downloads" :style="virtual.group('downloads').style">
        <div
          v-for="{ download, index } in virtual.group('downloads').items"
          :key="download.id"
          class="download-item-wrapper"
          :class="{ 'has-error': download.status === 'error' }"
          :data-index="index"
        >
          <div class="download-item">
            <i class="material-symbols file-icon">insert_drive_file</i>
            <div class="file-info">
              <p class="file-name">{{ download.name }}</p>
              <ProgressBar
                :val="download.status === 'completed'
                  ? t('prompts.completed')
                  : download.status === 'error'
                    ? t('prompts.error')
                    : download.loaded
                "
                :unit="download.status === 'completed' || download.status === 'error' ? '' : 'bytes'"
                :max="download.size"
                :status="download.status"
                text-position="inside"
                size="20">
              </ProgressBar>
            </div>
            <div class="file-actions">
              <button
                type="button"
                v-if="download.status === 'error'"
                @click="retryDownload(download.id)"
                class="action"
                :aria-label="t('general.retry')" :title="t('general.retry')"
              >
                <i class="material-symbols">replay</i>
              </button>
              <button
                type="button"
                @click="downloadManager.cancel(download.id)"
                class="action" :aria-label="t('general.cancel')"
                :title="t('general.cancel')"
              >
                <i class="material-symbols">close</i>
              </button>
            </div>
          </div>
          <div v-if="download.status === 'error'" class="error-banner" role="alert">
            {{ formatDownloadError(download) }}
          </div>
        </div>
      </div>
    </div>
  </div>
  <div class="card-actions">
    <div v-if="hasDownloads" class="spacer"></div>
    <button
      type="button"
      v-if="hasDownloads && hasClearable"
      @click="downloadManager.clearCompleted()"
      class="button button--outline"
      :disabled="!hasClearable"
      :aria-label="t('buttons.clearCompleted')" :title="t('buttons.clearCompleted')"
    >
      {{ t("buttons.clearCompleted") }}
    </button>
  </div>
</template>

<script setup vapor lang="ts">
import { computed, onBeforeUnmount, useTemplateRef, watch } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { getters } from "@/store/index.ts";
import { downloadManager } from "@/utils/downloadManager.ts";
import type { DownloadItem } from "@/utils/downloadManager.ts";
import { resourcesApi } from "@/api/index.js";
import ProgressBar from "@/components/ProgressBar.vue";
import { findScrollParents, useListingVirtualization } from "@/composables/useListingVirtualization.ts";

withDefaults(
  defineProps<{
    promptId?: string | number | null;
  }>(),
  { promptId: null },
);

defineOptions({ name: "download" });

const { t } = useI18n();

const vFocus = {
  mounted: (el: HTMLElement) => {
    setTimeout(() => el.focus(), 100);
  },
};

const formats = { zip: "zip", targz: "tar.gz" } as const;

const list = useTemplateRef<HTMLElement>("list");
const currentPrompt = computed(() => getters.currentPrompt());
const downloads = computed(() => downloadManager.queue);
const hasDownloads = computed(() => downloads.value.length > 0);
const hasClearable = computed(() =>
  downloads.value.some(
    (download) => download.status === "completed" || download.status === "cancelled",
  ),
);

const virtual = useListingVirtualization<{ download: DownloadItem; index: number }>({
  container: list,
  groups: () => [
    {
      key: "downloads",
      count: downloads.value.length,
      at: (index) => ({ download: downloads.value[index] as DownloadItem, index }),
    },
  ],
  columnsHint: () => 1,
  scroller: (container) => findScrollParents(container, true),
  itemClass: "download-item-wrapper",
  minItems: 10,
});

watch(
  () => downloads.value.map((download) => download.status).join(),
  () => void virtual.refresh(),
);

onBeforeUnmount(() => {
  downloadManager.reset();
});

function formatDownloadError(download: DownloadItem): string {
  if (download.status !== "error") {
    return "";
  }
  const detail = download.errorDetails ? String(download.errorDetails) : t("prompts.error");
  return t("prompts.downloadFailed", { message: detail });
}

function handleFormatSelect(format: string) {
  const confirm = currentPrompt.value?.confirm;
  if (typeof confirm === "function") {
    confirm(format);
  }
}

async function retryDownload(id: number) {
  const download = downloadManager.findById(id);
  if (!download) return;
  // Re-trigger download by calling the download function again
  downloadManager.remove(id);
  try {
    if (
      download.archiveFormat !== null &&
      download.archiveFormat !== undefined &&
      Array.isArray(download.archiveFiles) &&
      download.archiveFiles.length > 0
    ) {
      await resourcesApi.download(download.archiveFormat, download.archiveFiles, download.shareHash || "");
    } else {
      await resourcesApi.download(null, [download.file], download.shareHash);
    }
  } catch (err) {
    console.error("Retry download failed:", err);
  }
}
</script>

<style scoped>
.download-list {
  overflow-y: auto;
  padding-right: var(--space-2);
  flex-grow: 1;
  display: flex;
  flex-direction: column;
  min-height: 0;
}

.download-item-wrapper {
  margin-bottom: var(--space-2);
}

.download-item-wrapper.has-error {
  border-left: 3px solid var(--danger);
  padding-left: var(--space-2);
}

.download-item {
  display: flex;
  align-items: center;
  padding: var(--space-2) 0;
}

.file-icon {
  margin-right: var(--space-2);
  color: var(--textSecondary);
}

.lonely-message {
  display: flex;
  justify-content: center;
  align-items: center;
  min-height: 100px;
  text-align: center;
}
</style>
