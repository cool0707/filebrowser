<template>
  <div class="card-content">
    <OperationProgress v-show="busy" class="archive-progress" mode="placeholder" />
    <div v-show="!busy">
      <FileList
        v-if="picking"
        ref="fileList"
        :browse-path="browsePath"
        :browse-source="source"
        :show-folders="true"
        :show-files="false"
        :sortable="true"
        @update:selected="setDestination"
      />
      <template v-else>
        <p>{{ message }}</p>
        <p class="prompts-label">{{ destinationLabel }}</p>
        <button
          type="button"
          :aria-label="destinationAriaLabel"
          class="searchContext input clickable destination"
          @click="picking = true"
        >
          {{ t("general.path", { suffix: ":" }) }} {{ destPath }}{{ destSource ? ` (${destSource})` : "" }}
        </button>
        <slot />
        <div class="archive-options settings-items">
          <ToggleSwitch
            v-model="deleteAfter"
            class="item"
            :name="t('profileSettings.deleteAfterArchive')"
            :description="t('profileSettings.deleteAfterArchiveDescription')"
            @update:model-value="rememberDeleteAfter"
          />
        </div>
      </template>
    </div>
  </div>
  <FolderActions
    v-if="picking"
    v-model:busy="busy"
    :file-list="() => fileList"
    :can-create="getters.canCreateInSource(destSource || source)"
    :default-name="newFolderName"
  >
    <template #start>
      <button
        type="button"
        class="button button--flat button--grey"
        :aria-label="t('general.cancel')"
        :title="t('general.cancel')"
        @click="picking = false"
      >
        {{ t("general.cancel") }}
      </button>
    </template>
    <button
      type="button"
      class="button button--flat"
      :aria-label="t('general.select')"
      :title="t('general.select')"
      @click="picking = false"
    >
      {{ t("general.select") }}
    </button>
  </FolderActions>
  <DialogActions
    v-else
    :confirm-label="confirmLabel"
    :confirm-disabled="confirmDisabled || busy || !destPath"
    @confirm="emit('confirm')"
  />
</template>

<script setup lang="ts">
import { useI18n } from "@/i18n/index.ts";
import { ref, useTemplateRef } from "vue";
import { getters, mutations, state } from "@/store/index.ts";
import DialogActions from "@/components/DialogActions.vue";
import OperationProgress from "@/components/OperationProgress.vue";
import FileList, { type SelectionPayload } from "@/components/files/FileList.vue";
import FolderActions from "@/components/prompts/FolderActions.vue";
import ToggleSwitch from "@/components/settings/ToggleSwitch.vue";

const busy = defineModel<boolean>("busy", { required: true });
const destPath = defineModel<string>("destPath", { required: true });
const destSource = defineModel<string | null>("destSource", { required: true });
const deleteAfter = defineModel<boolean>("deleteAfter", { required: true });

/** What packing and unpacking an archive share: the destination, "delete after" and the progress. */
withDefaults(
  defineProps<{
    message: string;
    destinationLabel: string;
    destinationAriaLabel: string;
    confirmLabel: string;
    confirmDisabled?: boolean;
    /** Source of the items, and the folder the list opens with. */
    source: string;
    browsePath: string;
    newFolderName?: string;
  }>(),
  { confirmDisabled: false, newFolderName: "" },
);
const emit = defineEmits<{ confirm: [] }>();
defineSlots<{ default?(): unknown }>();

const { t } = useI18n();

const picking = ref(false);
const fileList = useTemplateRef<InstanceType<typeof FileList>>("fileList");

function setDestination({ path, source }: SelectionPayload) {
  if (!path) return;
  destPath.value = path;
  destSource.value = source ?? null;
}

function rememberDeleteAfter(value: boolean) {
  if (state.user.deleteAfterArchive !== value) {
    void mutations.updateCurrentUser({ deleteAfterArchive: value });
  }
}
</script>

<style scoped>
.archive-progress {
  min-height: 200px;
}

.destination {
  display: flex;
  align-items: center;
  justify-content: flex-start;
  width: 100%;
}

.archive-options {
  margin-top: var(--space-4);
}
</style>
