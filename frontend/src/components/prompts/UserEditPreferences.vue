<template>
  <div class="card-content user-edit-preferences-prompt">
    <UserDefaultsAccountSection
      v-if="session"
      :enforceable="false"
      :start-collapsed="false"
      :account="editAccount"
      :enforced="enforcedAccount"
      :enforced-permissions="enforcedAccountPermissions"
      :show-require-password-change="session.user?.loginMethod === 'password'"
      respect-enforced-policy
      @account-change="({ field, value }) => onEditAccountChange(field, value)"
    />
    <UserProfilePreferences
      v-if="session"
      v-model="profileSections"
      :enforced="enforcedPreferences"
      :default-expanded-section="null"
      respect-enforced-policy
      :show-thumbnail-master="false"
      @changed="onPreferenceChange"
    />
  </div>
  <DialogActions no-cancel :confirm-label="t('general.close')" @confirm="closeTopPrompt" />
</template>

<script setup vapor>
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { mutations, state } from "@/store/index.ts";
import UserDefaultsAccountSection from "@/components/settings/UserDefaultsAccountSection.vue";
import UserProfilePreferences from "@/components/settings/UserProfilePreferences.vue";
import {
  getUserEditSession,
  subscribeUserEditSession,
  updateUserEditSession,
  cloneUserEditSessionValue,
  setAccountField,
} from "@/utils/userEditSession.js";
import {
  sectionsFromFlatUser,
  applySectionsToFlatUser,
} from "@/utils/userProfileSections.js";
import DialogActions from "@/components/DialogActions.vue";

const { t } = useI18n();

const session = ref(null);
const sessionUnsubscribe = ref(null);
const editAccount = ref({
  lockPassword: false,
  requirePasswordChange: false,
  disableSettings: false,
  disableUpdateNotifications: false,
  showAdvancedProfile: false,
  permissions: {
    admin: false,
    share: false,
    api: false,
    realtime: false,
  },
});

const profileSections = computed({
  get: () => {
    return sectionsFromFlatUser(session.value?.profileUser || {});
  },
  set: (sections) => {
    const profileUser = cloneUserEditSessionValue(session.value?.profileUser || {});
    applySectionsToFlatUser(profileUser, sections);
    updateUserEditSession({ profileUser });
  },
});

const enforcedPreferences = computed(() => state.enforcedUserDefaults || {});
const enforcedAccount = computed(() => enforcedPreferences.value.account || {});
const enforcedAccountPermissions = computed(() => enforcedAccount.value.permissions || {});

function syncEditAccountForm() {
  const user = session.value?.user || {};
  const permissions = user.permissions || {};
  editAccount.value.lockPassword = !!user.lockPassword;
  editAccount.value.requirePasswordChange = !!user.requirePasswordChange;
  editAccount.value.disableSettings = !!user.disableSettings;
  editAccount.value.disableUpdateNotifications = !!user.disableUpdateNotifications;
  editAccount.value.showAdvancedProfile = !!user.showAdvancedProfile;
  editAccount.value.permissions = {
    admin: !!permissions.admin,
    share: !!permissions.share,
    api: !!permissions.api,
    realtime: !!permissions.realtime,
  };
}

function persistAccountEdits() {
  if (!session.value?.user) {
    return;
  }
  const user = {
    ...session.value.user,
    lockPassword: editAccount.value.lockPassword,
    requirePasswordChange: editAccount.value.requirePasswordChange,
    disableSettings: editAccount.value.disableSettings,
    disableUpdateNotifications: editAccount.value.disableUpdateNotifications,
    showAdvancedProfile: editAccount.value.showAdvancedProfile,
    permissions: {
      ...(session.value.user.permissions || {}),
      ...editAccount.value.permissions,
    },
  };
  const profileUser = cloneUserEditSessionValue(session.value.profileUser || {});
  const sections = sectionsFromFlatUser(profileUser);
  sections.account = {
    ...(sections.account || {}),
    lockPassword: editAccount.value.lockPassword,
    requirePasswordChange: editAccount.value.requirePasswordChange,
    disableSettings: editAccount.value.disableSettings,
    disableUpdateNotifications: editAccount.value.disableUpdateNotifications,
    showAdvancedProfile: editAccount.value.showAdvancedProfile,
    permissions: { ...editAccount.value.permissions },
  };
  applySectionsToFlatUser(profileUser, sections);
  updateUserEditSession({ user, profileUser });
}

function onEditAccountChange(field, value) {
  setAccountField(editAccount.value, field, value);
  persistAccountEdits();
}

function onPreferenceChange() {
  // profileSections setter persists changes
}

function closeTopPrompt() {
  mutations.closeTopPrompt();
}

onMounted(() => {
  session.value = getUserEditSession();
  syncEditAccountForm();
  sessionUnsubscribe.value = subscribeUserEditSession((localSession) => {
    session.value = localSession;
    syncEditAccountForm();
  });
});

onBeforeUnmount(() => {
  if (sessionUnsubscribe.value) {
    sessionUnsubscribe.value();
    sessionUnsubscribe.value = null;
  }
});
</script>
