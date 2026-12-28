<template>
  <div
    v-if="visible"
    class="profile-enforce-row toggle-row toggle-row--enforced border-radius"
    :class="{ disabled: disabled }"
  >
    <label class="enforced-label" :for="inputId">{{ enforcedLabelText }}</label>
    <label class="switch">
      <input
        :id="inputId"
        type="checkbox"
        :checked="enforced"
        :disabled="disabled"
        :aria-label="enforcedLabelText"
        @change="onChange"
      />
      <span class="slider"></span>
      <span class="hidden">{{ enforcedLabelText }}</span>
    </label>
  </div>
</template>

<script>
let idCounter = 0;
</script>

<script setup vapor>
import { computed, ref } from "vue";
import { useI18n } from "@/i18n/index.ts";

const props = defineProps({
  enforced: {
    type: Boolean,
    default: false,
  },
  disabled: {
    type: Boolean,
    default: false,
  },
  visible: {
    type: Boolean,
    default: true,
  },
  targetLabel: {
    type: String,
    default: "",
  },
});

const emit = defineEmits({
  "update:enforced": (enforced) => typeof enforced === "boolean",
});

const { t } = useI18n();

idCounter += 1;
const inputId = ref(`profile-enforce-${idCounter}`);

const enforcedLabelText = computed(() => {
  if (props.targetLabel) {
    return `${t("general.enforce")}: ${props.targetLabel}`;
  }
  return t("general.enforce");
});

function onChange(event) {
  emit("update:enforced", event.target.checked);
}
</script>

<style scoped>
.profile-enforce-row {
  margin-top: 0;
}

.profile-enforce-row.disabled {
  opacity: 0.5;
}

.enforced-label {
  flex: 1;
  min-width: 0;
  padding-right: var(--space-3);
  cursor: pointer;
  user-select: none;
  font-size: var(--text-base);
}
</style>
