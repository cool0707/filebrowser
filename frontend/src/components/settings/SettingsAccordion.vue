<template>
  <div class="settings-accordion">
    <slot />
  </div>
</template>

<script setup vapor>
import { provide } from "vue";
import { SETTINGS_ACCORDION_KEY } from "./settingsAccordion.js";

const props = defineProps({
  modelValue: {
    type: String,
    default: null,
  },
});

const emit = defineEmits({
  "update:modelValue": (name) => name === null || typeof name === "string",
});

provide(SETTINGS_ACCORDION_KEY, {
  expanded: () => props.modelValue,
  toggle: (name) => {
    const next = props.modelValue === name ? null : name;
    emit("update:modelValue", next);
  },
});
</script>
