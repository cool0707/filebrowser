<template>
  <div class="card-content">
    <StatusMessage v-if="restarting" loading :text="t('settings.configRestarting')" />
    <Errors v-else-if="error" :errorCode="error.status" />
    <StatusMessage v-else-if="!file" loading />
    <template v-else>
      <p class="small">{{ t("settings.configDescription", { file: file.path }) }}</p>
      <p v-if="!file.writable" class="config-notice">{{ t("settings.configReadOnly", { file: file.path }) }}</p>
      <div v-if="file.restartRequired" class="config-notice" role="status">
        {{ t("settings.configRestartPending") }}
      </div>
      <div class="config-tools">
        <input v-model="search" type="search" class="input" :placeholder="t('general.search', { suffix: '' })"
          :aria-label="t('general.search', { suffix: '' })" />
        <button type="button" class="button" :class="{ 'button--outline': !file.restartRequired }"
          :disabled="hasChanges || saving" @click="confirmRestart">
          {{ t("settings.configRestart") }}
        </button>
      </div>

      <section v-for="part in shownParts" :key="part.top.path">
        <h3 class="config-part">{{ configName(part.top) }}</h3>
        <SettingsItem v-for="group in part.groups" :key="group.path" :title="groupTitle(group)" collapsable
          :start-collapsed="!search">
          <p v-if="group.file" class="config-note">{{ t("settings.configFromFile", { file: group.file }) }}</p>
          <p v-if="isList(group) && configDescription(group)" class="config-note">{{ configDescription(group) }}</p>
          <p v-if="allNeedRestart(group)" class="config-note">{{ t("settings.configRestartNeeded") }}</p>
          <ConfigField v-for="{ path, field } in group.fields" :key="path" :field="field" :path="path"
            :disabled="!file.writable || !!group.file || saving" :show-restart="!allNeedRestart(group)" :hide-name="isList(group)"
            :model-value="getValue(edited, path)" @update:model-value="edited = withValue(edited, path, $event)" />
        </SettingsItem>
      </section>
      <EmptyState v-if="shownParts.length === 0" icon="search_off" :text="t('search.noResults')" />

      <div class="settings-items">
        <SettingsButton class="item" :name="t('settings.configViewerOpen')" @activate="openConfigViewerPrompt" />
      </div>

      <div v-if="hasChanges" class="config-actions">
        <p v-if="saveError" class="config-error" role="alert">{{ saveError }}</p>
        <button type="button" class="button button--outline" :disabled="saving" @click="show(file)">
          {{ t("general.cancel", { suffix: "" }) }}
        </button>
        <button type="button" class="button" :disabled="saving" @click="save">
          {{ t("general.save", { suffix: "" }) }}
        </button>
      </div>
    </template>
  </div>
</template>

<script setup vapor lang="ts">
import { computed, onMounted, ref, shallowRef } from "vue";
import { getConfigFile, patchConfigFile, restartServer } from "@/api/settings.js";
import EmptyState from "@/components/EmptyState.vue";
import ConfigField from "@/components/settings/ConfigField.vue";
import SettingsButton from "@/components/settings/SettingsButton.vue";
import SettingsItem from "@/components/settings/SettingsItem.vue";
import StatusMessage from "@/components/StatusMessage.vue";
import { useI18n } from "@/i18n/index.ts";
import { notify } from "@/notify/index.ts";
import { mutations } from "@/store/index.ts";
import {
  type ConfigFile,
  type ConfigGroup,
  type ConfigValues,
  configChanges,
  configDescription,
  configGroups,
  configHelp,
  configName,
  getValue,
  type PlacedField,
  useConfigTexts,
  waitForRestart,
  withValue,
} from "@/utils/serverConfig.ts";
import Errors from "@/views/Errors.vue";

const { t } = useI18n();
useConfigTexts();

const file = shallowRef<ConfigFile>();
const error = shallowRef<{ status?: number }>();
/** The values with the changes that are not saved yet */
const edited = shallowRef<ConfigValues>({});
const search = ref("");
const saving = ref(false);
/** Why the server refused the changes */
const saveError = ref("");
const restarting = ref(false);

const groups = computed(() => configGroups(file.value?.fields ?? []));
const changes = computed(() => configChanges(groups.value, file.value?.values ?? {}, edited.value));
const hasChanges = computed(() => Object.keys(changes.value).length > 0);

/** The groups with what matches the search, by the top level of the file */
const shownParts = computed(() => {
  const parts: { top: PlacedField; groups: ConfigGroup[] }[] = [];
  for (const group of groups.value) {
    const fields = matches(group) ? group.fields : group.fields.filter(matches);
    if (group.path === group.top) parts.push({ top: group, groups: [] });
    if (fields.length > 0) parts.at(-1)?.groups.push({ ...group, fields });
  }
  return parts.filter((part) => part.groups.length > 0);
});

function matches(placed: PlacedField): boolean {
  const wanted = search.value.trim().toLowerCase();
  if (`${configName(placed)}\n${configHelp(placed)}`.toLowerCase().includes(wanted)) return true;
  if (placed.field.kind !== "items" && placed.field.kind !== "map") return false;
  return (placed.field.fields ?? []).some((field) => matches({ path: `${placed.path}.${field.key}`, field }));
}

/** Its title is the name of the only field */
const isList = (group: ConfigGroup) => group.field.kind !== "section";

const groupTitle = (group: ConfigGroup) => (group.path === group.top ? t("settings.configGeneral") : configName(group));

const allNeedRestart = (group: ConfigGroup) => group.fields.every(({ field }) => !field.live);

function show(loaded: ConfigFile) {
  file.value = loaded;
  edited.value = loaded.values;
  saveError.value = "";
}

async function load() {
  try {
    show(await getConfigFile());
  } catch (e) {
    error.value = e as { status?: number };
  }
}

async function save() {
  saving.value = true;
  saveError.value = "";
  try {
    show(await patchConfigFile(changes.value));
    notify.showSuccessToast(t("settings.settingsUpdated"));
  } catch (e) {
    saveError.value = e instanceof Error ? e.message : String(e);
  } finally {
    saving.value = false;
  }
}

function confirmRestart() {
  mutations.showPrompt({
    name: "generic",
    props: {
      title: t("settings.configRestart"),
      body: t("settings.configRestartConfirm"),
      buttons: [
        { label: t("general.cancel", { suffix: "" }), action: () => mutations.closeTopPrompt() },
        {
          label: t("settings.configRestart"),
          action: () => {
            mutations.closeTopPrompt();
            void restart();
          },
        },
      ],
    },
  });
}

async function restart() {
  const instance = file.value?.instance ?? "";
  restarting.value = true;
  try {
    await restartServer();
    if (await waitForRestart(instance)) {
      window.location.reload();
      return;
    }
    notify.showError(t("settings.configRestartFailed"));
  } catch (e) {
    notify.showError(e instanceof Error ? e.message : String(e));
  }
  restarting.value = false;
}

function openConfigViewerPrompt() {
  mutations.showPrompt({
    name: "config-viewer",
    props: {
      title: t("settings.configViewer"),
    },
  });
}

onMounted(load);
</script>

<style scoped>
.config-notice {
  margin: var(--space-2) var(--space-4);
  padding: var(--space-3);
  border: var(--borderWidth) solid var(--warningText);
  border-radius: var(--borderRadius);
  color: var(--warningText);
  text-align: start;
}

.config-tools {
  display: flex;
  gap: var(--space-2);
  padding: var(--space-2) var(--space-4);
}

.config-tools .input {
  flex: 1;
  width: auto;
  margin: 0;
}

.config-part {
  margin: var(--space-4) 0 0;
  padding: 0 var(--space-4);
  color: var(--textSecondary);
  font-size: var(--text-sm);
  font-weight: var(--weight-bold);
  text-align: start;
}

.config-note {
  margin: 0;
  padding: var(--space-1) var(--space-2);
  color: var(--textSecondary);
  font-size: var(--text-xs);
  text-align: start;
}

.config-error {
  flex: 1;
  margin: 0;
  color: var(--dangerText);
  overflow-wrap: anywhere;
  text-align: start;
}

.config-actions {
  position: sticky;
  bottom: 0;
  z-index: 1;
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: var(--space-2);
  padding: var(--space-3) var(--space-4);
  background: var(--background);
}
</style>
