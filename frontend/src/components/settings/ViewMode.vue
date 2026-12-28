<template>
  <div class="form-flex-group">
    <ExpandDropdown
      :model-value="viewMode"
      :options="viewModeOptions"
      :disabled="disabled"
      :aria-label="t('buttons.normalView')"
      @update:model-value="emit('update:viewMode', $event)"
    />
  </div>
</template>

<script setup vapor>
import { computed, ref } from "vue";
import { useI18n } from "@/i18n/index.ts";
import ExpandDropdown from "@/components/settings/ExpandDropdown.vue";

defineProps({
  viewMode: {
    type: String,
    default: "normal",
  },
  disabled: {
    type: Boolean,
    default: false,
  },
});

const emit = defineEmits({
  "update:viewMode": (viewMode) => typeof viewMode === "string",
});

const { t } = useI18n();

const viewModes = ref(["list", "compact", "normal", "gallery"]);

const viewModeOptions = computed(() => viewModes.value.map((mode) => ({
  value: mode,
  label: mode,
})));
</script>
