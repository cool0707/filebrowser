<template>
  <ul v-if="visible" class="password-requirements" aria-live="polite">
    <li :class="{ met: state.passwordsMatch, unmet: state.showMismatch }">
      <i class="material-symbols-outlined" aria-hidden="true">{{ matchIcon }}</i>
      {{ t("settings.passwordRequirementsMatch") }}
    </li>
    <li :class="{ met: state.minLengthMet, unmet: state.showLengthHint && !state.minLengthMet }">
      <i class="material-symbols-outlined" aria-hidden="true">{{ minLengthIcon }}</i>
      {{ t("settings.passwordRequirementsMinLength", { min: state.minLength }) }}
    </li>
  </ul>
</template>

<script setup vapor>
import { computed } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { evaluatePasswordPolicy } from "@/utils/passwordPolicy.js";

const props = defineProps({
  password: {
    type: String,
    default: "",
  },
  confirmPassword: {
    type: String,
    default: "",
  },
  /** When false, hide until the user types in either field. */
  showWhenEmpty: {
    type: Boolean,
    default: false,
  },
});

const requirementMetIcon = "check_circle";

const requirementUnmetIcon = "cancel";

const { t } = useI18n();

const state = computed(() => evaluatePasswordPolicy(props.password, props.confirmPassword));

const visible = computed(() => {
  if (props.showWhenEmpty) {
    return true;
  }
  return (
    String(props.password ?? "").length > 0 || String(props.confirmPassword ?? "").length > 0
  );
});

const matchIcon = computed(() => state.value.passwordsMatch ? requirementMetIcon : requirementUnmetIcon);
const minLengthIcon = computed(() => state.value.minLengthMet ? requirementMetIcon : requirementUnmetIcon);
</script>

<style scoped>
.password-requirements {
  list-style: none;
  padding: 0;
  margin: var(--space-1) 0 var(--space-3);
  font-size: var(--text-sm);
}

.password-requirements li {
  display: flex;
  align-items: center;
  gap: var(--space-1);
  color: var(--textSecondary);
}

.password-requirements li.met {
  color: var(--successText);
}

.password-requirements li.unmet {
  color: var(--dangerText);
}

.password-requirements i {
  font-size: var(--symbol-sm);
}
</style>
