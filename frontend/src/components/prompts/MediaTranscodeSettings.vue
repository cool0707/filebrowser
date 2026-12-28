<template>
  <div class="card-content">
    <div v-if="loading" class="loading-hint">
      <LoadingSpinner size="medium" />
    </div>
    <template v-else>
      <div class="settings-items">
        <SettingsNumberInput
          v-model="media.transcode.maxConcurrent"
          input-id="transcodeMaxConcurrent"
          :label="t('media.transcodeMaxConcurrent')"
          :help="fieldTooltip('transcode.maxConcurrent') || t('media.transcodeMaxConcurrentHelp')"
          :min="1"
          :disabled="isLocked('transcode.maxConcurrent')"
          :input-title="fieldTooltip('transcode.maxConcurrent')"
        />
        <SettingsNumberInput
          v-model="media.transcode.maxConcurrentPerUser"
          input-id="transcodeMaxConcurrentPerUser"
          :label="t('media.transcodeMaxConcurrentPerUser')"
          :help="fieldTooltip('transcode.maxConcurrentPerUser') || t('media.transcodeMaxConcurrentPerUserHelp')"
          :min="1"
          :disabled="isLocked('transcode.maxConcurrentPerUser')"
          :input-title="fieldTooltip('transcode.maxConcurrentPerUser')"
        />
        <SettingsNumberInput
          v-model="media.transcode.cacheMaxSizeMB"
          input-id="transcodeCacheMaxSizeMB"
          :label="t('media.transcodeCacheMaxSizeMB')"
          :help="fieldTooltip('transcode.cacheMaxSizeMB') || t('media.transcodeCacheMaxSizeMBHelp')"
          :min="0"
          :disabled="isLocked('transcode.cacheMaxSizeMB')"
          :input-title="fieldTooltip('transcode.cacheMaxSizeMB')"
        />
        <SettingsNumberInput
          v-model="media.transcode.cacheRetentionH"
          input-id="transcodeCacheRetentionH"
          :label="t('media.transcodeCacheRetentionH')"
          :help="fieldTooltip('transcode.cacheRetentionH') || t('media.transcodeCacheRetentionHHelp')"
          :min="1"
          :disabled="isLocked('transcode.cacheRetentionH')"
          :input-title="fieldTooltip('transcode.cacheRetentionH')"
        />
        <SettingsNumberInput
          v-model="media.transcode.readRate"
          input-id="transcodeReadRate"
          :label="t('media.transcodeReadRate')"
          :help="fieldTooltip('transcode.readRate') || t('media.transcodeReadRateHelp')"
          :min="1"
          :step="0.5"
          :disabled="isLocked('transcode.readRate')"
          :input-title="fieldTooltip('transcode.readRate')"
        />
      </div>

      <div v-for="profile in profiles" :key="profile.id" class="settings-items">
        <h3>{{ profile.label() }}</h3>
        <ToggleSwitch
          class="item"
          v-model="media.transcode.profiles[profile.id].enabled"
          :disabled="isLocked(`transcode.profiles.${profile.id}.enabled`)"
          :value-tooltip="fieldTooltip(`transcode.profiles.${profile.id}.enabled`)"
          :name="t('media.transcodeProfileEnabled')"
          :description="t('media.transcodeProfileEnabledDescription')"
        />
        <SettingsNumberInput
          v-model="media.transcode.profiles[profile.id].maxResolution"
          :input-id="`profile-${profile.id}-maxResolution`"
          :label="t('media.transcodeProfileMaxResolution')"
          :help="fieldTooltip(`transcode.profiles.${profile.id}.maxResolution`) || t('media.transcodeProfileMaxResolutionHelp')"
          :min="0"
          :disabled="isLocked(`transcode.profiles.${profile.id}.maxResolution`)"
          :input-title="fieldTooltip(`transcode.profiles.${profile.id}.maxResolution`)"
        />
        <SettingsNumberInput
          v-model="media.transcode.profiles[profile.id].avgBitrateKbps"
          :input-id="`profile-${profile.id}-avgBitrate`"
          :label="t('media.transcodeProfileAvgBitrate')"
          :help="fieldTooltip(`transcode.profiles.${profile.id}.avgBitrateKbps`) || t('media.transcodeProfileAvgBitrateHelp')"
          :min="0"
          :disabled="isLocked(`transcode.profiles.${profile.id}.avgBitrateKbps`)"
          :input-title="fieldTooltip(`transcode.profiles.${profile.id}.avgBitrateKbps`)"
        />
        <div class="settings-number-input item">
          <div class="no-padding">
            <label :for="`profile-${profile.id}-encoderBackend`">{{ t("media.encoderBackend") }}</label>
            <HelpTooltipIcon :text="fieldTooltip(`transcode.profiles.${profile.id}.encoderBackend`) || t('media.transcodeProfileEncoderBackendHelp')" />
          </div>
          <ExpandDropdown
            :input-id="`profile-${profile.id}-encoderBackend`"
            v-model="media.transcode.profiles[profile.id].encoderBackend"
            :options="backendSelectOptions"
            :aria-label="t('media.encoderBackend')"
            :disabled="isLocked(`transcode.profiles.${profile.id}.encoderBackend`)" />
        </div>
      </div>
    </template>
  </div>

  <DialogActions :cancel-disabled="saving" :confirm-disabled="saving || loading" @confirm="save" />
</template>

<script setup vapor lang="ts">
import { computed, ref } from "vue";
import { useI18n } from "@/i18n/index.ts";
import DialogActions from "@/components/DialogActions.vue";
import HelpTooltipIcon from "@/components/HelpTooltipIcon.vue";
import LoadingSpinner from "@/components/LoadingSpinner.vue";
import ExpandDropdown from "@/components/settings/ExpandDropdown.vue";
import SettingsNumberInput from "@/components/settings/SettingsNumberInput.vue";
import ToggleSwitch from "@/components/settings/ToggleSwitch.vue";
import { useMediaSettings } from "@/composables/useMediaSettings.ts";
import { MEDIA_TRANSCODE_PROFILES as profiles } from "@/utils/mediaSettings.js";

const props = withDefaults(
  defineProps<{
    promptId?: string | number;
    /** Media settings pinned in the config file cannot be changed here. */
    lockedFromConfigPaths?: string[];
  }>(),
  { promptId: undefined, lockedFromConfigPaths: () => [] },
);
defineOptions({ name: "MediaTranscodeSettings" });

const { t } = useI18n();

/** H.264 encoder backends reported by the backend (hardware ones only when usable). */
const encoderBackends = ref<{ id: string; label?: string }[]>([]);
const backendSelectOptions = computed(() => [
  { value: "", label: t("general.default") },
  ...encoderBackends.value.map(({ id, label }) => ({ value: id, label: label || id })),
]);

const { media, loading, saving, isLocked, fieldTooltip, save } = useMediaSettings(
  "transcode",
  () => props.lockedFromConfigPaths,
  (data) => {
    encoderBackends.value = Array.isArray(data?.encoderBackendOptions) ? data.encoderBackendOptions : [];
  },
);
</script>

<style scoped>
.settings-number-input .expand-dropdown {
  max-width: 16em;
}
</style>
