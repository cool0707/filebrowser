<template>
  <div
    class="settings-button item"
    :class="[
      valueRow ? 'settings-button--value-row' : 'toggle-container',
      { disabled },
    ]"
  >
    <div class="toggle-name-container">
      <span class="toggle-name">{{ name }}</span>
      <HelpTooltipIcon v-if="description" :text="description" />
    </div>
    <button
      type="button"
      class="button button--settings-control"
      :disabled="disabled"
      :aria-label="ariaLabel || name"
      @click="$emit('activate')"
    >
      <i class="material-symbols-outlined">open_in_new</i>
    </button>
  </div>
</template>

<script>
import HelpTooltipIcon from "@/components/HelpTooltipIcon.vue";

export default {
  name: "SettingsButton",
  components: { HelpTooltipIcon },
  props: {
    name: {
      type: String,
      required: true,
    },
    description: {
      type: String,
      default: "",
    },
    ariaLabel: {
      type: String,
      default: "",
    },
    disabled: {
      type: Boolean,
      default: false,
    },
    /** Render as a single row inside ProfileEnforceableField (no nested toggle-container). */
    valueRow: {
      type: Boolean,
      default: false,
    },
  },
  emits: {
    activate: () => true,
  },
};
</script>

<style scoped>
.settings-button.toggle-container,
.settings-button--value-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: var(--text-base);
  width: 100%;
}

.settings-button--value-row {
  min-height: unset;
}

.settings-button.disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.settings-button.disabled .toggle-name {
  color: var(--textSecondary);
}
</style>
