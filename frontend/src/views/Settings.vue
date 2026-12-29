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
        <component :is="pages[activePage.component]" />
      </div>
    </div>
    <div v-if="loading">
      <StatusMessage loading />
    </div>
  </div>
</template>

<script setup vapor>
import { computed, onBeforeUnmount, onMounted, watch } from "vue";
import { useRoute } from "vue-router";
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
import LogsSettings from "@/views/settings/Logs.vue";
import NotificationsSettings from "@/views/settings/Notifications.vue";
import StatusMessage from "@/components/StatusMessage.vue";

/** The pages by the name settingsPages.ts gives them */
const pages = {
  ProfileSettings,
  AccountSettings,
  DefaultsSettings,
  SharesSettings,
  UserManagement,
  AccessSettings,
  GroupsSettings,
  FileLoading,
  ApiKeys,
  SystemAdmin,
  MediaSettings,
  LogsSettings,
  NotificationsSettings,
};

const route = useRoute();

const loading = computed(() => getters.isLoading());
const isMobile = computed(() => getters.isMobile());
const groups = computed(() => settingsGroups(state.user));
const activeGroup = computed(() => groups.value.find((group) => group.pages.some((page) => page.id === state.activeSettingsView)));
const activePage = computed(() => activeGroup.value?.pages.find((page) => page.id === state.activeSettingsView));

function openPageFromHash() {
  const pages = groups.value.flatMap((group) => group.pages);
  const fromUserLink = getters.routePath().startsWith("/settings/users/") ? "users-main" : "";
  const wanted = window.location.hash.replace("#", "") || fromUserLink;
  if (pages.some((page) => page.id === wanted)) {
    mutations.setActiveSettingsView(wanted);
    return;
  }
  mutations.setActiveSettingsView(isMobile.value ? "" : pages[0].id);
}

watch(() => route.hash, () => {
  openPageFromHash();
});

watch(isMobile, () => {
  openPageFromHash();
});

openPageFromHash();

onMounted(() => {
  mutations.closeHovers();
  mutations.setSearch(false);
  mutations.closeSidebar();
  window.addEventListener("hashchange", openPageFromHash);
});

onBeforeUnmount(() => {
  window.removeEventListener("hashchange", openPageFromHash);
});
</script>

<style>

.dashboard {
  display: flex;
  flex-direction: column;
  height: 100%;
  align-items: center;
  padding-bottom: var(--space-2);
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
  padding: var(--space-4) var(--space-4) var(--space-1);
  color: var(--textPrimary);
}

.settings-page-title h2 {
  margin: var(--space-half) 0 0;
  font-weight: var(--weight-bold);
}

.settings-page-scope {
  color: var(--textSecondary);
  font-size: var(--text-sm);
}

.settings-items > .settings-subtitle,
.settings-views .settings-items > h3 {
  margin: var(--space-4) 0 var(--space-1);
  padding: 0 var(--space-4);
  color: var(--textSecondary);
  font-size: var(--text-sm);
  font-weight: var(--weight-bold);
  text-align: start;
}

/* Fields with their own label line up with the switches */
.settings-views .preference-field-block {
  padding: var(--space-2) var(--space-4);
}

.settings-views .preference-field-block h4 {
  margin: 0 0 var(--space-2);
  font-weight: var(--weight-normal);
}

.settings-views .preference-field-block .settings-items > .item {
  margin-inline: -1em;
  width: auto;
}

/* Everything on a settings page starts and ends at the same edges. */

.settings-views .card-content .settings-content {
  padding-inline: 0;
}

.settings-views .card-content > .small {
  padding-inline: var(--space-4);
}
</style>
