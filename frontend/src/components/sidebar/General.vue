<template>
  <div class="card headline-card">
    <div v-if="isDataLoaded && shouldShowLogin" class="card-wrapper user-card" :class="{ 'extra-padding': !disableQuickToggles }">
      <div v-if="settingsAllowed" class="inner-card user-card__profile">
        <a href="/settings" class="person-button action button"
          @click.prevent="navigateTo('/settings')"
          @mouseenter="showTooltip($event, t('index.settingsHover'))" @mouseleave="hideTooltip">
          <i class="material-symbols person-button__icon">person</i>
          <span class="person-button__name">{{ user.username }}</span>
          <i aria-label="settings" class="material-symbols person-button__icon">settings</i>
        </a>
      </div>
      <div v-else-if="user.username === 'anonymous' && shouldShowLogin" @click="navigateToLogin"
        class="inner-card user-card__profile">
        <button type="button" class="person-button action button" aria-label="Login">
          <i class="material-symbols-outlined">login</i> {{ t("general.login") }}
        </button>
      </div>
      <div v-else-if="user.username !== 'anonymous'" class="inner-card user-card__profile">
        <button class="person-button action button" type="button">
          <i class="material-symbols person-button__icon">person</i>
          <span class="person-button__name">{{ user.username }}</span>
        </button>
      </div>

      <div class="inner-card" v-if="canLogout" @click="logout">
        <button type="button" aria-label="logout-button" class="logout-button action button"
          @mouseenter="showTooltip($event, t('general.logout'))" @mouseleave="hideTooltip">
          <i class="material-symbols">exit_to_app</i>
        </button>
      </div>
    </div>

    <div v-if="!disableQuickToggles" class="card-wrapper" @mouseleave="hideTooltip">
      <div class="quick-toggles" :class="{ 'extra-padding': hasCreateOptions || isAdvancedSearch }">
        <div class="clickable" :class="{ active: user?.singleClick }" @click="toggleClick"
          @mouseenter="showTooltip($event, t('index.toggleClick'))" @mouseleave="hideTooltip" v-if="!isInvalidShare">
          <i class="material-symbols">ads_click</i>
        </div>
        <div aria-label="Toggle Theme" v-if="darkModeTogglePossible" class="clickable"
          :class="{ active: isDarkMode }" @click="cycleDarkMode"
          @mouseenter="showTooltip($event, darkModeTooltip)" @mouseleave="hideTooltip">
          <i class="material-symbols">{{ darkModeIcon }}</i>
        </div>
        <div class="clickable" :class="{ active: isStickySidebar }" @click="toggleSticky"
          @mouseenter="showTooltip($event, t('index.toggleSticky'))" @mouseleave="hideTooltip" v-if="!isMobile">
          <i class="material-symbols">push_pin</i>
        </div>
      </div>
    </div>

    <!-- Sidebar file actions -->
    <transition v-if="shareInfo.shareType !== 'upload'" :css="false" @enter="collapseEnter" @leave="collapseLeave">
      <div v-if="showFileActions" class="card-wrapper">
        <button type="button" @click="openContextMenu" aria-label="File-Actions" data-testid="file-actions-button" class="action file-actions">
          <i class="material-symbols">add</i>
          {{ t("sidebar.fileActions") }}
        </button>
      </div>
    </transition>
    <!-- Hidden marker for tests to detect when file actions should be available -->
    <div v-if="isDataLoaded && isListingView && shareInfo.shareType !== 'upload'"
         data-testid="file-actions-ready"
         style="display: none;"
         :data-hidden="hideSidebarFileActions">
    </div>
  </div>

  <!-- Sidebar Links Component (replaces sources) -->
  <SidebarLinks />
</template>

<script setup vapor>
import { computed, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useI18n } from "@/i18n/index.ts";
import { logout as logoutUtil } from "@/utils/auth.js";
import { globalVars } from "@/utils/constants.ts";
import { state, getters, mutations } from "@/store/index.ts";
import {
  hideInteractiveTooltip,
  showHoverTooltip,
} from "@/utils/tooltipHelp.js";
import SidebarLinks from "./Links.vue";
import { url } from "@/utils/index.ts";
import { normalizeDarkMode } from "@/utils/theme.js";
import { collapseEnter, collapseLeave } from "@/utils/transitions.ts";

const { t } = useI18n();
const route = useRoute();
const router = useRouter();

// Check if data is loaded before showing user info
const isDataLoaded = computed(() => {
  if (getters.isShare()) {
    // For shares, wait for shareInfo to be loaded
    return state.shareInfo !== null && state.shareInfo !== undefined;
  }
  // For regular files, user should be loaded
  return state.user !== null && state.user !== undefined;
});

const hasCreateOptions = computed(() => {
  if (getters.isShare()) {
    return state.shareInfo?.allowCreate === true
  }
  const global = getters.globalPermissions();
  return getters.sourcePermissions().create || global.share || global.admin;
});

const shareInfo = computed(() => state.shareInfo);
const disableQuickToggles = computed(() => state.user?.disableQuickToggles);
const hideSidebarFileActions = computed(() => state.user?.hideSidebarFileActions || getters.isInvalidShare() || !hasCreateOptions.value);
const isAdvancedSearch = computed(() => getters.currentTool()?.component === "AdvancedSearch");

const showFileActions = computed(() => {
  // Advanced search offers the actions for the selected results (not create), so it doesn't depend on create permissions.
  if (isAdvancedSearch.value) {
    return !state.user?.hideSidebarFileActions && !getters.isShare();
  }
  return !hideSidebarFileActions.value && isListingView.value;
});

const settingsAllowed = computed(() => !state.user?.disableSettings);
const isStickySidebar = computed(() => getters.isStickySidebar());
const isMobile = computed(() => getters.isMobile());
const isInvalidShare = computed(() => getters.isInvalidShare());
const isListingView = computed(() => getters.currentView() === "listingView");
const user = computed(() => state.user || {username: 'anonymous'});
const canLogout = computed(() => !globalVars.noAuth && state.user?.username !== 'anonymous');
const darkModeTogglePossible = computed(() => state.shareInfo?.enforceDarkLightMode !== "dark" && state.shareInfo?.enforceDarkLightMode !== "light");
const isDarkMode = computed(() => getters.isDarkMode());

const darkModeIcon = computed(() => {
  const icons = { auto: "routine", light: "light_mode", dark: "dark_mode" };
  return icons[normalizeDarkMode(state.user?.darkMode)];
});

const darkModeTooltip = computed(() => {
  const labels = {
    auto: t("profileSettings.darkModeSystem"),
    light: t("profileSettings.darkModeLight"),
    dark: t("profileSettings.darkModeDark"),
  };
  const mode = labels[normalizeDarkMode(state.user?.darkMode)];
  return `${t("index.toggleDark")} — ${mode}`;
});

const shouldShowLogin = computed(() => {
  if (getters.isShare()) {
    // Don't show login until shareInfo is fully loaded
    if (state.shareInfo?.disableLoginOption) {
      return false;
    }
  }
  return true;
});

function openContextMenu() {
  // In advanced search the menu acts on the current selection of results, so keep it.
  if (isAdvancedSearch.value) {
    mutations.showPrompt({ name: "ContextMenu", props: { showCentered: true } });
    return;
  }
  // Listing: keep the caller's selection — `createOnly` already makes the menu
  // act on nothing but create options (Kurami32: wiping it lost the selection
  // on mobile when using the actions menu).
  mutations.showPrompt({
    name: "ContextMenu",
    props: {
      showCentered: true,
      createOnly: true,
    },
  });
}

function toggleClick() {
  void mutations.updateCurrentUser({ singleClick: !state.user.singleClick });
}

function cycleDarkMode() {
  mutations.cycleDarkMode();
}

function toggleSticky() {
  // keep sidebar open if disabling sticky sidebar
  if (!state.showSidebar && state.user.stickySidebar) {
    mutations.toggleSidebar();
  }
  void mutations.updateCurrentUser({ stickySidebar: !state.user.stickySidebar });
}

function navigateTo(path) {
  mutations.setPreviousHistoryItem({
    name: state.req.name,
    source: state.req.source,
    path: state.req.path,
    isShare: getters.isShare()
  });
  router.push({ path });
  mutations.closeTopPrompt();
}

function navigateToLogin() {
  router.push({ path: "/login", query: { redirect: route.path } });
}

// Logout the user
async function logout() {
  const isShare = getters.isShare();
  let sharePath;

  if (isShare && state.shareInfo?.hash) {
    const shareBase = `${globalVars.baseURL}public/share/${state.shareInfo.hash}`;
    const subPath = state.req?.path && state.req.path !== '/'
      ? url.removeLeadingSlash(state.req.path)
      : '';
    sharePath = subPath ? `${shareBase}/${url.encodedPath(subPath)}` : shareBase;
  }
  await logoutUtil(sharePath);
}

function showTooltip(event, text) {
  if (text) {
    showHoverTooltip(text, event);
  }
}

function hideTooltip() {
  hideInteractiveTooltip();
}

watch(() => state.route, () => {
  if (!getters.isLoggedIn()) {
    return;
  }
  if (!isStickySidebar.value && !state.shareInfo?.singleFileShare) {
    mutations.closeSidebar();
  }
});
</script>

<style>

.user-card {
  flex-direction: row !important;
  justify-content: space-between !important;
  align-items: center;
  width: 100%;
  color: var(--textPrimary);
}

.user-card > .user-card__profile {
  flex: 1 1 0;
  min-width: 0;
}

.quick-toggles {
  display: flex;
  justify-content: space-evenly;
  width: 100%;
  color: var(--textPrimary);
}

.quick-toggles button {
  border-radius: var(--radius-full);
  cursor: pointer;
  flex: none;
}

.sources {
  display: flex;
  justify-content: center;
  align-items: center;
  flex-direction: column;
  padding: var(--space-4);
}

.inner-card {
  display: flex;
  align-items: center;
  padding: 0 !important;
}

.sources .inner-card {
  display: flex;
  justify-content: center;
  align-items: center;
  flex-direction: column;
  width: 100%;
}

.quick-toggles div {
  border-radius: var(--radius-full);
  background-color: var(--surfaceSecondary);
  transform: translateZ(0);
}

.file-actions i {
  padding: 0 !important;
}

.quick-toggles div i {
  font-size: var(--symbol-xl);
  padding: var(--space-1);
  border-radius: var(--radius-full);
  cursor: pointer;
}

button.action {
  border-radius: var(--radius-control);
}

.quick-toggles .active {
  background-color: var(--primaryColor) !important;
  border-radius: var(--radius-full);
  color: var(--onPrimary);
}

.card-wrapper {
  display: flex !important;
  flex-direction: column;
  justify-content: center;
  align-items: center;
  padding: 0 !important;
  border-radius: var(--radius-md);
}

.headline-card {
  padding: var(--space-4);
}

/* Icon spacing comes from .action i — these buttons stay zero-padded */
.person-button,
.logout-button {
  --button-padding-x: 0;
  --button-padding-y: 0;
}

.person-button {
  min-width: 0;
  width: 100%;
  box-sizing: border-box;
  display: flex;
  padding-right: 0;
  justify-content: flex-start;
  align-items: center;
  gap: var(--space-1);
}

.person-button__icon {
  flex-shrink: 0;
}

.person-button__name {
  min-width: 0;
  flex: 1 1 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.file-actions {
  padding: var(--space-1) !important;
  margin-top: var(--space-2) !important;
  display: flex !important;
  align-items: center;
  justify-content: center;
}

.extra-padding {
  padding-bottom: var(--space-2) !important;
}
</style>
