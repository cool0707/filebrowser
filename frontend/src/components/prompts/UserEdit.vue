<template>
  <div class="card-content">
    <errors v-if="error" :errorCode="error.status" />
    <StatusMessage v-if="user.loginMethod !== 'password' && !stateUser.permissions.admin" />
    <div v-if="showPasswordChangeSection">
      <label for="password">{{ t("general.password") }}</label>
      <div class="form-flex-group">
        <input class="input form-form" :class="{ 'form-invalid': invalidPassword }" aria-label="Password1"
          type="password" autocomplete="new-password" :placeholder="t('settings.enterPassword')"
          v-model="passwordRef" />
      </div>
      <div class="form-flex-group">
        <input class="input form-form" :class="{ 'flat-right': !isNew, 'form-invalid': invalidPassword }"
          aria-label="Password2" type="password" autocomplete="new-password"
          :placeholder="t('settings.enterPasswordAgain')" v-model="user.password" id="password" />
        <button
          v-if="!isNew"
          type="button"
          class="button button--outline form-button flat-left"
          :disabled="!canUpdatePassword"
          @click="submitUpdatePassword"
        >
          {{ t("general.update") }}
        </button>
      </div>
      <PasswordRequirementsHint :password="passwordRef" :confirm-password="user.password" />
      <div style="display: flex; flex-direction: column">
        <div class="settings-items">
          <ToggleSwitch class="item" v-model="user.otpEnabled" :name="t('otp.name')" />
        </div>
        <button class="button button--outline" type="button" v-if="user.otpEnabled" @click="newOTP" aria-label="Generate Code">
          {{ t("buttons.generateNewOtp") }}
        </button>
      </div>
      <hr />
    </div>
    <div v-if="globalVars.passkeyAvailable" style="margin-top: var(--space-2)">
      <span>{{ t("profileSettings.passkeys") }}</span>
      <div v-if="user.passkeyCredentials && user.passkeyCredentials.length > 0" class="passkey-list">
        <div v-for="pk in user.passkeyCredentials" :key="pk.id" class="passkey-item">
          <div class="passkey-info">
            <span class="passkey-name">{{ pk.name || t("profileSettings.passkeyDefaultName") }}</span>
            <span class="passkey-meta">
              {{ t("profileSettings.created") }} {{ formatDate(pk.createdAt) }}<span v-if="pk.lastUsedAt" class="passkey-last-used">{{ t("profileSettings.lastUsed") }} {{ formatDate(pk.lastUsedAt) }}</span>
            </span>
          </div>
          <button type="button" class="button button--outline button--red" @click="deletePasskey(pk.id)">
            {{ t("general.delete") }}
          </button>
        </div>
      </div>
      <div v-else class="passkey-empty">
        {{ t("profileSettings.noPasskeys") }}
      </div>
      <button type="button" class="button button--outline" style="margin-top: var(--space-2)" :disabled="addingPasskey" @click="addPasskey">
        {{ addingPasskey ? t("profileSettings.addingPasskey") : t("profileSettings.addPasskey") }}
      </button>
    </div>
    <div v-if="stateUser.permissions.admin">
      <p v-if="isNew">
        <label for="username">{{ t("general.username") }}</label>
        <input class="input" type="text" v-model="user.username" id="username" @input="emitUpdate" />
      </p>

      <div v-if="user.loginMethod === 'password' && globalVars.passwordAvailable && isNew">
        <label for="password">{{ t("general.password") }}</label>
        <div class="form-flex-group">
          <input class="input form-form" :class="{ 'form-invalid': invalidPassword }" aria-label="Password1"
            type="password" :placeholder="t('settings.enterPassword')" v-model="passwordRef" />
        </div>
        <div class="form-flex-group">
          <input class="input form-form" :class="{ 'flat-right': !isNew, 'form-invalid': invalidPassword }"
            type="password" :placeholder="t('settings.enterPasswordAgain')" aria-label="Password2"
            v-model="user.password" autocomplete="new-password" id="password" />
          <button
            v-if="!isNew"
            type="button"
            class="button button--outline form-button flat-left"
            :disabled="!canUpdatePassword"
            @click="submitUpdatePassword"
          >
            {{ t("general.update") }}
          </button>
        </div>
        <PasswordRequirementsHint :password="passwordRef" :confirm-password="user.password" />
      </div>

      <div style="padding-bottom: var(--space-4)" v-if="stateUser.permissions.admin">
        <label for="scopes">{{ t("settings.scopes") }}</label>
        <p class="small">{{ t("settings.sourcePermissionsHelp") }}</p>
        <ExpandDropdown
          v-model="selectedSourceNames"
          class="source-dropdown-select"
          :options="allSourceOptions"
          allow-multiple
          multi-summary-mode="count"
          :default-placeholder-if-empty="noSourcesPlaceholder"
          :aria-label="t('settings.scopes')"
        />
        <SettingsAccordion v-model="expandedSourceName" class="scope-blocks">
          <div class="scope-block" v-for="source in selectedSources" :key="source.name">
            <SettingsItem
              accordion
              :name="source.name"
              :title="sourceBlockTitle(source)"
              :collapsable="true"
            >
              <div class="scope-path-row">
                <label class="scope-path-label" :for="`user-edit-scope-path-${source.name}`">{{ t("settings.scopePath") }}</label>
                <button
                  type="button"
                  :id="`user-edit-scope-path-${source.name}`"
                  :aria-label="`user-edit-scope-path-${source.name}`"
                  class="clickable button button--outline scope-path-display"
                  @click="onScopePathRowClick(source)"
                >{{ scopePathDisplay(source) }}
                </button>
              </div>
              <source-file-permissions
                :permissions="sourcePermissionsFor(source.name)"
                @changed="({ key, value }) => onSourcePermissionChange(source.name, key, value)"
              />
              <div class="scope-quota-block">
                <ToggleSwitch
                  class="item"
                  :model-value="scopeQuotaEnabled(source)"
                  :name="t('quotas.scopeLimit')"
                  :description="t('quotas.scopeLimitDescription')"
                  @update:model-value="(v) => setScopeQuotaEnabled(source, v)"
                />
                <div v-if="scopeQuotaEnabled(source)" class="scope-quota-fields">
                  <ExpandDropdown
                    :model-value="scopeQuotaMeter(source)"
                    :options="scopeMeterOptions(source)"
                    :aria-label="t('quotas.usageCounting')"
                    @update:model-value="(v) => setScopeQuotaMeter(source, v)"
                  />
                  <p v-if="sourceIndexingDisabled(source.name)" class="scope-quota-hint">
                    {{ t("quotas.indexingDisabledMeterHint") }}
                  </p>
                  <p>{{ t("general.limit") }}</p>
                  <QuotaCustomLimitInput
                    :amount="scopeQuotaCustomAmount(source)"
                    :unit="scopeQuotaCustomUnit(source)"
                    :aria-label="t('general.limit')"
                    @update:amount="(v) => setScopeQuotaCustomAmount(source, v)"
                    @update:unit="(v) => setScopeQuotaCustomUnit(source, v)"
                  />
                </div>
              </div>
            </SettingsItem>
          </div>
        </SettingsAccordion>
      </div>

      <div v-if="stateUser.permissions.admin">
        <label for="loginMethod">{{ t("settings.loginMethod") }}</label>
        <ExpandDropdown
          v-model="user.loginMethod"
          input-id="loginMethod"
          :options="loginMethodOptions"
          :aria-label="t('settings.loginMethod')"
          @update:model-value="onLoginMethodChange"
        />
      </div>

      <div v-if="stateUser.permissions.admin && loaded" class="settings-items user-edit-hub">
        <SettingsButton
          class="item"
          :name="t('settings.userEditPreferences')"
          @activate="openPreferencesPrompt"
        />
        <SettingsButton
          class="item"
          :name="t('settings.userEditTools')"
          @activate="openToolsPrompt"
        />
        <SettingsButton
          class="item"
          :name="t('settings.userEditSidebarLinks')"
          @activate="openSidebarLinksPrompt"
        />
        <UserGroupsField
          class="item"
          v-model="groups"
          :disabled="!groupsReady"
          :username="user.username"
        />
        <p v-if="ssoGroupSyncApplies" class="group-note">{{ t("access.groupsOidcNote") }}</p>
      </div>

      <UserDefaultsAccountSection
        v-if="stateUser.permissions.admin && loaded"
        :enforceable="false"
        :start-collapsed="false"
        :account="editAccount"
        :enforced="enforcedAccount"
        :enforced-permissions="enforcedAccountPermissions"
        :show-require-password-change="user.loginMethod === 'password'"
        respect-enforced-policy
        @account-change="({ field, value }) => onEditAccountChange(field, value)"
      />
    </div>
  </div>

  <DialogActions @confirm="save">
    <button v-if="!isNew" @click.prevent="deletePrompt" type="button" class="button button--outline button--red"
      aria-label="Delete User" :title="t('general.delete')">
      {{ t("general.delete") }}
    </button>
  </DialogActions>
</template>

<script>
/** Flat user fields editable via admin user edit (matches profile PATCH surface). */
const PROFILE_SNAPSHOT_FIELDS = [
  "locale",
  "dateFormat",
  "themeColor",
  "customTheme",
  "quickDownload",
  "preview",
  "stickySidebar",
  "singleClick",
  "darkMode",
  "showHidden",
  "showToolsInSidebar",
  "fileLoading",
  "deleteAfterArchive",
  "deleteWithoutConfirming",
  "preferEditorForMarkdown",
  "preferEditorForHtml",
  "disablePreviewExt",
  "disableViewingExt",
  "disableOnlyOfficeExt",
  "hideFileExt",
  "disableQuickToggles",
  "disableSearchOptions",
  "hideSidebarFileActions",
  "hideSidebarStorage",
  "showCopyPath",
  "showTypeColumn",
  "showCreationDateColumn",
  "hideFilesInTree",
  "showSelectMultiple",
  "debugOffice",
  "viewMode",
  "gallerySize",
  "promptRightCloseButton",
  "newFileTemplate",
];
</script>

<script setup vapor>
import { computed, onBeforeUnmount, onMounted, ref, watch } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { mutations, state } from "@/store/index.ts";
import { usersApi, settingsApi, authApi, accessApi } from "@/api/index.js";
import ExpandDropdown from "@/components/settings/ExpandDropdown.vue";
import SourceFilePermissions from "@/components/settings/SourceFilePermissions.vue";
import SettingsItem from "@/components/settings/SettingsItem.vue";
import SettingsAccordion from "@/components/settings/SettingsAccordion.vue";
import ToggleSwitch from "@/components/settings/ToggleSwitch.vue";
import QuotaCustomLimitInput from "@/components/settings/QuotaCustomLimitInput.vue";
import SettingsButton from "@/components/settings/SettingsButton.vue";
import UserDefaultsAccountSection from "@/components/settings/UserDefaultsAccountSection.vue";
import PasswordRequirementsHint from "@/components/PasswordRequirementsHint.vue";
import UserGroupsField from "@/components/settings/UserGroupsField.vue";
import Errors from "@/views/Errors.vue";
import { evaluatePasswordPolicy } from "@/utils/passwordPolicy.js";
import { notify } from "@/notify/index.ts";
import { validateLogin } from "@/utils/auth.js";
import { isGuestUser } from "@/utils/guestSettings.ts";
import { globalVars } from "@/utils/constants.ts";
import { eventBus } from "@/store/eventBus.ts";
import { getObjectProperty, setObjectProperty } from "@/utils/object.js";
import {
  GB,
  bytesFromCustomAmount,
  customAmountFromBytes,
} from "@/utils/quotaUnits.js";
import {
  sectionsFromFlatUser,
  applySectionsToFlatUser,
  isFlatProfileFieldEnforced,
} from "@/utils/userProfileSections.js";
import {
  createUserEditSession,
  destroyUserEditSession,
  getUserEditSession,
  subscribeUserEditSession,
  updateUserEditSession,
  setAccountField,
} from "@/utils/userEditSession.js";
import DialogActions from "@/components/DialogActions.vue";
import StatusMessage from "@/components/StatusMessage.vue";

const props = defineProps({
  /** Login name of the user being edited (omit for “new user”). */
  targetUsername: {
    type: String,
    required: false,
  },
  promptId: {
    type: [String, Number],
    required: false,
  },
});

const { t } = useI18n();

const error = ref(null);
const originalSnapshot = ref(null);
const user = ref({
  scopes: [],
  username: "",
  password: "",
  permissions: { admin: false },
  otpEnabled: false,
  loginMethod: null, // Will be set based on available methods
  // Placeholders: the whole object is replaced by the loaded/default user
  lockPassword: false,
  requirePasswordChange: false,
  disableSettings: false,
  disableUpdateNotifications: false,
  showAdvancedProfile: false,
  allowCustomShareURL: false,
  maxConcurrentTranscodes: 1,
  toolAccess: {},
  sidebarLinks: [],
  passkeyCredentials: [],
});
const loaded = ref(false);
const profileLoadKey = ref(0);
const profileUser = ref({ preview: {}, permissions: {}, fileLoading: {} });
const sourceList = ref([]);
const selectedSources = ref([]);
const expandedSourceName = ref(null);
const passwordRef = ref("");
const pendingScopeSelectionContextId = ref(null);
const pendingScopeSourceName = ref(null);
const addingPasskey = ref(false);
const groups = ref([]);
const originalGroups = ref([]);
const groupsReady = ref(false);
const createdUser = ref(false);
const sourceFilePermissionDefaults = ref(null);
const sessionUnsubscribe = ref(null);
const editAccount = ref({
  lockPassword: false,
  requirePasswordChange: false,
  disableSettings: false,
  disableUpdateNotifications: false,
  showAdvancedProfile: false,
  allowCustomShareURL: false,
  maxConcurrentTranscodes: 1,
  permissions: {
    admin: false,
    share: false,
    api: false,
    realtime: false,
  },
});
const settings = computed(() => state.settings);
const ssoGroupSyncApplies = computed(() => ["oidc", "ldap", "jwt", "proxy"].includes(user.value.loginMethod));
const isNew = computed(() => !props.targetUsername);
const stateUser = computed(() => state.user);

const noSourcesPlaceholder = computed(() => t("general.sources", {
  prefix: t("general.no", { suffix: " " }),
}));

const invalidPassword = computed(() => {
  const p = passwordPolicy.value;
  if (String(passwordRef.value ?? "").length === 0 && String(user.value.password ?? "").length === 0) {
    return false;
  }
  return !p.valid;
});

const passwordPolicy = computed(() => evaluatePasswordPolicy(passwordRef.value, user.value.password));

/** Update is allowed only when both password fields match and meet server policy. */
const canUpdatePassword = computed(() => passwordPolicy.value.valid);

const passwordAvailable = computed(() => globalVars.passwordAvailable);

const allSourceOptions = computed(() => (sourceList.value || []).map((source) => ({
  value: source.name,
  label: source.name,
})));

const selectedSourceNames = computed({
  get: () => {
    return selectedSources.value.map((source) => source.name).filter(Boolean);
  },
  set: (names) => {
    const selected = Array.isArray(names) ? names.filter(Boolean) : [];
    const previousByName = new Map(
      selectedSources.value
        .filter((source) => source.name)
        .map((source) => [source.name, source])
    );
    const previousNames = selectedSourceNames.value;
    for (const name of previousNames) {
      if (!selected.includes(name)) {
        const idx = selectedSources.value.findIndex((source) => source.name === name);
        if (idx >= 0) {
          selectedSources.value.splice(idx, 1);
        }
      }
    }
    selectedSources.value = selected.map((name) => {
      if (previousByName.has(name)) {
        return previousByName.get(name);
      }
      return {
        name,
        scope: "/",
        permissions: undefined,
        permissionsExplicit: false,
      };
    });
    if (
      expandedSourceName.value !== null
      && !selected.includes(expandedSourceName.value)
    ) {
      expandedSourceName.value = null;
    }
    emitUserUpdate();
    syncSessionState();
  },
});

const loginMethodOptions = computed(() => {
  const options = [];
  if (isGuestUser(user.value)) {
    return [{ value: "guest", label: t("general.guest") }];
  }
  if (globalVars.passwordAvailable) {
    options.push({ value: "password", label: t("general.password") });
  }
  if (globalVars.oidcAvailable) {
    options.push({ value: "oidc", label: "OIDC" });
  }
  if (globalVars.proxyAvailable) {
    options.push({ value: "proxy", label: "Proxy" });
  }
  if (globalVars.ldapAvailable) {
    options.push({ value: "ldap", label: "LDAP" });
  }
  if (globalVars.jwtAvailable) {
    options.push({ value: "jwt", label: "JWT" });
  }
  return options;
});

/** Password change (existing user): self-service requires password login; admins editing another user always see it. */
const showPasswordChangeSection = computed(() => {
  if (isNew.value || !globalVars.passwordAvailable || isGuestUser(user.value)) {
    return false;
  }
  if (stateUser.value.permissions?.admin && stateUser.value.username !== user.value.username) {
    return true;
  }
  if (user.value.loginMethod !== "password") {
    return false;
  }
  return stateUser.value.loginMethod === "password";
});

const firstAvailableLoginMethod = computed(() => {
  if (globalVars.passwordAvailable) return "password";
  if (globalVars.oidcAvailable) return "oidc";
  if (globalVars.proxyAvailable) return "proxy";
  if (globalVars.ldapAvailable) return "ldap";
  return "password"; // fallback
});

const enforcedPreferences = computed(() => state.enforcedUserDefaults || {});
const enforcedAccount = computed(() => enforcedPreferences.value.account || {});
const enforcedAccountPermissions = computed(() => enforcedAccount.value.permissions || {});

function updatePromptTitle() {
  // Update the prompt display name to show the username
  // This allows the title to show the actual username instead of just the generic "user-edit" title
  const displayName = isNew.value
    ? t("general.newUser")
    : t("settings.modifyOtherUserTitle", { username: user.value.username });
  mutations.updatePromptTitle(props.promptId, displayName);
}

function sourceIndexingDisabled(sourceName) {
  return Boolean(state.sources.info?.[sourceName]?.indexingDisabled);
}

function scopeMeterOptions(source) {
  const opts = [
    { value: "index_scope", label: t("quotas.meterIndexScope") },
    { value: "accounted", label: t("quotas.meterAccounted") },
  ];
  if (sourceIndexingDisabled(source.name)) {
    return opts.filter((o) => o.value === "accounted");
  }
  return opts;
}

function ensureScopeQuota(source) {
  if (!source.quota) {
    source.quota = {
      limitBytes: 0,
      meter: "index_scope",
      customAmount: 10,
      customUnit: "gb",
    };
  }
  return source.quota;
}

function scopeQuotaEnabled(source) {
  return (source.quota?.limitBytes || 0) > 0;
}

function setScopeQuotaEnabled(source, enabled) {
  const q = ensureScopeQuota(source);
  if (!enabled) {
    q.limitBytes = 0;
    return;
  }
  if (!q.limitBytes) {
    q.limitBytes = 10 * GB;
    q.customAmount = 10;
    q.customUnit = "gb";
  }
  if (sourceIndexingDisabled(source.name)) {
    q.meter = "accounted";
  }
}

function scopeQuotaMeter(source) {
  return ensureScopeQuota(source).meter || "index_scope";
}

function setScopeQuotaMeter(source, meter) {
  ensureScopeQuota(source).meter = meter;
}

function scopeQuotaCustomAmount(source) {
  return ensureScopeQuota(source).customAmount || 10;
}

function scopeQuotaCustomUnit(source) {
  return ensureScopeQuota(source).customUnit || "gb";
}

function setScopeQuotaCustomAmount(source, value) {
  setScopeQuotaCustom(source, value, scopeQuotaCustomUnit(source));
}

function setScopeQuotaCustomUnit(source, unit) {
  setScopeQuotaCustom(source, scopeQuotaCustomAmount(source), unit);
}

function setScopeQuotaCustom(source, amount, unit) {
  const q = ensureScopeQuota(source);
  q.customAmount = Number(amount) || 1;
  q.customUnit = unit === "mb" ? "mb" : "gb";
  q.limitBytes = bytesFromCustomAmount(q.customAmount, q.customUnit);
}

function cloneUserRecord(user) {
  return JSON.parse(
    JSON.stringify(user ?? { preview: {}, permissions: {}, fileLoading: {} })
  );
}

function syncProfileUserFromFormUser() {
  const prepared = prepareProfileUser(cloneUserRecord(user.value));
  if (typeof prepared.showToolsInSidebar !== "boolean") {
    prepared.showToolsInSidebar = true;
  }
  profileUser.value = prepared;
  profileLoadKey.value += 1;
}

function applyProfileUserToFormUser() {
  applySectionsToFlatUser(user.value, sectionsFromFlatUser(profileUser.value));
}

async function fetchExistingUserRecord(username) {
  if (username === state.user?.username) {
    return cloneUserRecord(state.user);
  }
  return await usersApi.get(username);
}

function defaultPermissions() {
  return {
    admin: false,
    api: false,
    share: false,
    realtime: false,
  };
}

function defaultSourceFilePermissions() {
  if (sourceFilePermissionDefaults.value) {
    return { ...sourceFilePermissionDefaults.value };
  }
  return {
    view: true,
    download: true,
    modify: false,
    create: false,
    delete: false,
  };
}

async function loadSourceFilePermissionDefaults() {
  if (sourceFilePermissionDefaults.value) {
    return;
  }
  try {
    const settings = await settingsApi.getSourceSettings();
    const defaults = settings?.defaultPermissions ?? {};
    sourceFilePermissionDefaults.value = {
      view: defaults.view !== false,
      download: defaults.download !== false,
      modify: !!defaults.modify,
      create: !!defaults.create,
      delete: !!defaults.delete,
    };
  } catch (e) {
    console.error(e);
    sourceFilePermissionDefaults.value = {
      view: true,
      download: true,
      modify: false,
      create: false,
      delete: false,
    };
  }
}

function onSourcePermissionChange(sourceName, key, value) {
  const scope = selectedSources.value.find((entry) => entry.name === sourceName);
  if (!scope) {
    return;
  }
  scope.permissions = { ...sourcePermissionsFor(sourceName), [key]: value };
  markScopePermissionsExplicit(sourceName);
}

function markScopePermissionsExplicit(sourceName) {
  const scope = selectedSources.value.find((entry) => entry.name === sourceName);
  if (scope) {
    scope.permissionsExplicit = true;
  }
}

function sourcePermissionsFor(sourceName) {
  const scope = selectedSources.value.find((entry) => entry.name === sourceName);
  if (!scope) {
    return defaultSourceFilePermissions();
  }
  if (!scope.permissions) {
    scope.permissions = { ...defaultSourceFilePermissions() };
  }
  return scope.permissions;
}

function sourceBlockTitle(source) {
  return source?.name || "";
}

function normalizeFormUser(raw, { fromDefaultsTemplate = false } = {}) {
  const user = { ...(raw ?? {}) };
  // Flat API users always have `preview`; only merge nested defaults for template payloads.
  if (fromDefaultsTemplate) {
    applySectionsToFlatUser(user, {
      sidebar: user.sidebar || {},
      listing: user.listing || {},
      preview: user.preview || {},
      fileViewer: user.fileViewer || {},
      search: user.search || {},
      ui: user.ui || {},
      account: user.account || {},
      fileLoading: user.fileLoading || {},
    });
  }
  if (user.account && typeof user.account === "object") {
    const account = user.account;
    user.lockPassword = !!account.lockPassword;
    user.requirePasswordChange = !!account.requirePasswordChange;
    user.disableSettings = !!account.disableSettings;
    user.disableUpdateNotifications = !!account.disableUpdateNotifications;
    if (account.allowCustomShareURL !== undefined) {
      user.allowCustomShareURL = !!account.allowCustomShareURL;
    }
    if (account.loginMethod) {
      user.loginMethod = account.loginMethod;
    }
    if (account.permissions && typeof account.permissions === "object") {
      user.permissions = {
        admin: !!account.permissions.admin,
        share: !!account.permissions.share,
        api: !!account.permissions.api,
        realtime: !!account.permissions.realtime,
      };
    }
  }
  if (user.permissions) {
    delete user.permissions.modify;
    delete user.permissions.create;
    delete user.permissions.delete;
    delete user.permissions.download;
    delete user.permissions.view;
  }
  if (user.permissions === null || user.permissions === undefined) {
    user.permissions = defaultPermissions();
  }
  if (!user.locale && user.ui?.locale) {
    user.locale = user.ui.locale;
  }
  delete user.account;
  delete user.sidebar;
  delete user.listing;
  delete user.fileViewer;
  delete user.search;
  delete user.ui;
  user.scopes = normalizeScopesForForm(user.scopes, user.sourcePermissions);
  delete user.sourcePermissions;
  return prepareProfileUser(user);
}

function prepareProfileUser(user) {
  if (!user.preview || typeof user.preview !== "object") {
    user.preview = {};
  }
  if (!user.fileLoading || typeof user.fileLoading !== "object") {
    user.fileLoading = {};
  }
  if (typeof user.showToolsInSidebar !== "boolean") {
    user.showToolsInSidebar = true;
  }
  return user;
}

function normalizeScopesForForm(scopes, legacySourcePermissions) {
  const normalized = Array.isArray(scopes) ? scopes.map((scope) => ({
    name: scope?.name || "",
    scope: normalizeScopeForApi(scope?.scope),
    permissions: scope?.permissions
      ? { ...scope.permissions }
      : undefined,
    quota: scope?.quota ? { ...scope.quota } : undefined,
    permissionsExplicit: !!scope?.permissions,
  })) : [];
  if (legacySourcePermissions && typeof legacySourcePermissions === "object") {
    for (const entry of normalized) {
      if (!entry.permissions && legacySourcePermissions[entry.name]) {
        entry.permissions = { ...legacySourcePermissions[entry.name] };
      }
    }
  }
  for (const entry of normalized) {
    if (!entry.permissions) {
      entry.permissionsExplicit = false;
    }
    if (entry.quota?.limitBytes > 0) {
      const { amount, unit } = customAmountFromBytes(entry.quota.limitBytes);
      entry.quota.customAmount = amount;
      entry.quota.customUnit = unit;
    }
  }
  return normalized;
}

/** Scope path sent to the API: trimmed, or "/" when empty (matches backend root). */
function normalizeScopeForApi(scope) {
  const t = String(scope ?? "").trim();
  return t.length > 0 ? t : "/";
}

async function fetchData() {
  mutations.setLoading("users", true);
  try {
    if (isNew.value) {
      const response = await settingsApi.getUserDefaults();
      const defaults = response?.values ?? response;
      user.value = normalizeFormUser(defaults, { fromDefaultsTemplate: true });
      user.value.password = "";
    } else {
      const uname = props.targetUsername;
      if (!uname) {
        return;
      }
      user.value = normalizeFormUser(await fetchExistingUserRecord(uname));
      user.value.password = "";
      // Normalize scopes to ensure they're in {name, scope} format only
      if (user.value.scopes && Array.isArray(user.value.scopes)) {
        user.value.scopes = normalizeScopesForForm(user.value.scopes);
      }
    }
    ensureValidLoginMethod();
    syncProfileUserFromFormUser();
  } catch (e) {
    error.value = e;
  } finally {
    mutations.setLoading("users", false);
    // Update prompt name after user data is loaded
    updatePromptTitle();
  }
}

/** Falls back to the first login method when the one of the user is not set or turned off. */
function ensureValidLoginMethod() {
  if (isGuestUser(user.value)) return;
  const { passwordAvailable, oidcAvailable, proxyAvailable, ldapAvailable, jwtAvailable } = globalVars;
  const available = {
    password: passwordAvailable,
    oidc: oidcAvailable,
    proxy: proxyAvailable,
    ldap: ldapAvailable,
    jwt: jwtAvailable,
  };
  if (!available[user.value.loginMethod]) {
    user.value.loginMethod = firstAvailableLoginMethod.value;
  }
}

async function initializeForm() {
  await loadSourceFilePermissionDefaults();
  if (!stateUser.value.permissions.admin) {
    sourceList.value = user.value.scopes || [];
  } else {
    sourceList.value = await settingsApi.get("sources");
  }

  user.value.password = user.value.password || "";
  // Set default login method
  setDefaultLoginMethod();
  const catalogueNames = new Set((sourceList.value || []).map((source) => source.name));
  selectedSources.value = (user.value.scopes || [])
    .filter((scope) => scope?.name && catalogueNames.has(scope.name))
    .map((scope) => ({
    name: scope.name || "",
    scope: normalizeScopeForApi(scope.scope),
    permissions: scope.permissions
      ? { ...scope.permissions }
      : undefined,
    quota: scope.quota ? { ...scope.quota } : undefined,
    permissionsExplicit: !!scope.permissions,
  }));

  if (isNew.value && selectedSources.value.length === 0 && sourceList.value.length > 0) {
    selectedSourceNames.value = [sourceList.value[0].name];
  }
  syncEditAccountForm();
  if (!isNew.value) {
    originalSnapshot.value = JSON.parse(JSON.stringify(buildEditableSnapshot()));
  }
  syncSessionState();
  sessionUnsubscribe.value = subscribeUserEditSession((session) => {
    applySessionState(session);
  });
  loaded.value = true;
}

function syncSessionState() {
  if (!stateUser.value.permissions.admin) {
    return;
  }
  const payload = {
    targetUsername: props.targetUsername,
    user: user.value,
    profileUser: profileUser.value,
    selectedSources: selectedSources.value,
    originalSnapshot: originalSnapshot.value,
  };
  if (!getUserEditSession()) {
    createUserEditSession(payload);
  } else {
    updateUserEditSession(payload);
  }
}

function applySessionState(session) {
  if (!session || !loaded.value) {
    return;
  }
  if (session.user) {
    user.value = { ...user.value, ...session.user };
    syncEditAccountForm();
  }
  if (session.profileUser) {
    profileUser.value = JSON.parse(JSON.stringify(session.profileUser));
    profileLoadKey.value += 1;
  }
  if (session.selectedSources) {
    const sessionSources = JSON.stringify(session.selectedSources);
    if (sessionSources !== JSON.stringify(selectedSources.value)) {
      selectedSources.value = JSON.parse(sessionSources);
    }
  }
}

function openPreferencesPrompt() {
  syncSessionState();
  mutations.showPrompt({
    name: "user-edit-preferences",
    props: { title: t("settings.userEditPreferences") },
  });
}

function openToolsPrompt() {
  syncSessionState();
  mutations.showPrompt({
    name: "user-edit-tools",
    props: { title: t("settings.userEditTools") },
  });
}

function openSidebarLinksPrompt() {
  syncSessionState();
  mutations.showPrompt({
    name: "user-edit-sidebar-links",
    props: { title: t("settings.userEditSidebarLinks") },
  });
}

function buildScopesPayload() {
  return selectedSources.value.map((source) => {
    const entry = {
      name: source.name || "",
      scope: normalizeScopeForApi(source.scope),
      permissions: { ...sourcePermissionsFor(source.name) },
    };
    if (source.quota && source.quota.limitBytes > 0) {
      entry.quota = {
        id: source.quota.id || "",
        limitBytes: source.quota.limitBytes,
        meter: sourceIndexingDisabled(source.name)
          ? "accounted"
          : (source.quota.meter || "index_scope"),
      };
    }
    return entry;
  });
}

function normalizeScopesForCompare(scopes) {
  return [...scopes]
    .map((scope) => ({
      name: scope.name || "",
      scope: normalizeScopeForApi(scope.scope),
      permissions: scope.permissions ? { ...scope.permissions } : undefined,
      quota: scope.quota ? { ...scope.quota } : undefined,
    }))
    .sort((a, b) => a.name.localeCompare(b.name));
}

function buildProfileSnapshot(user) {
  let snapshot = {};
  for (const field of PROFILE_SNAPSHOT_FIELDS) {
    snapshot = setObjectProperty(snapshot, field, getObjectProperty(user, field));
  }
  if (snapshot.preview && typeof snapshot.preview === "object") {
    snapshot.preview = { ...snapshot.preview };
  }
  if (snapshot.fileLoading && typeof snapshot.fileLoading === "object") {
    snapshot.fileLoading = { ...snapshot.fileLoading };
  }
  return snapshot;
}

function buildEditableSnapshot() {
  applyEditAccountToUser();
  const permissions = user.value.permissions || defaultPermissions();
  return {
    scopes: normalizeScopesForCompare(buildScopesPayload()),
    loginMethod: user.value.loginMethod ?? null,
    otpEnabled: !!user.value.otpEnabled,
    lockPassword: !!user.value.lockPassword,
    requirePasswordChange: !!user.value.requirePasswordChange,
    disableSettings: !!user.value.disableSettings,
    disableUpdateNotifications: !!user.value.disableUpdateNotifications,
    showAdvancedProfile: !!user.value.showAdvancedProfile,
    allowCustomShareURL: !!user.value.allowCustomShareURL,
    maxConcurrentTranscodes: Math.max(1, Number(user.value.maxConcurrentTranscodes) || 1),
    permissions: {
      admin: !!permissions.admin,
      share: !!permissions.share,
      api: !!permissions.api,
      realtime: !!permissions.realtime,
    },
    toolAccess: user.value.toolAccess ? { ...user.value.toolAccess } : {},
    sidebarLinks: Array.isArray(user.value.sidebarLinks)
      ? JSON.parse(JSON.stringify(user.value.sidebarLinks))
      : [],
    profile: buildProfileSnapshot(profileUser.value),
  };
}

function computeChangedFields() {
  if (!originalSnapshot.value) {
    return [];
  }
  const current = buildEditableSnapshot();
  const orig = originalSnapshot.value;
  const fields = [];
  if (JSON.stringify(current.scopes) !== JSON.stringify(orig.scopes)) {
    fields.push("scopes");
  }
  if (current.loginMethod !== orig.loginMethod) {
    fields.push("loginMethod");
  }
  if (current.otpEnabled !== orig.otpEnabled) {
    fields.push("otpEnabled");
  }
  if (current.lockPassword !== orig.lockPassword && !enforcedAccount.value.lockPassword) {
    fields.push("lockPassword");
  }
  if (
    current.requirePasswordChange !== orig.requirePasswordChange
    && !enforcedAccount.value.requirePasswordChange
  ) {
    fields.push("requirePasswordChange");
  }
  if (current.disableSettings !== orig.disableSettings && !enforcedAccount.value.disableSettings) {
    fields.push("disableSettings");
  }
  if (
    current.disableUpdateNotifications !== orig.disableUpdateNotifications
    && !enforcedAccount.value.disableUpdateNotifications
  ) {
    fields.push("disableUpdateNotifications");
  }
  if (
    current.showAdvancedProfile !== orig.showAdvancedProfile
    && !enforcedAccount.value.showAdvancedProfile
  ) {
    fields.push("showAdvancedProfile");
  }
  if (
    current.allowCustomShareURL !== orig.allowCustomShareURL
    && !enforcedAccount.value.allowCustomShareURL
  ) {
    fields.push("allowCustomShareURL");
  }
  if (
    current.maxConcurrentTranscodes !== orig.maxConcurrentTranscodes
    && !enforcedAccount.value.maxConcurrentTranscodes
  ) {
    fields.push("maxConcurrentTranscodes");
  }
  if (JSON.stringify(current.permissions) !== JSON.stringify(orig.permissions)) {
    const permissionFields = ["admin", "share", "api", "realtime"];
    for (const perm of permissionFields) {
      if (
        getObjectProperty(current.permissions, perm) !== getObjectProperty(orig.permissions, perm)
        && !getObjectProperty(enforcedAccountPermissions.value, perm)
      ) {
        fields.push("permissions");
        break;
      }
    }
  }
  if (JSON.stringify(current.toolAccess) !== JSON.stringify(orig.toolAccess)) {
    fields.push("toolAccess");
  }
  if (JSON.stringify(current.sidebarLinks) !== JSON.stringify(orig.sidebarLinks)) {
    fields.push("sidebarLinks");
  }
  for (const field of PROFILE_SNAPSHOT_FIELDS) {
    if (isFlatProfileFieldEnforced(enforcedPreferences.value, field)) {
      continue;
    }
    if (
      JSON.stringify(getObjectProperty(current.profile, field))
        !== JSON.stringify(getObjectProperty(orig.profile, field))
    ) {
      fields.push(field);
    }
  }
  return fields;
}

function syncEditAccountForm() {
  const p = user.value.permissions || {};
  editAccount.value.lockPassword = !!user.value.lockPassword;
  editAccount.value.requirePasswordChange = !!user.value.requirePasswordChange;
  editAccount.value.disableSettings = !!user.value.disableSettings;
  editAccount.value.disableUpdateNotifications = !!user.value.disableUpdateNotifications;
  editAccount.value.showAdvancedProfile = !!user.value.showAdvancedProfile;
  editAccount.value.allowCustomShareURL = !!user.value.allowCustomShareURL;
  editAccount.value.maxConcurrentTranscodes = user.value.maxConcurrentTranscodes > 0
    ? user.value.maxConcurrentTranscodes
    : 1;
  editAccount.value.permissions = {
    admin: !!p.admin,
    share: !!p.share,
    api: !!p.api,
    realtime: !!p.realtime,
  };
}

function applyEditAccountToUser() {
  user.value.lockPassword = editAccount.value.lockPassword;
  user.value.requirePasswordChange = editAccount.value.requirePasswordChange;
  user.value.disableSettings = editAccount.value.disableSettings;
  user.value.disableUpdateNotifications = editAccount.value.disableUpdateNotifications;
  user.value.showAdvancedProfile = editAccount.value.showAdvancedProfile;
  user.value.allowCustomShareURL = editAccount.value.allowCustomShareURL;
  user.value.maxConcurrentTranscodes = Math.max(1, Number(editAccount.value.maxConcurrentTranscodes) || 1);
  if (!user.value.permissions) {
    user.value.permissions = defaultPermissions();
  }
  user.value.permissions.admin = editAccount.value.permissions.admin;
  user.value.permissions.share = editAccount.value.permissions.share;
  user.value.permissions.api = editAccount.value.permissions.api;
  user.value.permissions.realtime = editAccount.value.permissions.realtime;
}

function onEditAccountChange(field, value) {
  setAccountField(editAccount.value, field, value);
  applyEditAccountToUser();
  emitUpdate();
  syncSessionState();
}

function onLoginMethodChange(value) {
  profileUser.value.loginMethod = value;
  emitUpdate();
  syncSessionState();
}

function deletePrompt() {
  mutations.showPrompt({
    name: "generic",
    props: {
      title: t("general.delete"),
      body: t("prompts.deleteUserMessage"),
      buttons: [
        {
          label: t("general.delete"),
          className: "button--red",
          action: async () => {
            try {
              await usersApi.deleteUser(user.value.username);
              notify.showSuccessToast(t("settings.userDeleted"));
              eventBus.emit('usersChanged');
              mutations.closeTopPrompt(); // close delete user prompt confirmation
              mutations.closeTopPrompt(); // close user prompt since user doens't exist anymore
            } catch (e) {
              console.error(e);
              notify.showError(e);
            }
          },
        },
      ],
    },
  });
}

async function loadGroups() {
  if (!state.user.permissions.admin || isNew.value) {
    groupsReady.value = true;
    return;
  }
  try {
    groups.value = (await accessApi.getUserGroups(user.value.username)).groups || [];
    originalGroups.value = [...groups.value];
    groupsReady.value = true;
  } catch (e) {
    notify.showError(e);
  }
}

async function saveGroups(username) {
  if (!state.user.permissions.admin) return;
  const norm = (g) => JSON.stringify([...(g || [])].sort());
  if (norm(groups.value) === norm(originalGroups.value)) return;
  await accessApi.saveUserGroups(username, groups.value);
  originalGroups.value = [...groups.value];
  eventBus.emit("groupsChanged");
}

async function save(event) {
  event.preventDefault();
  if (!groupsReady.value) return;
  try {
    const session = getUserEditSession();
    if (session) {
      const newUserCredentials = isNew.value
        ? {
            username: user.value.username,
            password: user.value.password,
            passwordRef: passwordRef.value,
          }
        : null;
      applySessionState(session);
      if (newUserCredentials) {
        user.value.username = newUserCredentials.username;
        if (newUserCredentials.password) {
          user.value.password = newUserCredentials.password;
        }
        if (newUserCredentials.passwordRef) {
          passwordRef.value = newUserCredentials.passwordRef;
        }
      }
    }
    if (isNew.value && canUpdatePassword.value) {
      user.value.password = passwordRef.value;
    }
    applyEditAccountToUser();
    applyProfileUserToFormUser();
    // Profile sections carry a stale account snapshot; restore admin-edited account fields.
    applyEditAccountToUser();
    const scopesToSend = buildScopesPayload();
    const payload = {
      ...user.value,
      scopes: scopesToSend,
    };
    delete payload.sourcePermissions;

    if (isNew.value) {
      if (!state.user.permissions.admin) {
        notify.showError(t("settings.userNotAdmin"));
        return;
      }
      if (
        payload.loginMethod === "password"
        && globalVars.passwordAvailable
        && !passwordPolicy.value.valid
      ) {
        notify.showError(
          t("settings.passwordRequirementsMinLength", {
            min: passwordPolicy.value.minLength,
          }),
        );
        return;
      }
      // Skip creation on a retry after the user was created but a group change failed.
      if (!createdUser.value) {
        await usersApi.create(payload);
        createdUser.value = true;
      }
      await saveGroups(payload.username);
      // Emit event to refresh user list
      eventBus.emit('usersChanged');
      // Close the prompt
      mutations.closeTopPrompt();
    } else {
      const fields = computeChangedFields();
      if (fields.length === 0) {
        // Group membership is saved separately from the user fields.
        await saveGroups(payload.username);
        eventBus.emit('usersChanged');
        mutations.closeTopPrompt();
        return;
      }
      await usersApi.update(payload, fields);
      await saveGroups(payload.username);
      if (payload.username === state.user.username) {
        await validateLogin();
      }
      eventBus.emit('usersChanged');
      notify.showSuccessToast(t("settings.userUpdated"));
      mutations.closeTopPrompt();
    }
  } catch (e) {
    notify.showError(e);
  }
}

function newOTP() {
  mutations.showPrompt({
    name: "password",
    props: {
      infoText: t("prompts.confirmPasswordToSaveUser"),
      submitLabel: t("general.confirm"),
      submitCallback: (accountPassword) => {
        mutations.showPrompt({
          name: "totp",
          props: {
            generate: true,
            username: user.value.username,
            password: accountPassword,
          },
        });
      },
    },
  });
}

async function submitUpdatePassword(event) {
  event.preventDefault();
  if (!canUpdatePassword.value) {
    return;
  }
  try {
    await usersApi.update(user.value, ["password"]);
    eventBus.emit("usersChanged");
    notify.showSuccessToast(t("settings.userUpdated"));
  } catch (e) {
    notify.showError(e);
  }
}

function emitUserUpdate() {
  // Update the user object with current scopes
  user.value = { ...user.value, scopes: selectedSources.value };
  // Ensure loginMethod is preserved
  if (!user.value.loginMethod) {
    user.value.loginMethod = firstAvailableLoginMethod.value;
  }
}

function emitUpdate() {
  // Update the user object
  user.value = { ...user.value };
  // Ensure loginMethod is preserved
  if (!user.value.loginMethod) {
    user.value.loginMethod = firstAvailableLoginMethod.value;
  }
}

function onScopePathRowClick(source) {
  if (!source?.name) {
    return;
  }
  openScopePicker(source);
}

function scopePathDisplay(source) {
  const s = source?.scope;
  if (s !== undefined && s !== null && String(s).length > 0) {
    return s;
  }
  return "/";
}

function openScopePicker(source) {
  if (!source?.name) {
    return;
  }
  const selectionContextId = `user-scope-${Date.now()}-${Math.random().toString(36).slice(2, 11)}`;
  pendingScopeSelectionContextId.value = selectionContextId;
  pendingScopeSourceName.value = source.name;
  const initialPath =
    source.scope && typeof source.scope === "string" && source.scope.length > 0
      ? source.scope
      : "/";
  mutations.showPrompt({
    name: "pathPicker",
    props: {
      currentPath: initialPath,
      currentSource: source.name,
      hideDestinationSource: true,
      selectionContextId,
    },
  });
}

function onPathPickerCancelled(data) {
  if (!pendingScopeSelectionContextId.value || !data) {
    return;
  }
  if (data.selectionContextId !== pendingScopeSelectionContextId.value) {
    return;
  }
  pendingScopeSelectionContextId.value = null;
  pendingScopeSourceName.value = null;
}

function onPathSelectedFromPicker(data) {
  if (!pendingScopeSelectionContextId.value) {
    return;
  }
  if (!data || data.selectionContextId !== pendingScopeSelectionContextId.value) {
    return;
  }
  pendingScopeSelectionContextId.value = null;
  const sourceName = pendingScopeSourceName.value;
  pendingScopeSourceName.value = null;
  if (!sourceName || typeof data.path !== "string") {
    return;
  }
  const path = data.path;
  selectedSources.value = selectedSources.value.map((source) =>
    source.name === sourceName ? { ...source, scope: path } : source
  );
  emitUserUpdate();
  syncSessionState();
}

function setDefaultLoginMethod() {
  if (isGuestUser(user.value)) return;
  // Set loginMethod to first available method if not already set or if current value is invalid
  const validMethods = [];
  if (globalVars.passwordAvailable) validMethods.push("password");
  if (globalVars.oidcAvailable) validMethods.push("oidc");
  if (globalVars.proxyAvailable) validMethods.push("proxy");
  if (globalVars.ldapAvailable) validMethods.push("ldap");
  if (globalVars.jwtAvailable) validMethods.push("jwt");

  const isValidMethod = validMethods.includes(user.value.loginMethod);

  if (!user.value.loginMethod || user.value.loginMethod === null || !isValidMethod) {
    user.value.loginMethod = firstAvailableLoginMethod.value;
  }
}

async function addPasskey() {
  addingPasskey.value = true;
  try {
    await authApi.beginPasskeyRegistration();
    notify.showSuccessToast(t("profileSettings.passkeyAdded"));
    setTimeout(() => { window.location.reload(); }, 500);
  } catch (err) {
    if (authApi.isPasskeyActorPasswordCancelled(err)) {
      return;
    }
    notify.showError(err.message || t("profileSettings.passkeyAddFailed"));
  } finally {
    addingPasskey.value = false;
  }
}

async function deletePasskey(id) {
  try {
    await authApi.deletePasskeyCredential(id);
    notify.showSuccessToast(t("profileSettings.passkeyDeleted"));
    setTimeout(() => { window.location.reload(); }, 500);
  } catch (err) {
    if (authApi.isPasskeyActorPasswordCancelled(err)) {
      return;
    }
    notify.showError(err.message || t("profileSettings.passkeyDeleteFailed"));
  }
}

function formatDate(timestamp) {
  if (!timestamp) return "";
  const date = new Date(timestamp * 1000);
  return date.toLocaleDateString();
}

watch(stateUser, () => {
  user.value.otpEnabled = state.user.otpEnabled;
  emitUserUpdate();
});

watch(() => globalVars, () => {
  // Set loginMethod when globalVars becomes available
  if (isNew.value) {
    setDefaultLoginMethod();
  }
}, { immediate: true });

void (async () => {
  await mutations.syncEnforcedUserDefaults();
  await fetchData();
  await initializeForm();
  await loadGroups();
})();

onMounted(() => {
  eventBus.on("pathSelected", onPathSelectedFromPicker);
  eventBus.on("pathPickerCancelled", onPathPickerCancelled);
});

onBeforeUnmount(() => {
  eventBus.off("pathSelected", onPathSelectedFromPicker);
  eventBus.off("pathPickerCancelled", onPathPickerCancelled);
  if (sessionUnsubscribe.value) {
    sessionUnsubscribe.value();
    sessionUnsubscribe.value = null;
  }
  destroyUserEditSession();
});
</script>

<style scoped>
.user-edit-hub {
  margin-top: var(--space-4);
}

.group-note {
  opacity: 0.75;
  margin: var(--space-2) 0 0;
}

label + .form-flex-group {
  margin-top: var(--space-1);
}

.scope-blocks {
  display: flex;
  flex-direction: column;
  gap: var(--space-3);
  margin-top: var(--space-3);
}

.source-dropdown-select {
  width: 100%;
}

.scope-path-row {
  display: flex;
  flex-direction: column;
  gap: var(--space-1);
  margin-bottom: var(--space-3);
}

.scope-path-label {
  font-size: var(--text-sm);
  color: var(--textSecondary);
}

.scope-block :deep(.settings-group) {
  margin-top: var(--space-1);
}

.scope-block :deep(.settings-group-title) {
  padding: var(--space-2) var(--space-3);
  border: 1px solid var(--divider);
  border-radius: var(--radius-md);
  margin-top: -0.5em;
}

.scope-quota-block {
  margin-top: var(--space-4);
}

.scope-quota-fields {
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
  margin-top: var(--space-2);
}

.scope-path-display {
  width: 100%;
}

.passkey-list {
  margin-top: var(--space-1);
}
</style>
