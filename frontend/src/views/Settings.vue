<template>
  <div class="dashboard">
    <div class="settings-views">
      <!-- Phones have no sidebar here: the list of pages is the first screen -->
      <SettingsNav v-if="!activePage" />
      <div v-else :id="activePage.id" :key="activePage.id">
        <div class="settings-page-title">
          <span class="settings-page-scope">{{ activeGroup.label }}</span>
          <h2>{{ activePage.label() }}</h2>
        </div>
        <component :is="activePage.component" />
      </div>
    </div>
    <div v-if="loading">
      <h2 class="message delayed">
        <LoadingSpinner size="medium" />
        <span>{{ $t("general.loading", { suffix: "..." }) }}</span>
      </h2>
    </div>
  </div>
</template>

<script>
import { state, getters, mutations } from "@/store/index.ts";
import { settingsGroups } from "@/utils/settingsPages.ts";
import SettingsNav from "@/components/settings/SettingsNav.vue";
import ProfileSettings from "@/views/settings/Profile.vue";
import AccountSettings from "@/views/settings/Account.vue";
import DefaultsSettings from "@/views/settings/Defaults.vue";
import SharesSettings from "@/views/settings/Shares.vue";
import UserManagement from "@/views/settings/Users.vue";
import AccessSettings from "@/views/settings/Access.vue";
import GroupsSettings from "@/views/settings/Groups.vue";
import FileLoading from "@/views/settings/FileLoading.vue";
import ApiKeys from "@/views/settings/Api.vue";
import SystemAdmin from "@/views/settings/SystemAdmin.vue";
import MediaSettings from "@/views/settings/Media.vue";
import NotificationsSettings from "@/views/settings/Notifications.vue";
import LoadingSpinner from "@/components/LoadingSpinner.vue";

export default {
  name: "settings",
  components: {
    SettingsNav,
    UserManagement,
    ProfileSettings,
    AccountSettings,
    DefaultsSettings,
    SharesSettings,
    ApiKeys,
    AccessSettings,
    GroupsSettings,
    FileLoading,
    SystemAdmin,
    MediaSettings,
    NotificationsSettings,
    LoadingSpinner,
  },
  computed: {
    loading: () => getters.isLoading(),
    isMobile: () => getters.isMobile(),
    groups: () => settingsGroups(state.user),
    activeGroup() {
      return this.groups.find((group) => group.pages.some((page) => page.id === state.activeSettingsView));
    },
    activePage() {
      return this.activeGroup?.pages.find((page) => page.id === state.activeSettingsView);
    },
  },
  watch: {
    "$route.hash"() {
      this.openPageFromHash();
    },
    isMobile() {
      this.openPageFromHash();
    },
  },
  created() {
    this.openPageFromHash();
  },
  mounted() {
    mutations.closeHovers();
    mutations.setSearch(false);
    mutations.closeSidebar();
    window.addEventListener("hashchange", this.openPageFromHash);
  },
  beforeUnmount() {
    window.removeEventListener("hashchange", this.openPageFromHash);
  },
  methods: {
    openPageFromHash() {
      const pages = this.groups.flatMap((group) => group.pages);
      const fromUserLink = getters.routePath().startsWith("/settings/users/") ? "users-main" : "";
      const wanted = window.location.hash.replace("#", "") || fromUserLink;
      if (pages.some((page) => page.id === wanted)) {
        mutations.setActiveSettingsView(wanted);
        return;
      }
      mutations.setActiveSettingsView(this.isMobile ? "" : pages[0].id);
    },
  },
};
</script>

<style>

.dashboard {
  display: flex;
  flex-direction: column;
  height: 100%;
  align-items: center;
  padding-bottom: 0.5em;
}

.settings-views {
  max-width: 1000px;
  width: 100%;
}

.settings-views .card-title {
  color: var(--textPrimary);
}

.settings-views .card {
  border: var(--borderWidth) solid var(--divider);
  opacity: 1;
}

.settings-page-title {
  padding: 1.25em 1.25em 0.25em;
  color: var(--textPrimary);
}

.settings-page-title h2 {
  margin: 0.1em 0 0;
  font-weight: 500;
}

.settings-page-scope {
  color: var(--textSecondary);
  font-size: 0.85em;
}

.settings-items > .settings-subtitle,
.settings-views .settings-items > h3 {
  margin: 1.25em 0 0.25em;
  padding: 0 1em;
  color: var(--textSecondary);
  font-size: 0.9em;
  font-weight: 600;
  text-align: start;
}

/* Fields with their own label line up with the switches */
.settings-views .preference-field-block {
  padding: 0.5em 1em;
}

.settings-views .preference-field-block h4 {
  margin: 0 0 0.5em;
  font-weight: 400;
}

.settings-views .preference-field-block .settings-items > .item {
  margin-inline: -1em;
  width: auto;
}
</style>
