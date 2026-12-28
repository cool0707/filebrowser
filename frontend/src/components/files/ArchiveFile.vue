<template>
  <div class="archive-file">
    <p class="file-name">{{ item.name }}</p>
    <h2 v-if="loading" class="message delayed">
      <LoadingSpinner size="medium" />
      <span>{{ t("general.loading", { suffix: "..." }) }}</span>
    </h2>
    <img v-else-if="kind === 'image'" :src="blobUrl" :alt="item.name" @error="fail" />
    <audio v-else-if="kind === 'audio'" :src="blobUrl" controls @error="fail"></audio>
    <video v-else-if="kind === 'video'" :src="blobUrl" controls playsinline @error="fail"></video>
    <iframe v-else-if="kind === 'pdf'" :src="blobUrl" :title="item.name"></iframe>
    <pre v-else-if="kind === 'text'">{{ text }}</pre>
    <div v-else class="none">
      <i class="material-symbols">feedback</i>
      <p>{{ message }}</p>
    </div>
    <a v-if="canDownload && !loading" class="button button--flat" :href="url" :download="item.name">
      {{ t("general.download", { suffix: "" }) }}
    </a>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { resourcesApi } from "@/api/index.js";
import LoadingSpinner from "@/components/LoadingSpinner.vue";
import { useI18n } from "@/i18n/index.ts";
import { state } from "@/store/index.ts";
import { type ArchiveItem, decodeText, looksBinary } from "@/utils/archiveTree.ts";
import { shouldUsePdfPreviewFallback } from "@/utils/pdfPreview.js";

const props = defineProps<{
  item: ArchiveItem;
  source: string;
  archivePath: string;
  canDownload: boolean;
}>();

defineOptions({ name: "ArchiveFile" });

/** The file is held in memory while it is shown */
const MAX_MEDIA_SIZE = 200 * 1024 * 1024;
const MAX_TEXT_SIZE = 2 * 1024 * 1024;

const { t } = useI18n();

const loading = ref(true);
const kind = ref<"image" | "audio" | "video" | "pdf" | "text" | "none">("none");
const message = ref("");
const text = ref("");
const blobUrl = ref("");
const controller = new AbortController();

const url = computed(() => resourcesApi.getArchiveEntryURL(props.source, props.archivePath, props.item.index));

function fail() {
  kind.value = "none";
  message.value = t("files.noPreview");
}

async function show() {
  if (!props.canDownload) {
    message.value = t("files.noDownloadAccess");
    return;
  }
  if (props.item.size > MAX_MEDIA_SIZE) return fail();
  const blob = await resourcesApi.fetchArchiveEntry(
    props.source, props.archivePath, props.item.index, controller.signal,
  );
  const type = blob.type.split("/")[0];
  if (type === "image" || type === "audio" || type === "video") {
    kind.value = type;
  } else if (blob.type === "application/pdf") {
    if (shouldUsePdfPreviewFallback()) {
      message.value = t("files.mobilePdfPreviewHint");
      return;
    }
    kind.value = "pdf";
  } else {
    if (blob.size > MAX_TEXT_SIZE) return fail();
    const bytes = new Uint8Array(await blob.arrayBuffer());
    if (looksBinary(bytes)) return fail();
    text.value = decodeText(bytes, state.user?.locale);
    kind.value = "text";
    return;
  }
  if (!controller.signal.aborted) blobUrl.value = URL.createObjectURL(blob);
}

onMounted(async () => {
  try {
    await show();
  } catch (err) {
    if (controller.signal.aborted) return;
    fail();
    const status = (err as { status?: number }).status;
    if (status === 423) message.value = t("files.archiveProtected");
    else if (status === 422) message.value = t("files.archiveUnreadable");
  }
  loading.value = false;
});

onBeforeUnmount(() => {
  controller.abort();
  if (blobUrl.value) URL.revokeObjectURL(blobUrl.value);
});
</script>

<style scoped>
.archive-file {
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: var(--space-4);
  align-items: center;
  justify-content: center;
  padding: var(--space-2) 0 var(--space-6);
}

.file-name {
  align-self: stretch;
  margin: 0;
  padding: var(--space-2);
  font-weight: var(--weight-normal);
  overflow-wrap: anywhere;
}

img,
video {
  max-width: 100%;
  max-height: 80vh;
  object-fit: contain;
}

audio {
  width: min(100%, 40em);
}

iframe {
  flex: 1;
  width: 100%;
  min-height: 80vh;
  border: none;
}

pre {
  flex: 1;
  box-sizing: border-box;
  width: 100%;
  margin: 0;
  padding: var(--space-2);
  overflow-wrap: anywhere;
  white-space: pre-wrap;
  user-select: text;
}

.none {
  text-align: center;
}

.none i {
  font-size: var(--symbol-2xl);
}
</style>
