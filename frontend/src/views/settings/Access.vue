<template>
  <FloatingActionButton
    icon="add"
    variant="primary"
    position="bottom-right"
    :edge-offset="{ bottom: '1rem', right: '1rem' }"
    :auto-hide="false"
    :label="t('general.new')"
    @press="addAccess"
  />
  <Errors v-if="error" :errorCode="error.status" />
  <div v-if="sourceOptions.length > 1" class="card-title">
    <div class="form-flex-group">
      <ExpandDropdown
        input-id="source-select"
        v-model="selectedSource"
        :options="sourceOptions"
        :aria-label="t('general.source')"
        @update:model-value="fetchRules"
      />
    </div>
  </div>
  <div class="card-content full has-fab-bottom-right">
    <div class="settings-items">
      <ActivityViewerButton class="item" :href="activityViewerHref" />
    </div>
    <SettingsItem
      :title="`${t('general.permissions')} (${t('settings.defaults')})`"
      :collapsable="true"
      :start-collapsed="true"
    >
      <p class="small">{{ t('settings.sourceAccessDefaultsHelp') }}</p>
      <SourceFilePermissions
        v-if="!defaultsLoading"
        enforceable
        :permissions="sourceAccessDefaults"
        :enforced-permissions="sourceAccessEnforced"
        :config-locked-paths="lockedFromConfigPaths"
        @changed="({ key, value }) => onSourceAccessDefaultsChange(key, value)"
        @enforced-change="({ field, value }) => onSourceAccessEnforcedChange(field, value)"
      />
      <div v-else class="loading-hint">{{ t('general.loading') }}</div>
    </SettingsItem>
    <SettingsTable
      :columns="accessTableColumns"
      :items="accessTableRows"
      item-key="path"
      default-sort-key="path"
      :aria-label="t('general.access')"
      :loading="loading"
    >
      <template #cell-denyTotal="{ value }">{{ value || "-" }}</template>
      <template #cell-allowTotal="{ value }">{{ value || "-" }}</template>
      <template #cell-warning="{ row }">
        <i
          v-if="!row.rule.pathExists"
          class="material-symbols warning-icon"
          :title="t('messages.pathNotFound')"
        >warning</i>
      </template>
      <template #cell-edit="{ row }">
        <button
          type="button"
          class="action"
          @click="editAccess(row.path)"
          :aria-label="t('general.edit')"
          :title="t('general.edit')"
        >
          <i class="material-symbols">edit</i>
        </button>
      </template>
    </SettingsTable>
  </div>
</template>

<script setup vapor>
import { computed, nextTick, onBeforeUnmount, onMounted, ref } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { accessApi } from "@/api/index.js";
import { getSourceSettings, patchSourceSettings } from "@/api/settings.js";
import { state, mutations } from "@/store/index.ts";
import Errors from "@/views/Errors.vue";
import SettingsTable from "@/components/settings/Table.vue";
import SettingsItem from "@/components/settings/SettingsItem.vue";
import SourceFilePermissions from "@/components/settings/SourceFilePermissions.vue";
import ExpandDropdown from "@/components/settings/ExpandDropdown.vue";
import ActivityViewerButton from "@/components/settings/ActivityViewerButton.vue";
import FloatingActionButton from "@/components/settings/FloatingActionButton.vue";
import { notify } from "@/notify/index.ts";
import { activityViewerPresets } from "@/utils/activityViewerLink.js";
import { eventBus } from "@/store/eventBus.ts";

const { t } = useI18n();

const rules = ref({});
const accessPath = ref("");
const error = ref(null);
const selectedSource = ref("");
/** True until first `fetchRules` completes so the table does not flash the empty state. */
const loading = ref(true);
const defaultsLoading = ref(true);
const savingDefaults = ref(false);
const hydratingDefaults = ref(false);
const sourceAccessDefaults = ref({
  view: true,
  download: true,
  modify: false,
  create: false,
  delete: false,
});
const sourceAccessEnforced = ref({
  view: false,
  download: false,
  modify: false,
  create: false,
  delete: false,
});
const lockedFromConfigPaths = ref([]);

const availableSources = computed(() => Object.keys(state.sources.info));

const sourceOptions = computed(() => availableSources.value.map((source) => ({
  value: source,
  label: source,
})));

const accessTableRows = computed(() => Object.entries(rules.value).map(([path, rule]) => ({
  path,
  rule,
  denyTotal:
    rule.deny.users.length + rule.deny.groups.length + (rule.denyAll ? 1 : 0),
  allowTotal: rule.allow.users.length + rule.allow.groups.length,
})));

const accessTableColumns = computed(() => [
  { key: "path", label: t("general.path"), sortable: true },
  {
    key: "denyTotal",
    label: t("access.totalDenied"),
    sortable: true,
    sortFn: (a, b) => (a.denyTotal ?? 0) - (b.denyTotal ?? 0),
  },
  {
    key: "allowTotal",
    label: t("access.totalAllowed"),
    sortable: true,
    sortFn: (a, b) => (a.allowTotal ?? 0) - (b.allowTotal ?? 0),
  },
  { key: "warning", label: "", narrow: true },
  {
    key: "edit",
    label: t("general.edit"),
    narrow: true,
    align: "right",
  },
]);

const activityViewerHref = computed(() => activityViewerPresets.access(selectedSource.value, "/"));

async function loadSourceAccessDefaults() {
  defaultsLoading.value = true;
  hydratingDefaults.value = true;
  try {
    const settings = await getSourceSettings();
    applySourceSettingsResponse(settings);
  } catch (e) {
    console.error(e);
    if (e?.message) {
      notify.showError(e.message);
    }
  } finally {
    defaultsLoading.value = false;
    await nextTick();
    hydratingDefaults.value = false;
  }
}

function canSaveSourceDefaults() {
  return (
    !defaultsLoading.value &&
    !savingDefaults.value &&
    !hydratingDefaults.value
  );
}

function applySourceSettingsResponse(settings) {
  const perms = settings?.defaultPermissions ?? {};
  const enforced = settings?.enforcedPermissions ?? {};
  lockedFromConfigPaths.value = Array.isArray(settings?.lockedFromConfigPaths)
    ? settings.lockedFromConfigPaths
    : [];
  sourceAccessDefaults.value = {
    view: perms.view !== false,
    download: perms.download !== false,
    modify: !!perms.modify,
    create: !!perms.create,
    delete: !!perms.delete,
  };
  sourceAccessEnforced.value = {
    view: !!enforced.view,
    download: !!enforced.download,
    modify: !!enforced.modify,
    create: !!enforced.create,
    delete: !!enforced.delete,
  };
}

async function onSourceAccessEnforcedChange(flag, value) {
  if (canSaveSourceDefaults()) {
    await patchDefaults({ enforcedPermissions: { [flag]: value } });
  }
}

async function patchDefaults(patch) {
  savingDefaults.value = true;
  try {
    const settings = await patchSourceSettings(patch);
    hydratingDefaults.value = true;
    applySourceSettingsResponse(settings);
    notify.showSuccessToast(t("settings.settingsUpdated"));
  } catch (e) {
    console.error(e);
    if (e?.message) {
      notify.showError(e.message);
    }
    await loadSourceAccessDefaults();
  } finally {
    savingDefaults.value = false;
    await nextTick();
    hydratingDefaults.value = false;
  }
}

function isConfigLockedPermission(flag) {
  return lockedFromConfigPaths.value.includes(`defaultPermissions.${flag}`);
}

function sourceDefaultPermissionsPatch(flag) {
  const perms = sourceAccessDefaults.value;
  switch (flag) {
    case "view":
      return { defaultPermissions: { view: perms.view } };
    case "download":
      return { defaultPermissions: { download: perms.download } };
    case "modify":
      return { defaultPermissions: { modify: perms.modify } };
    case "create":
      return { defaultPermissions: { create: perms.create } };
    case "delete":
      return { defaultPermissions: { delete: perms.delete } };
    default:
      return null;
  }
}

async function onSourceAccessDefaultsChange(flag, value) {
  if (!canSaveSourceDefaults() || !flag) {
    return;
  }
  if (isConfigLockedPermission(flag)) {
    return;
  }
  sourceAccessDefaults.value = { ...sourceAccessDefaults.value, [flag]: value };
  const patch = sourceDefaultPermissionsPatch(flag);
  if (patch) {
    await patchDefaults(patch);
  }
}

async function fetchRules() {
  const source = selectedSource.value;
  loading.value = true;
  error.value = null;
  accessPath.value = state.req.path || '/';
  try {
    const localRules = await accessApi.getAll(source);
    if (source !== selectedSource.value) {
      return;
    }
    rules.value = localRules;
  } catch (e) {
    if (source !== selectedSource.value) {
      return;
    }
    error.value = e;
  } finally {
    if (source === selectedSource.value) {
      loading.value = false;
    }
  }
}

function addAccess() {
  mutations.showPrompt({
    name: "access",
    props: {
      sourceName: selectedSource.value,
      path: "/"
    }
  });
}

function editAccess(path) {
  mutations.showPrompt({
    name: "access",
    props: {
      sourceName: selectedSource.value,
      path: path
    }
  });
}

onMounted(async () => {
  selectedSource.value = state.sources.current;
  await Promise.all([fetchRules(), loadSourceAccessDefaults()]);
  // Listen for access rule changes
  eventBus.on('accessRulesChanged', fetchRules);
});

onBeforeUnmount(() => {
  // Clean up event listener
  eventBus.off('accessRulesChanged', fetchRules);
});
</script>
<style scoped>
.card-title .form-flex-group {
  width: 100%;
  margin-bottom: var(--space-2);
}

.card-content.full {
  display: flex;
  flex-direction: column;
  align-items: stretch;
  width: 100%;
  box-sizing: border-box;
}

.card-content.full :deep(.settings-group) {
  width: 100%;
  max-width: 100%;
  margin-bottom: var(--space-3);
  margin-top: var(--space-2);
}

.card-content.full :deep(.settings-table-wrapper) {
  width: 100%;
  max-width: 100%;
  margin-top: var(--space-3);
  align-self: stretch;
}
</style>
