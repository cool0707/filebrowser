<template>
  <div class="card-content">{{ body }}</div>
  <div class="card-actions">
    <button
      type="button"
      v-for="(button, index) in displayButtons"
      :key="index"
      :class="getButtonClass(button, index)"
      @click="handleButtonClick(button)"
      :aria-label="button.label"
      :title="button.label"
    >
      {{ button.label }}
    </button>
  </div>
</template>

<script setup vapor lang="ts">
import { computed } from "vue";
// use this component for any prompt to display text message and custom buttons
// body is rendered as plain text, anything with markup should get its own component.

export interface PromptButton {
  label: string;
  action?: () => void;
  className?: string;
}

const props = withDefaults(
  defineProps<{
    promptId?: string | number | null;
    title: string;
    body: string;
    buttons?: PromptButton[];
  }>(),
  {
    promptId: null,
    buttons: () => [],
  },
);

const displayButtons = computed(() => props.buttons);

function handleButtonClick(button: PromptButton) {
  if (typeof button.action === "function") {
    try {
      button.action();
    } catch (error) {
      console.error("Error executing button action:", error);
    }
  }
}

/** The last button is the main action. */
function getButtonClass(button: PromptButton, index: number) {
  return ["button", button.className, { "button--outline": index < props.buttons.length - 1 }];
}
</script>
