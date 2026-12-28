<template>
  <ul v-if="visible" class="password-requirements" aria-live="polite">
    <li :class="{ met: state.passwordsMatch, unmet: state.showMismatch }">
      <i class="material-symbols-outlined" aria-hidden="true">{{ matchIcon }}</i>
      {{ $t("settings.passwordRequirementsMatch") }}
    </li>
    <li :class="{ met: state.minLengthMet, unmet: state.showLengthHint && !state.minLengthMet }">
      <i class="material-symbols-outlined" aria-hidden="true">{{ minLengthIcon }}</i>
      {{ $t("settings.passwordRequirementsMinLength", { min: state.minLength }) }}
    </li>
  </ul>
</template>

<script>
import { evaluatePasswordPolicy } from "@/utils/passwordPolicy.js";

const requirementMetIcon = "check_circle";
const requirementUnmetIcon = "cancel";

export default {
  name: "PasswordRequirementsHint",
  props: {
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
  },
  computed: {
    state() {
      return evaluatePasswordPolicy(this.password, this.confirmPassword);
    },
    visible() {
      if (this.showWhenEmpty) {
        return true;
      }
      return (
        String(this.password ?? "").length > 0 || String(this.confirmPassword ?? "").length > 0
      );
    },
    matchIcon() {
      return this.state.passwordsMatch ? requirementMetIcon : requirementUnmetIcon;
    },
    minLengthIcon() {
      return this.state.minLengthMet ? requirementMetIcon : requirementUnmetIcon;
    },
  },
};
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
