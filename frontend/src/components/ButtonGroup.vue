<template>
  <div @click="preventDefaults" class="button-group">
    <button v-if="isDisabled && buttons.length === 0" type="button" disabled>
      {{ disableMessage }}
    </button>
    <template v-else>
      <button
        v-for="(btn, index) in buttons"
        type="button"
        :key="index"
        class="clickable"
        :class="{ active: !actionMode && activeButton === index }"
        :disabled="isDisabled"
        @click="setActiveButton(index, btn.value)"
      >
        {{ btn.label }}
      </button>
    </template>
  </div>
</template>

<script setup vapor>
import { ref, watch } from "vue";

const props = defineProps({
  disableMessage: {
    type: String,
    default: "No options for folders",
  },
  buttons: {
    type: Array,
    default: () => [],
  },
  isDisabled: {
    type: Boolean,
    default: false,
  },
  initialActive: {
    type: String,
    default: "",
  },
  /** When true, clicks always emit button-clicked (no toggle/active selection). */
  actionMode: {
    type: Boolean,
    default: false,
  },
});

const emit = defineEmits({
  "button-clicked": (_value) => true,
  "remove-button-clicked": (_value) => true,
  disableAll: () => true,
  enableAll: () => true,
});

const activeButton = ref(null); // Initially no button is active

function preventDefaults(e) {
  e.preventDefault();
  e.stopPropagation();
}

function setActiveButton(index, value) {
  if (props.isDisabled) {
    return;
  }
  if (props.actionMode) {
    emit("button-clicked", value);
    return;
  }
  if (value === "type:folder" && activeButton.value !== index) {
    emit("disableAll");
  }
  if (value === "type:folder" && activeButton.value === index) {
    emit("enableAll");
  }
  if (value === "type:file" && activeButton.value !== index) {
    emit("enableAll");
  }
  // If the clicked button is already active, de-select it
  if (activeButton.value === index) {
    activeButton.value = null;
    emit("remove-button-clicked", value);
  } else {
    // Emit remove-button-clicked for all other indexes
    for (const [idx, button] of props.buttons.entries()) {
      if (idx !== index) {
        emit("remove-button-clicked", button.value);
      }
    }
    activeButton.value = index;
    emit("button-clicked", value);
  }
}

watch(() => props.initialActive, (newVal) => {
  if (props.actionMode) {
    activeButton.value = null;
    return;
  }
  // Find the button whose value matches initialActive
  const initialIndex = props.buttons.findIndex((btn) => btn.value === newVal);
  activeButton.value = initialIndex !== -1 ? initialIndex : null; // Set to matching button index or null
}, { immediate: true });
</script>

<style scoped>
.button-group {
  box-sizing: border-box;
  margin: var(--space-4);
  display: flex;
  flex-wrap: wrap;
  width: 100%;
  max-width: 100%;
  border: var(--borderWidth) solid var(--inputBorder);
  overflow: hidden;
  background-color: var(--background);
  border-radius: var(--radius-control);
}

button {
  cursor: pointer;
  flex: 1 1 auto;
  min-width: 0;
  height: var(--control-height);
  padding: 0 var(--space-4);
  border: none;
  background: var(--background);
  color: var(--textPrimary);
  transition: background-color 0.3s;
  border-right: var(--borderWidth) solid var(--inputBorder);
  font-size: var(--text-sm);
}

button:disabled {
  cursor: not-allowed !important;
  color: var(--textSecondary);
  opacity: 0.75;
}

.button-group > button:last-child {
  border-right: none;
}

button.active {
  background-color: var(--primaryColor) !important;
  color: var(--onPrimary);
}
</style>
