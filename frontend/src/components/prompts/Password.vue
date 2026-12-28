<template>
  <div class="card-content">
    <div v-if="showWrongCredentials" class="form-invalid">
      {{ t("login.wrongCredentials") }}
    </div>
    <div v-if="infoText" class="password-info">
      <p>{{ infoText }}</p>
    </div>
    <div class="form-flex-group">
      <input
        class="input share-password"
        v-focus
        type="password"
        :placeholder="t('general.password')"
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

<script setup vapor>
import { computed, ref } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { mutations } from "@/store/index.ts";
import DialogActions from "@/components/DialogActions.vue";

const props = defineProps({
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
});

const { t } = useI18n();

const password = ref(props.initialPassword);

const submitButtonTitle = computed(() => props.submitLabel || t("general.login"));
const canSubmit = computed(() => String(password.value ?? "").trim().length > 0);

function submit() {
  if (!canSubmit.value) {
    return;
  }
  mutations.closeTopPrompt(undefined, { skipCancel: true });
  props.submitCallback(password.value);
}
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
