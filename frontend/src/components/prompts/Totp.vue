<template>
  <div class="card-content">
    <div v-if="error !== ''" class="wrong-login card">{{ error }}</div>
    <p v-if="generate">{{ $t("otp.generate") }}</p>
    <div v-if="generate" class="box__element box__center">
      <p aria-label="otp-url">{{ url }}</p>
      <qrcode-vue class="qrcode" :value="url" :size="200" level="M"></qrcode-vue>
    </div>
    <p>{{ $t("otp.verifyInstructions") }}</p>
    <input :class="{'form-invalid': error !== '' && code !== ''}" v-focus class="input" type="text" v-model="code"
      @keydown.enter.prevent="verifyCode"
      :placeholder="$t('otp.codeInputPlaceholder')" />
  </div>

  <div class="card-actions">
    <button
      v-if="!succeeded && code !== ''"
      type="button"
      class="button button--flat button--blue"
      @click="verifyCode"
      :title="$t('general.verify')"
    >
      {{ $t("general.verify") }}
    </button>
    <button
      v-if="!succeeded && passkeyAvailable"
      type="button"
      class="button button--flat"
      @click="usePasskey"
      :title="$t('login.passkeyLogin')"
    >
      <i class="material-symbols-outlined">passkey</i> {{ $t("login.passkeyLogin") }}
    </button>
  </div>
</template>

<script>
import { mutations } from "@/store/index.ts";
import { notify } from "@/notify/index.ts";
import { authApi } from "@/api/index.js";
import { initAuth } from "@/utils/auth.js";
import { globalVars } from "@/utils/constants.ts";
import { postLoginRedirectForServer, sanitizePostLoginRedirect } from "@/utils/safeRedirect.js";
import QrcodeVue from "qrcode.vue";

export default {
  name: "totp",
  components: {
    QrcodeVue,
  },
  data() {
    return {
      error: "",
      code: "",
      url: "",
      succeeded: false,
      verifyInFlight: false,
    };
  },
  computed: {
    passkeyAvailable() {
      return globalVars.passkeyAvailable;
    },
  },
  props: {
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
  },
  async mounted() {
    if (this.generate) {
      if (String(this.password ?? "").trim() === "") {
        this.error = this.$t("otp.passwordRequiredForGeneration");
        return;
      }
      this.generateNewCode();
    }
  },
  watch: {
    code() {
      this.error = "";
    },
  },
  methods: {
    async generateNewCode() {
      if (String(this.password ?? "").trim() === "") {
        this.error = this.$t("otp.passwordRequiredForGeneration");
        return;
      }
      try {
        const resp = await authApi.generateOTP(this.username, this.password);
        this.url = resp.url;
      } catch (error) {
        this.error = this.$t("otp.generationFailed");
        return;
      }
    },
    async verifyCode(event) {
      event?.preventDefault?.();
      if (this.verifyInFlight || this.succeeded) {
        return;
      }
      if (!this.code) {
        this.error = this.$t("otp.invalidCodeType");
        notify.showError(this.$t("otp.invalidCodeType"));
        return;
      }
      if (String(this.password ?? "").trim() === "") {
        this.error = this.$t("otp.passwordRequiredForGeneration");
        notify.showError(this.$t("otp.passwordRequiredForGeneration"));
        return;
      }
      this.verifyInFlight = true;
      try {
        if (this.generate || this.redirect === "") {
          await authApi.verifyOTP(this.username, this.password, this.code);
        }
        if (this.redirect !== "") {
          await authApi.login(this.username, this.password, this.recaptcha, this.code);
          await initAuth();
          // The full page load drops the in-memory toast queue, so hand the toast to the next page
          notify.queueToastForNextPage("success", this.$t("otp.verificationSucceed"));
          window.location.replace(postLoginRedirectForServer(sanitizePostLoginRedirect(this.redirect), globalVars.baseURL));
        }
        void mutations.updateCurrentUser({ otpEnabled: true });
        this.succeeded = true;
        this.error = "";
        if (this.redirect === "") {
          notify.showSuccessToast(this.$t("otp.verificationSucceed"));
        }
        mutations.closeTopPrompt();
      } catch (error) {
        this.error = this.$t("otp.verificationFailed");
        console.error("error", error);
      } finally {
        this.verifyInFlight = false;
      }
    },
    async usePasskey() {
      if (String(this.password ?? "").trim() === "") {
        this.error = this.$t("otp.passwordRequiredForGeneration");
        return;
      }
      this.verifyInFlight = true;
      try {
        await authApi.beginPasskeyLogin(this.username, this.password);
        if (this.redirect !== "") {
          await initAuth();
          window.location.replace(postLoginRedirectForServer(sanitizePostLoginRedirect(this.redirect), globalVars.baseURL));
        }
        this.succeeded = true;
        this.error = "";
        mutations.closeTopPrompt();
      } catch (error) {
        this.error = error.message || this.$t("login.failedLogin");
        console.error("error", error);
      } finally {
        this.verifyInFlight = false;
      }
    },
  },
};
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
