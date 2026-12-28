<template>
  <div class="card-content">
    <div class="settings-items">
      <SettingsNumberInput
        v-model="localuser.fileLoading.maxConcurrentUpload"
        input-id="maxConcurrentUpload"
        :label="t('fileLoading.maxConcurrentUpload')"
        range
        :min="1"
        :max="10"
        @change="updateSettings"
      />
      <SettingsNumberInput
        v-model="localuser.fileLoading.uploadChunkSizeMb"
        input-id="uploadChunkSizeMb"
        :label="t('fileLoading.uploadChunkSizeMb')"
        :help="t('fileLoading.uploadChunkSizeMbHelp')"
        :min="0"
        @change="updateSettings"
      />
      <SettingsNumberInput
        v-model="localuser.fileLoading.downloadChunkSizeMb"
        input-id="downloadChunkSizeMb"
        :label="t('fileLoading.downloadChunkSizeMb')"
        :help="t('fileLoading.downloadChunkSizeMbHelp')"
        :min="0"
        @change="updateSettings"
      />
      <SettingsNumberInput
        v-model="localuser.fileLoading.uploadStallTimeoutSeconds"
        input-id="uploadStallTimeoutSeconds"
        :label="t('fileLoading.uploadStallTimeoutSeconds')"
        :min="1"
        @change="updateSettings"
      />
      <ToggleSwitch class="item" v-model="localuser.fileLoading.clearAll" @change="updateSettings"
        :name="t('fileLoading.clearAll')" />
      <ToggleSwitch class="item" v-model="localuser.fileLoading.preserveModTime" @change="updateSettings"
        :name="t('fileLoading.preserveModTime')" />
    </div>
  </div>
</template>

<script setup vapor>
import { onMounted, ref } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { notify } from "@/notify/index.ts";
import SettingsNumberInput from "@/components/settings/SettingsNumberInput.vue";
import { state, mutations } from "@/store/index.ts";
import ToggleSwitch from "@/components/settings/ToggleSwitch.vue";

const { t } = useI18n();

const localuser = ref({
  fileLoading: {
    clearAll: false,
    preserveModTime: false,
    maxConcurrentUpload: null,
    uploadChunkSizeMb: null,
    downloadChunkSizeMb: null,
    uploadStallTimeoutSeconds: null,
  },
});

async function updateSettings() {
  const values = localuser.value.fileLoading;
  // An emptied or negative number falls back to its default
  const atLeast = (value, min, fallback) => (Number(value) >= min && value !== "" ? Number(value) : fallback);
  values.uploadChunkSizeMb = atLeast(values.uploadChunkSizeMb, 0, 10);
  values.downloadChunkSizeMb = atLeast(values.downloadChunkSizeMb, 0, 0);
  values.uploadStallTimeoutSeconds = atLeast(values.uploadStallTimeoutSeconds, 1, 10);
  try {
    await mutations.updateCurrentUser({ fileLoading: { ...values } });
    notify.showSuccessToast(t("settings.settingsUpdated"));
  } catch (e) {
    console.error(e);
    notify.showError(e?.message || e);
  }
}

onMounted(() => {
  localuser.value = JSON.parse(JSON.stringify(state.user));
  if (!localuser.value.fileLoading) {
    localuser.value.fileLoading = {};
  }
  if (localuser.value.fileLoading.downloadChunkSizeMb === undefined || localuser.value.fileLoading.downloadChunkSizeMb === null) {
    localuser.value.fileLoading.downloadChunkSizeMb = 0;
  }
  if (!(localuser.value.fileLoading.uploadStallTimeoutSeconds > 0)) {
    localuser.value.fileLoading.uploadStallTimeoutSeconds = 10;
  }
});
</script>

<style scoped>
.item {
  padding: var(--space-4);
}
</style>
