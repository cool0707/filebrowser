<template>
  <div class="card-content">
    <div v-if="loading" class="loading-hint">
      <LoadingSpinner size="medium" />
    </div>
    <template v-else>
      <template v-for="group in groups" :key="group.key">
        <div v-if="Object.keys(media.convert[group.key] ?? {}).length" class="settings-items">
          <h3>{{ group.label }}</h3>
          <ToggleSwitch
            v-for="(_, format) in media.convert[group.key]"
            :key="format"
            v-model="media.convert[group.key][format]"
            class="item"
            :disabled="isLocked(`convert.${group.key}.${format}`)"
            :value-tooltip="fieldTooltip(`convert.${group.key}.${format}`)"
            :name="String(format)"
          />
        </div>
      </template>
    </template>
  </div>

  <DialogActions :cancel-disabled="saving" :confirm-disabled="saving || loading" @confirm="save" />
</template>

<script setup vapor lang="ts">
import { useI18n } from "@/i18n/index.ts";
import DialogActions from "@/components/DialogActions.vue";
import LoadingSpinner from "@/components/LoadingSpinner.vue";
import ToggleSwitch from "@/components/settings/ToggleSwitch.vue";
import { useMediaSettings } from "@/composables/useMediaSettings.ts";

const props = withDefaults(
  defineProps<{
    promptId?: string | number;
    /** Media settings pinned in the config file cannot be changed here. */
    lockedFromConfigPaths?: string[];
  }>(),
  { promptId: undefined, lockedFromConfigPaths: () => [] },
);
defineOptions({ name: "MediaConversionFormats" });

const { t } = useI18n();

const groups = [
  { key: "imagePreview", label: t("media.imagePreview") },
  { key: "videoPreview", label: t("media.videoPreview") },
] as const;
const { media, loading, saving, isLocked, fieldTooltip, save } = useMediaSettings(
  "convert",
  () => props.lockedFromConfigPaths,
);
</script>
