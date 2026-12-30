<template>
  <ToggleSwitch v-if="file" :name="t('settings.guestMode')" :description="description"
    :disabled="saving || !!lockedReason" :model-value="enabled" @update:model-value="change" />
</template>

<script setup vapor lang="ts">
import { computed, onMounted, ref, shallowRef } from "vue";
import { getConfigFile, patchConfigFile } from "@/api/settings.js";
import ToggleSwitch from "@/components/settings/ToggleSwitch.vue";
import { useI18n } from "@/i18n/index.ts";
import { notify } from "@/notify/index.ts";
import { type ConfigFile, getValue, isEnvReference } from "@/utils/serverConfig.ts";

const emit = defineEmits<{ changed: [] }>();

const { t } = useI18n();

const file = shallowRef<ConfigFile>();
const saving = ref(false);
/** Shown while the server saves it */
const wanted = ref(false);

const saved = computed(() => getValue(file.value?.values ?? {}, "auth.methods.guest.enabled"));
const enabled = computed(() => (saving.value ? wanted.value : saved.value === true));

const lockedReason = computed(() => {
  if (!file.value) return "";
  const otherFile = file.value.fields.find((field) => field.key === "auth")?.file;
  if (otherFile) return t("settings.configFromFile", { file: otherFile });
  if (isEnvReference(saved.value)) return t("settings.configFromEnv", { name: saved.value });
  if (!file.value.writable) return t("settings.configReadOnly", { file: file.value.path });
  return "";
});

const description = computed(() => [t("settings.guestModeDescription"), lockedReason.value].filter(Boolean).join("\n"));

async function change(value: boolean) {
  wanted.value = value;
  saving.value = true;
  try {
    file.value = await patchConfigFile({ auth: { methods: { guest: { enabled: value } } } });
    notify.showSuccessToast(t("settings.settingsUpdated"));
    emit("changed");
  } catch (e) {
    notify.showError(e instanceof Error ? e.message : String(e));
  } finally {
    saving.value = false;
  }
}

onMounted(async () => {
  try {
    file.value = await getConfigFile();
  } catch (e) {
    notify.showError(e instanceof Error ? e.message : String(e));
  }
});
</script>
