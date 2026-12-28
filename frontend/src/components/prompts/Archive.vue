<template>
  <ArchiveDialog
    v-model:busy="creating"
    v-model:dest-path="destPath"
    v-model:dest-source="destSource"
    v-model:delete-after="deleteAfter"
    :message="t('prompts.archiveMessage')"
    :destination-label="t('prompts.archiveDestination')"
    destination-aria-label="archive-destination"
    :confirm-label="t('prompts.archive')"
    :source="source"
    :browse-path="currentPath"
    @confirm="submit"
  >
    <p class="prompts-label">{{ t("prompts.archiveName") }}</p>
    <input
      v-model.trim="archiveName"
      class="input"
      type="text"
      :placeholder="defaultArchiveName"
    />
    <p class="prompts-label">{{ t("general.format", { suffix: ":" }) }}</p>
    <ExpandDropdown
      v-model="format"
      :options="formatOptions"
      :aria-label="t('general.format')"
    />
    <p v-if="format === 'tar.gz'" class="prompts-label">{{ t("prompts.archiveCompression") }}</p>
    <input
      v-if="format === 'tar.gz'"
      v-model.number="compression"
      class="input"
      type="number"
      min="0"
      max="9"
    />
  </ArchiveDialog>
</template>

<script setup vapor>
import { computed, onMounted, ref } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { state, mutations, getters } from "@/store/index.ts";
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
  items: {
    type: Array,
    required: true,
  },
  source: {
    type: String,
    required: true,
  },
  currentPath: {
    type: String,
    default: "/",
  },
});

const { t } = useI18n();

const destPath = ref("/");
const destSource = ref(null);
const archiveName = ref("");
const format = ref("zip");
const compression = ref(0);
const creating = ref(false);
const deleteAfter = ref(state.user?.deleteAfterArchive === true);

const formatOptions = computed(() => [
  { value: "zip", label: "zip" },
  { value: "tar.gz", label: "tar.gz" },
]);

const defaultArchiveName = computed(() => format.value === "tar.gz" ? "archive.tar.gz" : "archive.zip");

const fullDestination = computed(() => {
  const name = archiveName.value || defaultArchiveName.value;
  const base = (destPath.value || "/").replace(/\/+$/, "");
  const path = base === "" ? `/${name}` : `${base}/${name}`;
  return path.replace(/\/+/g, "/");
});

async function submit() {
  if (!destPath.value) return;
  creating.value = true;
  try {
    let dest = fullDestination.value;
    const ext = format.value === "tar.gz" ? ".tar.gz" : ".zip";
    if (!dest.endsWith(".zip") && !dest.endsWith(".tar.gz") && !dest.endsWith(".tgz")) {
      dest = dest + ext;
    }
    const payload = {
      fromSource: props.source,
      paths: props.items.map((it) => (typeof it === "string" ? it : it.path)),
      destination: dest,
      format: format.value,
      compression: compression.value,
    };
    if (destSource.value && destSource.value !== props.source) {
      payload.toSource = destSource.value;
    }
    if (deleteAfter.value) {
      payload.deleteAfter = true;
    }
    await resourcesApi.createArchive(payload);
    mutations.setReload(true);
    mutations.closeTopPrompt();

    const localDestSource = destSource.value || props.source;
    const archivePath = dest;
    notify.showSuccess(t("prompts.archiveSuccess"), {
      icon: "folder",
      buttons: archivePath
        ? [
            goToItemNotificationButton(
              t("buttons.goToItem"),
              localDestSource,
              archivePath,
              getters.isShare()
            ),
          ]
        : undefined,
    });
  } catch (err) {
    console.error(err);
  } finally {
    creating.value = false;
  }
}

onMounted(() => {
  if (props.currentPath) {
    destPath.value = props.currentPath.replace(/\/+$/, "") || "/";
    if (!destPath.value.startsWith("/")) destPath.value = `/${destPath.value}`;
  }
});
</script>
