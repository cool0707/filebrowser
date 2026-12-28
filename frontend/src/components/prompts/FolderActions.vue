<template>
  <div class="card-actions split-buttons">
    <template v-if="naming">
      <button
        type="button"
        class="button button--flat button--grey"
        :disabled="busy"
        :aria-label="t('general.cancel')"
        :title="t('general.cancel')"
        @click="naming = false"
      >
        {{ t("general.cancel") }}
      </button>
      <input
        ref="nameInput"
        v-model.trim="name"
        class="input new-dir-input"
        :class="{ 'form-invalid': !nameIsFree }"
        :placeholder="t('files.newFolderMessage')"
        @keydown.enter.stop.prevent="create"
      />
      <button
        type="button"
        class="button button--flat"
        :disabled="busy || !name || !nameIsFree"
        @click="create"
      >
        {{ t("general.create") }}
      </button>
    </template>
    <template v-else>
      <slot name="start" />
      <button
        v-if="canCreate"
        type="button"
        class="button button--flat"
        :disabled="busy"
        :aria-label="t('files.newFolder')"
        :title="t('files.newFolder')"
        @click="startNaming"
      >
        {{ t("files.newFolder") }}
      </button>
      <slot />
    </template>
  </div>
</template>

<script setup vapor lang="ts">
import { useI18n } from "@/i18n/index.ts";
import { computed, nextTick, ref, useTemplateRef } from "vue";
import { resourcesApi } from "@/api/index.js";
import { getters, mutations } from "@/store/index.ts";

/** What this uses of the FileList of the dialog. */
interface Picker {
  items: { name: string }[];
  path: string;
  source: string | null | undefined;
  fillOptions: (listing: Awaited<ReturnType<typeof resourcesApi.fetchFiles>>) => unknown;
}

/** True while a folder is being made. The dialog may set it for its own work too. */
const busy = defineModel<boolean>("busy", { required: true });

/**
 * The bottom bar of a dialog that picks a folder. "New folder" turns the bar
 * into a name field and creates the folder in the one the list shows.
 */
const props = withDefaults(
  defineProps<{
    /** Called when needed, since the list is a template ref of the dialog. */
    fileList: () => Picker | null | undefined;
    canCreate: boolean;
    /** Suggested name of the new folder. */
    defaultName?: string;
  }>(),
  { defaultName: "" },
);

defineSlots<{ start?(): unknown; default?(): unknown }>();

const { t } = useI18n();

const naming = ref(false);
const name = ref("");
const nameInput = useTemplateRef<HTMLInputElement>("nameInput");

const nameIsFree = computed(() => {
  const wanted = name.value.toLowerCase();
  return !props.fileList()?.items?.some((item) => item.name !== ".." && item.name.toLowerCase() === wanted);
});

async function startNaming() {
  name.value = props.defaultName;
  naming.value = true;
  await nextTick();
  nameInput.value?.focus();
}

async function create() {
  const list = props.fileList();
  if (!list || busy.value || !name.value || !nameIsFree.value) return;
  const { path, source } = list;
  const newPath = `${path.endsWith("/") ? path : `${path}/`}${name.value}/`;
  busy.value = true;
  try {
    if (getters.isShare()) {
      await resourcesApi.postPublic(getters.shareHash(), newPath, "", false, undefined, {}, true);
      list.fillOptions(await resourcesApi.fetchFilesPublic(path, getters.shareHash()));
    } else {
      await resourcesApi.post(source ?? undefined, newPath, "", false, undefined, {}, true);
      list.fillOptions(await resourcesApi.fetchFiles(source ?? undefined, path));
    }
    mutations.setReload(true);
    naming.value = false;
  } catch (error) {
    console.error("Error creating directory:", error);
  } finally {
    busy.value = false;
  }
}
</script>
