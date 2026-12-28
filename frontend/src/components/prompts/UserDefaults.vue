<template>
  <div class="card-content no-buttons user-defaults-prompt">
    <div v-if="loading" class="loading-hint">{{ t("general.loading") }}</div>

    <template v-else>
      <UserProfilePreferences
          v-model="preferenceSections"
          enforceable
          :enforced="enforced"
          :config-locked-paths="lockedFromConfigPaths"
          :show-thumbnail-master="false"
          @changed="onPreferenceSectionChange"
          @enforced-change="onEnforcedChange"
        />
        <UserDefaultsAccountSection
          :account="values.account"
          :enforced="enforced.account || {}"
          :enforced-permissions="enforced.account?.permissions || {}"
          :config-locked-paths="lockedFromConfigPaths"
          :show-require-password-change="passwordAccountDefaults"
          @account-change="({ field, value }) => onAccountFieldChange(field, value)"
          @enforced-change="({ field, value }) => patchEnforcedFlag('account', field, value)"
          @enforced-permission-change="({ field, value }) => patchEnforcedFlag('account', `permissions.${field}`, value)"
        />
    </template>
  </div>
</template>

<script setup vapor>
import { computed, nextTick, onMounted, ref } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { notify } from "@/notify/index.ts";
import { getUserDefaults, patchUserDefaults } from "@/api/settings.js";
import { getObjectProperty } from "@/utils/object.js";
import UserProfilePreferences from "@/components/settings/UserProfilePreferences.vue";
import UserDefaultsAccountSection from "@/components/settings/UserDefaultsAccountSection.vue";

defineProps({
  promptId: {
    type: [String, Number],
    default: null,
  },
});

function emptyEnforced() {
  return {
    sidebar: {},
    listing: {},
    preview: {},
    fileViewer: {},
    search: {},
    ui: {},
    account: { permissions: {} },
    fileLoading: {},
  };
}

function emptyDefaults() {
  return {
    sidebar: {},
    listing: {},
    preview: {},
    fileViewer: {},
    search: {},
    ui: {},
    account: { permissions: {} },
    fileLoading: {},
  };
}

const { t } = useI18n();

const loading = ref(true);
const saving = ref(false);
const hydrating = ref(false);
const lockedFromConfigPaths = ref([]);
const values = ref(emptyDefaults());
const enforced = ref(emptyEnforced());

const passwordAccountDefaults = computed(() => {
  const method = values.value.account?.loginMethod;
  return !method || method === "password";
});

const preferenceSections = computed({
  get: () => {
    const v = values.value;
    return {
      sidebar: { ...(v.sidebar || {}) },
      listing: { ...(v.listing || {}) },
      preview: { ...(v.preview || {}) },
      fileViewer: { ...(v.fileViewer || {}) },
      search: { ...(v.search || {}) },
      ui: { ...(v.ui || {}) },
      account: { ...(v.account || {}), permissions: { ...(v.account?.permissions || {}) } },
      fileLoading: { ...(v.fileLoading || {}) },
    };
  },
  set: (sections) => {
    values.value = {
      ...values.value,
      sidebar: { ...(sections.sidebar || {}) },
      listing: { ...(sections.listing || {}) },
      preview: { ...(sections.preview || {}) },
      fileViewer: { ...(sections.fileViewer || {}) },
      search: { ...(sections.search || {}) },
      ui: { ...(sections.ui || {}) },
      fileLoading: { ...(sections.fileLoading || {}) },
    };
  },
});

function normalizePreviewBool(val, defaultValue = true) {
  if (val === undefined || val === null) {
    return defaultValue;
  }
  return !!val;
}

async function applyResponse(data) {
  hydrating.value = true;
  lockedFromConfigPaths.value = Array.isArray(data.lockedFromConfigPaths)
    ? data.lockedFromConfigPaths
    : [];
  const v = data.values || {};
  const enf = data.enforced || {};
  values.value = {
    ...emptyDefaults(),
    ...v,
    sidebar: { ...(v.sidebar || {}) },
    listing: { ...(v.listing || {}) },
    preview: {
      image: normalizePreviewBool(v.preview?.image),
      video: normalizePreviewBool(v.preview?.video),
      audio: normalizePreviewBool(v.preview?.audio),
      office: normalizePreviewBool(v.preview?.office),
      folder: normalizePreviewBool(v.preview?.folder),
      models: normalizePreviewBool(v.preview?.models),
      popup: normalizePreviewBool(v.preview?.popup),
      motionVideoPreview: normalizePreviewBool(v.preview?.motionVideoPreview),
      disablePreviewExt: v.preview?.disablePreviewExt || "",
    },
    fileViewer: { ...(v.fileViewer || {}) },
    search: { ...(v.search || {}) },
    ui: { ...(v.ui || {}) },
    account: {
      ...(v.account || {}),
      permissions: { ...(v.account?.permissions || {}) },
    },
    fileLoading: { ...(v.fileLoading || {}) },
  };
  enforced.value = {
    ...emptyEnforced(),
    sidebar: { ...(enf.sidebar || {}) },
    listing: { ...(enf.listing || {}) },
    preview: { ...(enf.preview || {}) },
    fileViewer: { ...(enf.fileViewer || {}) },
    search: { ...(enf.search || {}) },
    ui: { ...(enf.ui || {}) },
    account: {
      ...(enf.account || {}),
      permissions: { ...(enf.account?.permissions || {}) },
    },
    fileLoading: { ...(enf.fileLoading || {}) },
  };
  await nextTick();
  hydrating.value = false;
}

function canPatch() {
  return !loading.value && !saving.value && !hydrating.value;
}

function isConfigLockedPath(path) {
  return lockedFromConfigPaths.value.includes(path);
}

async function load() {
  loading.value = true;
  hydrating.value = true;
  try {
    const data = await getUserDefaults();
    applyResponse(data);
  } catch (e) {
    console.error(e);
    if (e?.message) {
      notify.showError(e.message);
    }
  } finally {
    loading.value = false;
    await nextTick();
    hydrating.value = false;
  }
}

async function sendPatch(partial) {
  if (!canPatch()) {
    return;
  }
  saving.value = true;
  try {
    await patchUserDefaults(partial);
  } catch (e) {
    console.error(e);
    if (e?.message) {
      notify.showError(e.message);
    }
    await load();
  } finally {
    saving.value = false;
  }
}

function patchEnforcedFlag(section, key, value) {
  if (!canPatch()) {
    return;
  }
  const keyStr = String(key);
  if (section === "account" && keyStr.startsWith("permissions.")) {
    const permKey = keyStr.slice("permissions.".length);
    void sendPatch({ enforced: { account: { permissions: { [permKey]: value } } } });
    return;
  }
  void sendPatch({ enforced: { [section]: { [key]: value } } });
}

function onEnforcedChange({ section, field, value }) {
  patchEnforcedFlag(section, field, value);
}

function onPreferenceSectionChange({ section, field }) {
  if (!canPatch() || !section || !field) {
    return;
  }
  const path = `${section}.${field}`;
  if (isConfigLockedPath(path)) {
    return;
  }
  const sectionData = getObjectProperty(values.value, section);
  if (!sectionData) {
    return;
  }
  let value = getObjectProperty(sectionData, field);
  if (section === "preview" && typeof value === "boolean") {
    value = normalizePreviewBool(value);
  }
  void sendPatch({ [section]: { [field]: value } });
}

function onAccountFieldChange(field, value) {
  if (!canPatch() || !field) {
    return;
  }
  const fieldStr = String(field);
  if (isConfigLockedPath(`account.${fieldStr}`)) {
    return;
  }
  if (fieldStr.startsWith("permissions.")) {
    const permKey = fieldStr.slice("permissions.".length);
    values.value.account.permissions = {
      ...values.value.account.permissions,
      [permKey]: value,
    };
    void sendPatch({
      account: {
        permissions: {
          [permKey]: getObjectProperty(values.value.account.permissions, permKey),
        },
      },
    });
    return;
  }
  values.value.account[fieldStr] = value;
  void sendPatch({
    account: {
      [fieldStr]: getObjectProperty(values.value.account, fieldStr),
    },
  });
}

onMounted(() => {
  void load();
});
</script>

<style scoped>
.user-defaults-prompt :deep(.settings-group) {
  margin-bottom: var(--space-3);
}
</style>
