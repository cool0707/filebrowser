<template>
  <div class="card-content">
    <p class="shared-files">
      <i class="material-symbols" aria-hidden="true">upload_file</i>
      <span class="shared-name">{{ label }}</span>
      <span>{{ size }}</span>
    </p>
    <FileList
      ref="fileList"
      :browse-source="firstSource"
      browse-path="/"
      hide-path-chrome
      v-model:filter-query="filterQuery"
      @update:selected="updateDestination"
    >
      <template #sticky>
        <PathPickerButton
          v-model:path="path"
          v-model:source="source"
          :placeholder="t('sidebar.chooseSource')"
          @navigate="showPicked"
        />
      </template>
    </FileList>
  </div>
  <FolderActions v-model:busy="busy" :file-list="() => fileList" :can-create="canUpload">
    <template #start>
      <ListingFilter v-model="filterQuery" :disabled="busy" />
    </template>
    <button type="button" class="button" :disabled="busy || !canUpload" @click="upload">
      {{ t("general.upload") }}
    </button>
  </FolderActions>
</template>

<script setup vapor lang="ts">
import { computed, nextTick, ref, useTemplateRef } from "vue";
import { useI18n } from "@/i18n/index.ts";
import FileList, { type SelectionPayload } from "@/components/files/FileList.vue";
import ListingFilter from "@/components/files/ListingFilter.vue";
import PathPickerButton from "@/components/files/PathPickerButton.vue";
import FolderActions from "@/components/prompts/FolderActions.vue";
import { getters, mutations, state } from "@/store/index.ts";
import { getHumanReadableFilesize } from "@/utils/filesizes.js";
import { uploadToFolder } from "@/utils/shareTarget.ts";

/** Asks for the folder of files that another app shared with this one. */
const props = defineProps<{ promptId?: number; files: File[] }>();

defineOptions({ name: "SaveShared" });

const { t } = useI18n();

const firstSource = state.sources.current || Object.keys(state.sources.info)[0] || "";
const source = ref(firstSource);
const path = ref("/");
const busy = ref(false);
const filterQuery = ref("");
const fileList = useTemplateRef<InstanceType<typeof FileList> & { jumpTo: (source: string, path: string) => unknown }>("fileList");

const label = computed(() =>
  props.files.length === 1 ? props.files[0]?.name : `${props.files.length} ${t("general.files", { suffix: "" })}`,
);
const size = computed(() => getHumanReadableFilesize(props.files.reduce((sum, file) => sum + file.size, 0)));
const canUpload = computed(() => source.value !== "" && getters.canCreateInSource(source.value));

function updateDestination(picked: SelectionPayload) {
  if (!picked.path) return;
  path.value = picked.path;
  source.value = picked.source || source.value;
}

async function showPicked() {
  await nextTick();
  fileList.value?.jumpTo(source.value, path.value);
}

function upload() {
  mutations.closeTopPrompt(props.promptId);
  void uploadToFolder(props.files, source.value, path.value);
}
</script>

<style scoped>
.shared-files {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  margin: 0 0 var(--space-4);
}

.shared-name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.shared-files > :not(.shared-name) {
  flex: none;
}
</style>
