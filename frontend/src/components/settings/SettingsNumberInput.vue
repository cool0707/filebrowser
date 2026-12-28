<template>
  <div class="settings-number-input item">
    <div class="no-padding">
      <label :for="inputId">{{ label }}</label>
      <HelpTooltipIcon v-if="help" :text="help" />
    </div>
    <div class="no-padding">
      <input
        :id="inputId"
        v-model.number="value"
        :class="{ 'sizeInput input': !range }"
        :type="range ? 'range' : 'number'"
        :min="min"
        :max="max"
        :step="step"
        :disabled="disabled"
        :title="inputTitle"
        :placeholder="t('general.number')"
      />
      <output v-if="range" :for="inputId" class="range-value">{{ value }}</output>
    </div>
  </div>
</template>

<script setup vapor lang="ts">
import { useI18n } from "@/i18n/index.ts";
import HelpTooltipIcon from "@/components/HelpTooltipIcon.vue";

/** A row of the settings with a number: its label on the left, the field or slider on the right. */
const value = defineModel<number>();
withDefaults(
  defineProps<{
    inputId: string;
    label: string;
    /** Text of the help symbol after the label. */
    help?: string;
    /** A slider in place of the field. */
    range?: boolean;
    min?: number;
    max?: number;
    step?: number;
    disabled?: boolean;
    inputTitle?: string;
  }>(),
  { help: "", range: false, min: undefined, max: undefined, step: undefined, disabled: false, inputTitle: undefined },
);

const { t } = useI18n();
</script>

<style scoped>
.range-value {
  min-width: 2ch;
  margin-left: var(--space-4);
  text-align: center;
}
</style>
