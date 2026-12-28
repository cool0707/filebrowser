<template>
  <div class="card-content">
    <div v-if="showWrongCredentials" class="form-invalid">
      {{ $t("login.wrongCredentials") }}
    </div>
    <div v-if="infoText" class="password-info">
      <p>{{ infoText }}</p>
    </div>
    <div class="form-flex-group">
      <input
        class="input share-password"
        v-focus
        type="password"
        :placeholder="$t('general.password')"
        v-model="password"
        @keyup.enter="canSubmit && submit()"
      />
    </div>
  </div>

  <DialogActions
    no-cancel
    :confirm-label="submitButtonTitle"
    :confirm-disabled="!canSubmit"
    @confirm="submit"
  />
</template>

<script>
import { mutations } from "@/store/index.ts";
import DialogActions from "@/components/DialogActions.vue";

export default {
  name: "password",
  components: { DialogActions },
  props: {
    promptId: {
      type: [String, Number],
      default: null,
    },
    submitCallback: {
      type: Function,
      required: true,
    },
    showWrongCredentials: {
      type: Boolean,
      default: false,
    },
    initialPassword: {
      type: String,
      default: "",
    },
    infoText: {
      type: String,
      default: "",
    },
    submitLabel: {
      type: String,
      default: "",
    },
  },
  computed: {
    submitButtonTitle() {
      return this.submitLabel || this.$t("general.login");
    },
    canSubmit() {
      return String(this.password ?? "").trim().length > 0;
    },
  },
  data() {
    return {
      password: this.initialPassword,
    };
  },
  methods: {
    submit() {
      if (!this.canSubmit) {
        return;
      }
      mutations.closeTopPrompt(undefined, { skipCancel: true });
      this.submitCallback(this.password);
    },
  },
};
</script>

<style scoped>
.password-info {
  margin-bottom: var(--space-4);
}

.password-info p {
  margin: 0;
  color: var(--textPrimary);
}

.share-password {
  width: 100%;
}
</style>
