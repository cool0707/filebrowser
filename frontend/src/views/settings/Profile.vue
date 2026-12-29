<template>
  <div class="card-content">
    <form>
      <div class="card-content">
        <UserProfilePreferences
          v-model="profileSections"
          :enforced="enforcedPreferences"
          :section-key="sectionKey"
          show-thumbnail-master
          :browser-only="isGuestUser(user)"
          @changed="onPreferenceChange"
          @theme-color="onThemeColor"
        />
      </div>
    </form>
    <br />
  </div>
</template>

<script setup vapor>
import { computed, onMounted, ref, watch } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { notify } from "@/notify/index.ts";
import { mutations, state } from "@/store/index.ts";
import { isGuestUser } from "@/utils/guestSettings.ts";
import UserProfilePreferences from "@/components/settings/UserProfilePreferences.vue";
import {
  sectionsFromFlatUser,
  applySectionsToFlatUser,
} from "@/utils/userProfileSections.js";

function cloneUser(user) {
  return JSON.parse(
    JSON.stringify(user ?? { preview: {}, permissions: {} })
  );
}

const { t } = useI18n();

const localuser = ref({
  preview: {},
  permissions: {},
  showToolsInSidebar: true,
  themeColor: "",
  customTheme: "",
});

const user = computed(() => state.user);
const sectionKey = computed(() => state.activeSettingsView.replace("profile-", ""));

const profileSections = computed({
  get: () => {
    return sectionsFromFlatUser(localuser.value);
  },
  set: (sections) => {
    applySectionsToFlatUser(localuser.value, sections);
  },
});

const enforcedPreferences = computed(() => state.enforcedUserDefaults || {});

function onThemeColor(color) {
  if (color !== "") {
    document.documentElement.style.setProperty("--primaryColor", color);
  }
}

function onPreferenceChange() {
  void updateSettings();
}

async function updateSettings(event) {
  if (typeof event?.preventDefault === "function") {
    event.preventDefault();
  }
  if (localuser.value.themeColor !== "") {
    document.documentElement.style.setProperty(
      "--primaryColor",
      localuser.value.themeColor
    );
  }
  try {
    const themeChanged = state.user.customTheme !== localuser.value.customTheme;
    await mutations.updateCurrentUser(localuser.value);
    localuser.value = cloneUser(state.user);
    notify.showSuccessToast(t("settings.settingsUpdated"));
    if (themeChanged) {
      setTimeout(() => {
        window.location.reload();
      }, 1000);
    }
  } catch (e) {
    localuser.value = cloneUser(state.user);
    if (state.user.preview) {
      localuser.value.preview = { ...state.user.preview };
    }
    notify.showError(e?.message || e);
  }
}

watch(user, (newUser) => {
  localuser.value = cloneUser(newUser);
}, { deep: true });

onMounted(() => {
  localuser.value = cloneUser(state.user);
  void mutations.syncEnforcedUserDefaults();
  if (typeof localuser.value.showToolsInSidebar !== "boolean") {
    localuser.value.showToolsInSidebar = true;
  }
});
</script>

<style scoped>
.card-content :deep(.settings-group) {
  margin-bottom: -0.35em;
}

.settings-group {
  padding-top: var(--space-2);
}
</style>
