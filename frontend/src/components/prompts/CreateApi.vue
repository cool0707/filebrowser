<template>
  <div class="card-content">
    <!-- Loading spinner overlay -->
    <OperationProgress v-show="creating" />
    <div v-show="!creating">
      <!-- API Key Name Input -->
      <p>{{ t('general.name') }}</p>
    <input v-focus class="input" type="text" v-model.trim="apiName"
      :placeholder="t('api.keyNamePlaceholder')" />

    <!-- Duration Input -->
    <p>{{ t('api.tokenDuration') }}</p>
    <div class="form-flex-group">
      <input
        class="input form-grow flat-right"
        v-model.number="duration"
        type="number"
        min="1"
        :placeholder="t('api.durationNumberPlaceholder')"
      />
      <ExpandDropdown
        v-model="unit"
        class="flat-left form-compact form-dropdown"
        :options="unitOptions"
        :aria-label="t('api.tokenDuration')"
      />
    </div>

    <!-- Customize Token Option -->
    <div class="settings-items">
      <ToggleSwitch
        v-model="customizeToken"
        :name="t('api.customizeToken')"
        class="item"
        :description="t('api.customizeTokenInfo')"
      />
    </div>

    <!-- Permissions Input (only shown when customizing) -->
    <div v-if="customizeToken">
      <p>{{ t('api.permissionNote') }}</p>
      <div class="settings-items">
        <ToggleSwitch v-for="permission in Object.keys(localPerms)" :key="permission" class="item"
          v-model="localPerms[permission]" :name="permission" :disabled="!userPermissions[permission]" />
      </div>
    </div>
    </div>
  </div>

  <DialogActions no-cancel :confirm-label="t('general.create')" @confirm="createAPIKey" />
</template>

<script setup vapor>
import { computed, ref, watch } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { mutations } from "@/store/index.ts";
import { notify } from "@/notify/index.ts";
import { authApi } from "@/api/index.js";
import ToggleSwitch from "@/components/settings/ToggleSwitch.vue";
import ExpandDropdown from "@/components/settings/ExpandDropdown.vue";
import { eventBus } from "@/store/eventBus.ts";
import DialogActions from "@/components/DialogActions.vue";
import OperationProgress from "@/components/OperationProgress.vue";

const props = defineProps({
  promptId: {
    type: [String, Number],
    default: null,
  },
  permissions: {
    type: Object,
    required: true,
  },
  userPermissions: {
    type: Object,
    required: true,
  },
});

const { t } = useI18n();

const apiName = ref("");
const duration = ref(1);
const unit = ref("days");
const customizeToken = ref(false); // false = minimal token (default), true = customizable/full token
const localPerms = ref({});
const creating = ref(false);

const unitOptions = computed(() => [
  { value: "days", label: t("time.days") },
  { value: "months", label: t("time.months") },
]);

const durationInDays = computed(() => {
  // Calculate duration based on unit
  return unit.value === "days" ? duration.value : duration.value * 30; // assuming 30 days per month
});

async function createAPIKey() {
  creating.value = true;
  try {
    const params = {
      name: apiName.value,
      days: durationInDays.value,
    };

    if (customizeToken.value) {
      params.minimal = false;
      const permissionsString = Object.entries(localPerms.value)
        .filter(([, value]) => value)
        .map(([key]) => key)
        .join(",");
      if (permissionsString) {
        params.permissions = permissionsString;
      }
    } else {
      params.permissions = "minimal";
    }

    await authApi.createApiKey(params);
    // Emit event to refresh API keys list
    eventBus.emit('apiKeysChanged');
    notify.showSuccessToast(t("api.createKeySuccess"));
    mutations.closeTopPrompt();
  } catch (_e) {
    notify.showError(t("api.createKeyFailed"));
  } finally {
    creating.value = false;
  }
}

// Watch prop and update localPerms when changes
watch(() => props.permissions, (newVal) => {
  localPerms.value = { ...newVal };
}, { immediate: true });
</script>
<style scoped>
.description {
  font-size: var(--text-sm);
  color: var(--textSecondary);
  margin-top: var(--space-2);
}
</style>