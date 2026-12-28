<template>
  <div class="card-content">
    <div v-if="error !== ''" class="wrong-login card">{{ error }}</div>
    <p v-if="generate">{{ t("otp.generate") }}</p>
    <div v-if="generate" class="box__element box__center">
      <p aria-label="otp-url">{{ url }}</p>
      <QrcodeVue class="qrcode" :value="url" :size="200" level="M"></QrcodeVue>
    </div>
    <p>{{ t("otp.verifyInstructions") }}</p>
    <input :class="{'form-invalid': error !== '' && code !== ''}" v-focus class="input" type="text" v-model="code"
      @keydown.enter.prevent="verifyCode"
      :placeholder="t('otp.codeInputPlaceholder')" />
  </div>

  <div class="card-actions">
    <button
      v-if="!succeeded && code !== ''"
      type="button"
      class="button button--flat button--blue"
      @click="verifyCode"
      :title="t('general.verify')"
    >
      {{ t("general.verify") }}
    </button>
    <button
      v-if="!succeeded && passkeyAvailable"
      type="button"
      class="button button--flat"
      @click="usePasskey"
      :title="t('login.passkeyLogin')"
    >
      <i class="material-symbols-outlined">passkey</i> {{ t("login.passkeyLogin") }}
    </button>
  </div>
</template>

<script setup vapor>
import { computed, onMounted, ref, watch } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { mutations } from "@/store/index.ts";
import { notify } from "@/notify/index.ts";
import { authApi } from "@/api/index.js";
import { initAuth } from "@/utils/auth.js";
import { globalVars } from "@/utils/constants.ts";
import { postLoginRedirectForServer, sanitizePostLoginRedirect } from "@/utils/safeRedirect.js";
import QrcodeVue from "qrcode.vue";

const props = defineProps({
  promptId: {
    type: [String, Number],
    default: null,
  },
  redirect: {
    type: String,
    default: "",
  },
  recaptcha: {
    type: String,
    default: "",
  },
  generate: {
    type: Boolean,
    default: false,
  },
  username: {
    type: String,
    default: "",
  },
  password: {
    type: String,
    default: "",
  },
});

const { t } = useI18n();

const error = ref("");
const code = ref("");
const url = ref("");
const succeeded = ref(false);
const verifyInFlight = ref(false);

const passkeyAvailable = computed(() => globalVars.passkeyAvailable);

async function generateNewCode() {
  if (String(props.password ?? "").trim() === "") {
    error.value = t("otp.passwordRequiredForGeneration");
    return;
  }
  try {
    const resp = await authApi.generateOTP(props.username, props.password);
    url.value = resp.url;
  } catch {
    error.value = t("otp.generationFailed");
    return;
  }
}

async function verifyCode(event) {
  event?.preventDefault?.();
  if (verifyInFlight.value || succeeded.value) {
    return;
  }
  if (!code.value) {
    error.value = t("otp.invalidCodeType");
    notify.showError(t("otp.invalidCodeType"));
    return;
  }
  if (String(props.password ?? "").trim() === "") {
    error.value = t("otp.passwordRequiredForGeneration");
    notify.showError(t("otp.passwordRequiredForGeneration"));
    return;
  }
  verifyInFlight.value = true;
  try {
    if (props.generate || props.redirect === "") {
      await authApi.verifyOTP(props.username, props.password, code.value);
    }
    if (props.redirect !== "") {
      await authApi.login(props.username, props.password, props.recaptcha, code.value);
      await initAuth();
      // The full page load drops the in-memory toast queue, so hand the toast to the next page
      notify.queueToastForNextPage("success", t("otp.verificationSucceed"));
      window.location.replace(postLoginRedirectForServer(sanitizePostLoginRedirect(props.redirect), globalVars.baseURL));
    }
    void mutations.updateCurrentUser({ otpEnabled: true });
    succeeded.value = true;
    error.value = "";
    if (props.redirect === "") {
      notify.showSuccessToast(t("otp.verificationSucceed"));
    }
    mutations.closeTopPrompt();
  } catch (localError) {
    error.value = t("otp.verificationFailed");
    console.error("error", localError);
  } finally {
    verifyInFlight.value = false;
  }
}

async function usePasskey() {
  if (String(props.password ?? "").trim() === "") {
    error.value = t("otp.passwordRequiredForGeneration");
    return;
  }
  verifyInFlight.value = true;
  try {
    await authApi.beginPasskeyLogin(props.username, props.password);
    if (props.redirect !== "") {
      await initAuth();
      window.location.replace(postLoginRedirectForServer(sanitizePostLoginRedirect(props.redirect), globalVars.baseURL));
    }
    succeeded.value = true;
    error.value = "";
    mutations.closeTopPrompt();
  } catch (localError) {
    error.value = localError.message || t("login.failedLogin");
    console.error("error", localError);
  } finally {
    verifyInFlight.value = false;
  }
}

watch(code, () => {
  error.value = "";
});

onMounted(async () => {
  if (props.generate) {
    if (String(props.password ?? "").trim() === "") {
      error.value = t("otp.passwordRequiredForGeneration");
      return;
    }
    generateNewCode();
  }
});
</script>

<style scoped>
.box {
  background: var(--surfacePrimary);
  border-radius: var(--radius-md);
  margin: var(--space-1);
  overflow: hidden;
  border: var(--borderWidth) solid var(--divider);
}

.box__center {
  text-align: center;
}

.box__element {
  padding: var(--space-4);
  border-top: 1px solid var(--divider);
  word-break: break-all;
}

.box__element .button {
  display: inline-block;
}

.box__element .button i {
  display: block;
  margin-bottom: var(--space-1);
}
</style>
