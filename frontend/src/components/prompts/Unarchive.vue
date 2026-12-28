<template>
  <ArchiveDialog
    v-model:busy="isLoading"
    v-model:dest-path="destPath"
    v-model:dest-source="destSource"
    v-model:delete-after="deleteAfter"
    :message="t('prompts.unarchiveMessage')"
    :destination-label="t('prompts.unarchiveDestination')"
    destination-aria-label="unarchive-destination"
    :confirm-label="t('prompts.unarchive')"
    :confirm-disabled="!encodingReady"
    :source="itemSource"
    :browse-path="parentPath"
    :new-folder-name="defaultNewDirName"
    @confirm="submit"
  >
    <section v-if="isZip" class="encoding-options" aria-live="polite">
      <label for="zip-filename-encoding" class="prompts-label">{{ t("prompts.zipFilenameEncoding") }}</label>
      <p v-if="encodingLoading">{{ t("prompts.zipEncodingLoading") }}</p>
      <template v-else-if="encodingError">
        <p role="alert">{{ t("prompts.zipEncodingError") }}</p>
        <button type="button" class="button button--outline" @click="loadEncodingPreview">
          {{ t("prompts.zipEncodingRetry") }}
        </button>
      </template>
      <template v-else>
        <ExpandDropdown
          v-model="filenameEncoding"
          input-id="zip-filename-encoding"
          :options="encodingOptions"
          :default-placeholder-if-empty="t('prompts.zipEncodingChoose')"
          :aria-label="t('prompts.zipFilenameEncoding')"
        />
        <p>{{ t("prompts.zipEncodingHint") }}</p>
        <template v-if="filenamePreview.length">
          <p class="prompts-label">{{ t("prompts.zipFilenamePreview") }}</p>
          <ul class="filename-preview">
            <li v-for="(name, index) in filenamePreview" :key="index">{{ name }}</li>
          </ul>
        </template>
        <p v-else-if="!encodingCandidates.length" role="alert">{{ t("prompts.zipEncodingUnavailable") }}</p>
      </template>
    </section>
  </ArchiveDialog>
</template>

<script setup vapor>
import { computed, onMounted, ref } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { state, mutations, getters } from "@/store/index.ts";
import { url } from "@/utils/index.ts";
import { notify } from "@/notify/index.ts";
import { resourcesApi } from "@/api/index.js";
import { goToItemNotificationButton } from "@/utils/notificationActions.js";
import ArchiveDialog from "@/components/prompts/ArchiveDialog.vue";
import ExpandDropdown from "@/components/settings/ExpandDropdown.vue";

const props = defineProps({
  promptId: {
    type: [String, Number],
    default: null,
  },
  item: {
    type: Object,
    required: true,
  },
});

const { t } = useI18n();

const destPath = ref("/");
const destSource = ref(null);
const deleteAfter = ref(state.user?.deleteAfterArchive === true);
const isLoading = ref(false);
const encodingLoading = ref(true);
const encodingError = ref(false);
const encodingCandidates = ref([]);
const filenameEncoding = ref("");
const suggestedEncoding = ref("");

const isZip = computed(() => (itemPath.value || "").toLowerCase().endsWith(".zip"));
const encodingReady = computed(() => !isZip.value || (!encodingLoading.value && !encodingError.value && !!filenameEncoding.value));

const encodingOptions = computed(() => encodingCandidates.value.map(({ encoding }) => ({
  value: encoding,
  label: encoding === suggestedEncoding.value ? `${encoding} (${t("prompts.zipEncodingSuggested")})` : encoding,
})));

const filenamePreview = computed(() => encodingCandidates.value.find((candidate) => candidate.encoding === filenameEncoding.value)?.names || []);
const itemSource = computed(() => props.item.source || props.item.fromSource);
const itemPath = computed(() => props.item.path || props.item.from);

const parentPath = computed(() => {
  if (!itemPath.value) return "/";
  return `${url.removeLastDir(itemPath.value)}/`;
});

const defaultNewDirName = computed(() => {
  const name = props.item?.name || "";
  const lower = name.toLowerCase();
  if (lower.endsWith(".tar.gz")) return name.slice(0, -7);
  if (lower.endsWith(".tgz")) return name.slice(0, -4);
  if (lower.endsWith(".zip")) return name.slice(0, -4);
  return name;
});

async function loadEncodingPreview() {
  encodingLoading.value = true;
  encodingError.value = false;
  filenameEncoding.value = "";
  try {
    const result = await resourcesApi.unarchive({
      fromSource: itemSource.value,
      toSource: destSource.value || itemSource.value,
      path: itemPath.value,
      destination: destPath.value,
      preview: true,
    });
    encodingCandidates.value = result.candidates;
    suggestedEncoding.value = result.suggested;
    filenameEncoding.value = result.suggested;
  } catch {
    encodingError.value = true;
  } finally {
    encodingLoading.value = false;
  }
}

async function submit() {
  if (!destPath.value || !encodingReady.value || isLoading.value) return;
  isLoading.value = true;
  try {
    const toSource = destSource.value || itemSource.value;
    await resourcesApi.unarchive({
      fromSource: itemSource.value,
      toSource: toSource !== itemSource.value ? toSource : undefined,
      path: itemPath.value,
      destination: destPath.value,
      deleteAfter: deleteAfter.value,
      ...(isZip.value && { filenameEncoding: filenameEncoding.value }),
    });
    mutations.setReload(true);
    mutations.closeTopPrompt();

    const localDestPath = destPath.value;
    const localDestSource = toSource;
    notify.showSuccess(t("prompts.unarchiveSuccess"), {
      icon: "folder",
      buttons: localDestPath
        ? [
            goToItemNotificationButton(
              t("buttons.goToItem"),
              localDestSource || state.shareInfo?.hash,
              localDestPath,
              getters.isShare()
            ),
          ]
        : undefined,
    });
  } catch (err) {
    console.error(err);
  } finally {
    isLoading.value = false;
  }
}

onMounted(() => {
  destPath.value = parentPath.value || "/";
  destSource.value = itemSource.value;
  if (isZip.value) void loadEncodingPreview();
});
</script>

<style scoped>
.encoding-options {
  margin-top: var(--space-4);
}

.encoding-options label {
  display: block;
}

.filename-preview {
  max-height: 10em;
  overflow: auto;
  overflow-wrap: anywhere;
}
</style>
