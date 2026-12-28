<template>
  <div class="card-content">
    <Errors v-if="error" :errorCode="error.status" />
    <div v-else-if="loading" class="loading-hint">
      <LoadingSpinner size="medium" />
    </div>
    <template v-else>
      <div class="settings-items">
        <div class="settings-select-input item">
          <div class="no-padding">
            <label for="accelDevice">{{ t("media.accelDevice") }}</label>
            <HelpTooltipIcon v-if="accelDeviceLocked" :text="t('settings.lockedFromConfig')" />
          </div>
          <ExpandDropdown
            input-id="accelDevice"
            :model-value="accelDeviceSelectValue"
            :options="accelDeviceSelectOptions"
            :aria-label="t('media.accelDevice')"
            :disabled="accelDeviceLocked"
            @update:model-value="onAccelDeviceChange" />
        </div>
        <ToggleSwitch class="item" v-model="media.alwaysUseFfmpeg"
          :disabled="isLocked('alwaysUseFfmpeg')"
          :value-tooltip="fieldTooltip('alwaysUseFfmpeg')"
          :name="t('media.alwaysUseFfmpeg')"
          :description="t('media.alwaysUseFfmpegDescription')"
          @update:model-value="save" />
        <ToggleSwitch class="item" v-model="media.alwaysUseOnlyOffice"
          :disabled="isLocked('alwaysUseOnlyOffice')"
          :value-tooltip="fieldTooltip('alwaysUseOnlyOffice')"
          :name="t('media.alwaysUseOffice')"
          :description="t('media.alwaysUseOfficeDescription')"
          @update:model-value="save" />
        <ToggleSwitch class="item" v-model="media.debug" :name="t('media.debug')"
          :disabled="isLocked('debug')"
          :value-tooltip="fieldTooltip('debug')"
          :description="t('media.debugDescription')"
          @update:model-value="save" />
        <SettingsButton class="item"
          :name="t('media.imageVideoConversionFormats')"
          @activate="openConversionFormats" />
      </div>

      <div class="settings-items">
        <h3>{{ t("media.transcode") }}</h3>
        <ToggleSwitch class="item" v-model="media.transcode.enabled"
          :disabled="isLocked('transcode.enabled')"
          :value-tooltip="fieldTooltip('transcode.enabled')"
          :name="t('media.transcodeEnabled')"
          @update:model-value="save" />
        <SettingsButton class="item"
          :name="t('media.transcodeSettings')"
          :disabled="!media.transcode.enabled"
          @activate="openTranscodeSettings" />
      </div>

      <div class="settings-items">
        <h3>{{ t("media.shadowRegressions") }}</h3>
        <SettingsButton class="item"
          :name="t('media.shadowRegressionsView')"
          @activate="openShadowRegressions" />
      </div>
    </template>
  </div>
</template>

<script setup vapor>
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { notify } from "@/notify/index.ts";
import { mutations } from "@/store/index.ts";
import { eventBus } from "@/store/eventBus.ts";
import { getMediaSettings } from "@/api/settings.js";
import ToggleSwitch from "@/components/settings/ToggleSwitch.vue";
import SettingsButton from "@/components/settings/SettingsButton.vue";
import ExpandDropdown from "@/components/settings/ExpandDropdown.vue";
import HelpTooltipIcon from "@/components/HelpTooltipIcon.vue";
import LoadingSpinner from "@/components/LoadingSpinner.vue";
import Errors from "@/views/Errors.vue";
import {
  MEDIA_SETTINGS_CHANGED_EVENT,
  emptyMediaSettings,
  mergeMediaSettings,
  saveMediaSettingsPatch,
} from "@/utils/mediaSettings.js";

const { t } = useI18n();

const media = ref(emptyMediaSettings());
const error = ref(null);
const loading = ref(true);
const mediaSettingsHandler = ref(null);
/** Media settings pinned in the config file cannot be changed here. */
const lockedFromConfigPaths = ref([]);
const lockMessage = ref("");
/** Selectable acceleration devices reported by the backend (no "auto" entry). */
const accelDeviceOptions = ref([]);
/** Device id that accelDevice "auto" resolves to on this host ("" = software only). */
const autoAccelDevice = ref("");

const accelDeviceLocked = computed(() => isLocked("hardwareAcceleration") || isLocked("accelDevice"));

const accelDeviceSelectOptions = computed(() => {
  const options = Array.isArray(accelDeviceOptions.value) ? accelDeviceOptions.value : [];
  return options.map((option) => ({
    value: option.id,
    label: option.label || option.id,
  }));
});

/** "auto" is never listed; show the device it resolves to instead. */
const accelDeviceSelectValue = computed(() => {
  if (media.value.accelDevice === "auto") {
    return autoAccelDevice.value || "software";
  }
  return media.value.accelDevice;
});

async function load({ silent = false } = {}) {
  if (!silent) {
    loading.value = true;
  }
  try {
    const data = await getMediaSettings();
    media.value = mergeMediaSettings(data);
    accelDeviceOptions.value = Array.isArray(data?.accelDeviceOptions)
      ? data.accelDeviceOptions
      : [];
    autoAccelDevice.value = typeof data?.autoAccelDevice === "string" ? data.autoAccelDevice : "";
    lockedFromConfigPaths.value = Array.isArray(data?.lockedFromConfigPaths)
      ? data.lockedFromConfigPaths
      : [];
    lockMessage.value = typeof data?.lockMessage === "string" ? data.lockMessage : "";
    error.value = null;
  } catch (e) {
    error.value = e;
  } finally {
    loading.value = false;
  }
}

function isLocked(path) {
  return lockedFromConfigPaths.value.includes(path);
}

function fieldTooltip(path, fallback = "") {
  return isLocked(path) ? t("settings.lockedFromConfig") : fallback;
}

function onAccelDeviceChange(value) {
  // Picking the device auto resolves to keeps the stored "auto" so the
  // fallback chain (iGPU -> dGPU -> software) still applies.
  const isAutoDevice = autoAccelDevice.value && value === autoAccelDevice.value;
  media.value.accelDevice = isAutoDevice ? "auto" : value;
  void save();
}

function openConversionFormats() {
  mutations.showPrompt({
    name: "media-conversion-formats",
    props: {
      title: t("media.imageVideoConversionFormats"),
      lockedFromConfigPaths: lockedFromConfigPaths.value,
      lockMessage: lockMessage.value,
    },
  });
}

function openShadowRegressions() {
  mutations.showPrompt({
    name: "shadow-regressions",
    props: {
      title: t("media.shadowRegressionsView"),
    },
  });
}

function openTranscodeSettings() {
  mutations.showPrompt({
    name: "media-transcode-settings",
    props: {
      title: t("media.transcodeSettings"),
      lockedFromConfigPaths: lockedFromConfigPaths.value,
      lockMessage: lockMessage.value,
    },
  });
}

/** Only patch the fields owned by this section so prompt edits are not clobbered. */
async function save() {
  try {
    const { skipped, media: localMedia } = await saveMediaSettingsPatch({
      accelDevice: media.value.accelDevice,
      alwaysUseFfmpeg: media.value.alwaysUseFfmpeg,
      alwaysUseOnlyOffice: media.value.alwaysUseOnlyOffice,
      debug: media.value.debug,
      transcode: { enabled: media.value.transcode.enabled },
    }, lockedFromConfigPaths.value);
    if (skipped) {
      notify.showSuccessToast(lockMessage.value || t("settings.lockedFromConfig"));
      return;
    }
    media.value = localMedia;
    void mutations.syncMediaSettings();
    notify.showSuccessToast(t("settings.settingsUpdated"));
  } catch (e) {
    notify.showError(e?.message || t("media.updateFailed"));
    // Show the values the server still has
    await load({ silent: true });
  }
}

onMounted(() => {
  mediaSettingsHandler.value = () => {
    void load({ silent: true });
    // Keep the shared live view of media settings in sync after a save.
    void mutations.syncMediaSettings();
  };
  eventBus.on(MEDIA_SETTINGS_CHANGED_EVENT, mediaSettingsHandler.value);
  void load();
});

onBeforeUnmount(() => {
  if (mediaSettingsHandler.value) {
    eventBus.off(MEDIA_SETTINGS_CHANGED_EVENT, mediaSettingsHandler.value);
    mediaSettingsHandler.value = null;
  }
});
</script>

<style scoped>
.item {
  padding: var(--space-4);
}

.settings-select-input {
  display: flex;
  align-items: center;
  justify-content: space-between;
  width: 100%;
}

.settings-select-input .no-padding {
  display: flex;
  padding: 0;
  align-items: center;
}

.settings-select-input .expand-dropdown {
  max-width: 20em;
}
</style>
