<template>
  <div class="card-content">
    <div class="settings-items">
      <SettingsButton class="item" :name="t('settings.configViewerOpen')" @activate="openConfigViewerPrompt" />
      <ToggleSwitch class="item" v-model="analyticsEnabled" :disabled="analyticsLoading || !publishSupported"
        @update:model-value="updateAnalytics" :name="t('settings.analyticsEnabled')"
        :description="t('settings.analyticsEnabledDescription')" />
      <SettingsButton class="item" :name="t('settings.analyticsView')" @activate="openAnalyticsPrompt" />
    </div>
  </div>
</template>

<script setup vapor>
import { onMounted, ref } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { notify } from "@/notify/index.ts";
import { mutations } from "@/store/index.ts";
import { getAnalytics, updateAnalytics as updateAnalyticsUtil } from "@/api/settings.js";
import ToggleSwitch from "@/components/settings/ToggleSwitch.vue";
import SettingsButton from "@/components/settings/SettingsButton.vue";

const { t } = useI18n();

const analyticsEnabled = ref(false);
const publishSupported = ref(false);
const analyticsLoading = ref(false);

async function loadAnalytics() {
  try {
    const status = await getAnalytics();
    analyticsEnabled.value = status.enabled;
    publishSupported.value = status.publishSupported;
  } catch (e) {
    console.error(e);
    notify.showErrorToast(e?.message || t("settings.analyticsLoadFailed"));
  }
}

async function updateAnalytics() {
  if (!publishSupported.value) {
    analyticsEnabled.value = false;
    return;
  }
  analyticsLoading.value = true;
  try {
    const status = await updateAnalyticsUtil({ enabled: analyticsEnabled.value });
    analyticsEnabled.value = status.enabled;
    notify.showSuccessToast(t("settings.settingsUpdated"));
  } catch (e) {
    console.error(e);
    notify.showErrorToast(e?.message || t("settings.analyticsUpdateFailed"));
    await loadAnalytics();
  } finally {
    analyticsLoading.value = false;
  }
}

function openAnalyticsPrompt() {
  mutations.showPrompt({
    name: "analytics-diagnostic",
    props: {
      title: t("settings.analyticsView"),
    },
  });
}

function openConfigViewerPrompt() {
  mutations.showPrompt({
    name: "config-viewer",
    props: {
      title: t("settings.configViewer"),
    },
  });
}

onMounted(async () => {
  await loadAnalytics();
});
</script>

<style scoped>
.card-content {
  margin-top: var(--space-4);
}
</style>
