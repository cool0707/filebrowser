<template>
  <div class="card-content">
    <div v-if="error !== ''" class="wrong-login card">{{ error }}</div>
    <p>{{ t("login.requirePasswordChangeInstructions") }}</p>
    <label for="new-password">{{ t("general.password") }}</label>
    <input
      id="new-password"
      v-focus
      class="input"
      :class="{ 'form-invalid': showFieldInvalid }"
      type="password"
      autocomplete="new-password"
      v-model="newPassword"
      :placeholder="t('settings.enterPassword')"
    />
    <input
      class="input"
      :class="{ 'form-invalid': showFieldInvalid }"
      type="password"
      autocomplete="new-password"
      v-model="passwordConfirm"
      :placeholder="t('settings.enterPasswordAgain')"
      @keydown.enter.prevent="submit"
    />
    <PasswordRequirementsHint :password="newPassword" :confirm-password="passwordConfirm" />
    <template v-if="needsOtpInput">
      <label for="require-change-otp">{{ t("otp.codeInputPlaceholder") }}</label>
      <input
        id="require-change-otp"
        class="input"
        :class="{ 'form-invalid': showFieldInvalid }"
        type="text"
        autocomplete="one-time-code"
        v-model="otp"
        @keydown.enter.prevent="submit"
      />
    </template>
  </div>

  <DialogActions
    no-cancel
    :confirm-label="t('general.update')"
    :confirm-disabled="submitInFlight || !canSubmit"
    @confirm="submit"
  />
</template>

<script setup vapor>
import { computed, ref, watch } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { mutations } from "@/store/index.ts";
import { notify } from "@/notify/index.ts";
import { authApi } from "@/api/index.js";
import { initAuth } from "@/utils/auth.js";
import { postLoginRedirectForServer, sanitizePostLoginRedirect } from "@/utils/safeRedirect.js";
import { globalVars } from "@/utils/constants.ts";
import { evaluatePasswordPolicy } from "@/utils/passwordPolicy.js";
import PasswordRequirementsHint from "@/components/PasswordRequirementsHint.vue";
import DialogActions from "@/components/DialogActions.vue";

const props = defineProps({
  redirect: {
    type: String,
    default: "",
  },
  username: {
    type: String,
    default: "",
  },
  password: {
    type: String,
    default: "",
  },
  /** When true, show the TOTP field immediately (user already uses 2FA). */
  otpRequired: {
    type: Boolean,
    default: false,
  },
});

const { t } = useI18n();

const error = ref("");
const newPassword = ref("");
const passwordConfirm = ref("");
const otp = ref("");
const submitInFlight = ref(false);
const showOtpField = ref(false);

const needsOtpInput = computed(() => props.otpRequired || showOtpField.value);
const passwordPolicy = computed(() => evaluatePasswordPolicy(newPassword.value, passwordConfirm.value));

const showFieldInvalid = computed(() => {
  if (error.value !== "") {
    return true;
  }
  const p = passwordPolicy.value;
  return p.showMismatch || (p.showLengthHint && !p.minLengthMet);
});

const canSubmit = computed(() => {
  if (
    String(props.password ?? "").trim() === "" ||
    !passwordPolicy.value.valid ||
    newPassword.value === props.password
  ) {
    return false;
  }
  if (needsOtpInput.value && String(otp.value ?? "").trim() === "") {
    return false;
  }
  return true;
});

function otpRequiredForMessage(message) {
  const text = String(message ?? "");
  return text.includes("OTP code is required for user");
}

async function submit(event) {
  event?.preventDefault?.();
  if (submitInFlight.value || !canSubmit.value) {
    return;
  }
  if (!passwordPolicy.value.valid) {
    error.value = t("settings.passwordRequirementsMinLength", {
      min: passwordPolicy.value.minLength,
    });
    notify.showError(error.value);
    return;
  }
  if (newPassword.value === props.password) {
    error.value = t("login.requirePasswordChangeMustDiffer");
    notify.showError(error.value);
    return;
  }
  submitInFlight.value = true;
  try {
    await authApi.changeRequiredPassword(props.username, props.password, newPassword.value, otp.value);
    await initAuth();
    const path = props.redirect !== "" ? props.redirect : "/files/";
    notify.queueToastForNextPage("success", t("login.requirePasswordChangeSuccess"));
    window.location.replace(postLoginRedirectForServer(sanitizePostLoginRedirect(path), globalVars.baseURL));
    mutations.closeTopPrompt();
  } catch (err) {
    const message = err.message || t("login.failedLogin");
    if (otpRequiredForMessage(message)) {
      showOtpField.value = true;
    }
    error.value = message;
    notify.showError(error.value);
  } finally {
    submitInFlight.value = false;
  }
}

watch(newPassword, () => {
  error.value = "";
});

watch(passwordConfirm, () => {
  error.value = "";
});
</script>

<style scoped>
.wrong-login {
  background: var(--danger) !important;
  color: var(--onColor);
  padding: var(--space-2);
  text-align: center;
  margin-bottom: var(--space-2);
}

.input {
  margin-bottom: var(--space-2);
}
</style>
