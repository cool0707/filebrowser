<template>
  <div class="card-content view-defaults settings-items">
    <div class="setting-row item">
      <div class="label">
        <span id="default-view-mode-label">{{ t('profileSettings.defaultViewMode') }}</span>
        <HelpTooltipIcon :text="t('profileSettings.defaultViewModeDescription')" />
      </div>
      <ExpandDropdown
        v-model="localViewMode"
        :options="viewModeOptions"
        :aria-label="t('profileSettings.defaultViewMode')"
        :disabled="viewModeDisabled"
      />
    </div>
    <div class="setting-row slider-row item">
      <div class="label">
        <label for="default-gallery-size">{{ t('profileSettings.defaultGallerySize') }}</label>
        <HelpTooltipIcon :text="t('profileSettings.defaultGallerySizeDescription')" />
      </div>
      <div class="setting-row">
        <input
          id="default-gallery-size"
          type="range"
          min="1"
          max="9"
          v-model.number="localGallerySize"
          :disabled="gallerySizeDisabled"
        />
        <span class="range-value">{{ localGallerySize }}</span>
      </div>
    </div>
  </div>
  <DialogActions @confirm="save" />
</template>

<script setup vapor>
import { computed, ref } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { getters, mutations } from "@/store/index.ts";
import ExpandDropdown from "@/components/settings/ExpandDropdown.vue";
import HelpTooltipIcon from "@/components/HelpTooltipIcon.vue";
import DialogActions from "@/components/DialogActions.vue";

const props = defineProps({
  promptId: {
    type: [String, Number],
    default: null,
  },
  viewMode: {
    type: String,
    default: "normal",
  },
  gallerySize: {
    type: Number,
    default: 3,
  },
  viewModeDisabled: {
    type: Boolean,
    default: false,
  },
  gallerySizeDisabled: {
    type: Boolean,
    default: false,
  },
});

const { t } = useI18n();

const localViewMode = ref(props.viewMode);
const localGallerySize = ref(props.gallerySize);

const viewModeOptions = computed(() => [
  { value: "list", label: t("buttons.listView") },
  { value: "normal", label: t("buttons.normalView") },
  { value: "icons", label: t("buttons.galleryView") },
]);

function save() {
  const confirm = getters.currentPrompt()?.confirm;
  const parsedSize = Number(localGallerySize.value);
  const size = Number.isFinite(parsedSize)
    ? Math.min(9, Math.max(1, parsedSize))
    : 3;
  if (typeof confirm === "function") {
    confirm({ viewMode: localViewMode.value, gallerySize: size });
  }
  mutations.closeTopPrompt();
}
</script>

<style scoped>
.view-defaults {
  display: flex;
  flex-direction: column;
  min-width: 0;
  padding: 0 var(--space-3);
}

.setting-row .expand-dropdown {
  max-width: 13em;
}

.label {
  display: flex;
  align-items: center;
  gap: var(--space-1);
}

.slider-row.item {
  padding-top: var(--space-3);
  padding-bottom: var(--space-3);
}
</style>
