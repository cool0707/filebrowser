<template>
  <transition v-if="shareInfo.shareType !== 'upload'" :css="false" @enter="collapseEnter" @leave="collapseLeave">
    <div v-if="showFileActions && !hasCreateMenu" class="sidebar-create">
      <button
        type="button"
        class="button button--outline sidebar-create__button"
        data-testid="file-actions-button"
        @click="openContextMenu"
      >
        <i class="material-symbols">{{ isAdvancedSearch ? "more_vert" : "add" }}</i>
        {{ isAdvancedSearch ? t("sidebar.fileActions") : t("general.new") }}
      </button>
    </div>
  </transition>
  <!-- Hidden marker for tests to detect when file actions should be available -->
  <div
    v-if="isDataLoaded && isListingView && shareInfo.shareType !== 'upload'"
    data-testid="file-actions-ready"
    style="display: none;"
    :data-hidden="hideSidebarFileActions"
  ></div>

  <div class="sidebar-content">
    <SidebarLinks />
    <hr v-if="settingsAllowed || hasHelp" class="sidebar-separator" />
    <a v-if="settingsAllowed" class="sidebar-item" :href="settingsHref" @click.prevent="openSettings">
      <i aria-hidden="true" class="material-symbols-outlined sidebar-item__icon">settings</i>
      <span class="sidebar-item__label">{{ t("general.settings") }}</span>
    </a>
    <a v-if="hasHelp" class="sidebar-item" href="#help" @click.prevent="mutations.showPrompt('help')">
      <i aria-hidden="true" class="material-symbols-outlined sidebar-item__icon">help</i>
      <span class="sidebar-item__label">{{ t("general.help") }}</span>
    </a>
    <SidebarStorage />
    <div class="credits">
      <span v-for="item in externalLinks" :key="item.title">
        <a :href="item.url" target="_blank" :title="item.title">{{
          item.text
        }}</a>
      </span>
      <span v-if="name !== ''">
        <h4 style="margin: 0">{{ name }}</h4>
      </span>
    </div>
  </div>
</template>

<script setup vapor>
import { computed, watch } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { globalVars } from "@/utils/constants.ts";
import { openSettings } from "@/utils/openSettings.ts";
import { state, getters, mutations } from "@/store/index.ts";
import SidebarLinks from "./Links.vue";
import SidebarStorage from "./Storage.vue";
import { collapseEnter, collapseLeave } from "@/utils/transitions.ts";

const { t } = useI18n();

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
const hideSidebarFileActions = computed(() => state.user?.hideSidebarFileActions || getters.isInvalidShare() || !hasCreateOptions.value);
const isAdvancedSearch = computed(() => getters.currentTool()?.component === "AdvancedSearch");

const showFileActions = computed(() => {
  // Advanced search offers the actions for the selected results (not create), so it doesn't depend on create permissions.
  if (isAdvancedSearch.value) {
    return !state.user?.hideSidebarFileActions && !getters.isShare();
  }
  return !hideSidebarFileActions.value && isListingView.value;
});

// Phones have the round button of CreateMenu.vue instead
const hasCreateMenu = computed(() => getters.isMobile() && !isAdvancedSearch.value && !!getters.sourcePermissions().create);

const settingsAllowed = computed(() => !!state.user && state.user.username !== "anonymous" && !state.user.disableSettings);
const settingsHref = computed(() => `${globalVars.baseURL || "/"}settings`);
const hasHelp = computed(() => (globalVars.externalLinks ?? []).some((item) => item.url === "help prompt"));
// The help is a row of the sidebar
const externalLinks = computed(() => (globalVars.externalLinks ?? []).filter((item) => item.url !== "help prompt"));
const name = computed(() => globalVars.name);
const isListingView = computed(() => getters.currentView() === "listingView");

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

watch(() => state.route, () => {
  if (!getters.isLoggedIn()) {
    return;
  }
  if (!getters.isStickySidebar() && !state.shareInfo?.singleFileShare) {
    mutations.closeSidebar();
  }
});
</script>

<style>
#sidebar {
  /* Where the symbols of the rows start; the arrow of a folder tree fits before it */
  --sidebar-item-indent: 2rem;
}

.sidebar-create {
  flex-shrink: 0;
  padding-bottom: var(--space-4);
}

.sidebar-create .sidebar-create__button {
  --button-width: fit-content;
  --button-min-height: 3.25rem;
  --button-padding-x: var(--space-6);
  gap: var(--space-2);
  border-radius: var(--radius-full);
}

.sidebar-create__button i {
  /* The symbol has empty space around it: without this the left side looks wider than the right */
  margin-left: calc(-1 * var(--space-1));
  font-size: var(--symbol-lg);
}

.sidebar-content {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-height: 0;
  overflow: hidden auto;
  overscroll-behavior: contain;
}

.sidebar-content > * {
  flex-shrink: 0;
}

.sidebar-item {
  display: flex;
  align-items: center;
  gap: var(--space-3);
  box-sizing: border-box;
  width: 100%;
  min-height: 2.25rem;
  padding: var(--space-1) var(--space-4) var(--space-1) var(--sidebar-item-indent);
  border-radius: var(--radius-full);
  color: var(--textPrimary);
  font-size: var(--text-sm);
  text-decoration: none;
  cursor: pointer;
}

.sidebar-item.active {
  background: var(--selectedBackground);
}

.sidebar-item--plain {
  cursor: default;
}

.sidebar-item__icon {
  flex-shrink: 0;
  font-size: var(--symbol-md);
}

.sidebar-item__label {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.credits {
  margin-top: auto;
  font-size: var(--text-sm);
  color: var(--textSecondary);
  padding: var(--space-4);
}

.credits > span {
  display: block;
  margin-top: var(--space-2);
  margin-left: 0;
}

.sidebar-separator {
  width: auto;
  margin: var(--space-3) var(--space-4);
  border: none;
  border-top: var(--borderWidth) solid var(--divider);
}

@media (hover: hover) {
  .sidebar-item:hover:not(.active, .sidebar-item--plain) {
    background: var(--hoverOverlay);
  }
}

@media (width <= 768px) {
  .sidebar-item {
    min-height: 3rem;
    gap: var(--space-4);
    font-size: var(--text-base);
  }

  .sidebar-item__icon {
    font-size: var(--symbol-lg);
  }
}
</style>
