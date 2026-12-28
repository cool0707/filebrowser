<template>
  <div class="card-content">
    <form>
      <div class="card-content">
        <UserProfilePreferences
          v-model="profileSections"
          :enforced="enforcedPreferences"
          :section-key="sectionKey"
          show-thumbnail-master
          @changed="onPreferenceChange"
          @theme-color="onThemeColor"
        />
      </div>
    </form>
    <br />
  </div>
</template>

<script>
import { notify } from "@/notify/index.ts";
import { mutations, state } from "@/store/index.ts";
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

export default {
  name: "profileSettings",
  components: {
    UserProfilePreferences,
  },
  data() {
    return {
      localuser: {
        preview: {},
        permissions: {},
        showToolsInSidebar: true,
        themeColor: "",
        customTheme: "",
      },
    };
  },
  computed: {
    user() {
      return state.user;
    },
    sectionKey() {
      return state.activeSettingsView.replace("profile-", "");
    },
    profileSections: {
      get() {
        return sectionsFromFlatUser(this.localuser);
      },
      set(sections) {
        applySectionsToFlatUser(this.localuser, sections);
      },
    },
    enforcedPreferences() {
      return state.enforcedUserDefaults || {};
    },
  },
  watch: {
    user: {
      deep: true,
      handler(newUser) {
        this.localuser = cloneUser(newUser);
      },
    },
  },
  mounted() {
    this.localuser = cloneUser(state.user);
    void mutations.syncEnforcedUserDefaults();
    if (typeof this.localuser.showToolsInSidebar !== "boolean") {
      this.localuser.showToolsInSidebar = true;
    }
  },
  methods: {
    onThemeColor(color) {
      if (color !== "") {
        document.documentElement.style.setProperty("--primaryColor", color);
      }
    },
    onPreferenceChange() {
      void this.updateSettings();
    },
    async updateSettings(event) {
      if (typeof event?.preventDefault === "function") {
        event.preventDefault();
      }
      if (this.localuser.themeColor !== "") {
        document.documentElement.style.setProperty(
          "--primaryColor",
          this.localuser.themeColor
        );
      }
      try {
        const themeChanged = state.user.customTheme !== this.localuser.customTheme;
        await mutations.updateCurrentUser(this.localuser);
        this.localuser = cloneUser(state.user);
        notify.showSuccessToast(this.$t("settings.settingsUpdated"));
        if (themeChanged) {
          setTimeout(() => {
            window.location.reload();
          }, 1000);
        }
      } catch (e) {
        this.localuser = cloneUser(state.user);
        if (state.user.preview) {
          this.localuser.preview = { ...state.user.preview };
        }
        notify.showError(e?.message || e);
      }
    },
  },
};
</script>

<style scoped>
.card-content :deep(.settings-group) {
  margin-bottom: -0.35em;
}

.settings-group {
  padding-top: var(--space-2);
}
</style>
