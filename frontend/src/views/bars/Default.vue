<template>
  <header v-if="!isOnlyOffice" :class="['flexbar']" :inert="overlayShown || selectionMode">
    <Action
      v-if="!disableNavButtons"
      class="nav-toggle-button button"
      icon="close_back"
      :label="t('general.close')"
      :disabled="isDisabledMultiAction"
      @action="multiAction"
    />
    <FolderTitle v-if="showFolderTitle" />
    <!-- Stays in its place while the search is open, which is drawn on top of it -->
    <div class="search-bar-container"
         :class="{ 'beside-sidebar': besideSidebar, 'search-open': isSearchActive }"
         v-else-if="showSearch" @click="openSearch" >
      <i class="material-symbols">search</i>
      <input
        type="text"
        id="search-bar-input"
        :placeholder="t('general.search', { suffix: '...' })"
        readonly
      />
    </div>
    <title v-if="!showSearch && !showFolderTitle" class="topTitle">{{ getTopTitle }}</title>
    <Action
      v-if="showFolderTitle && showSearch"
      class="search-button button"
      icon="search"
      :label="t('general.search', { suffix: '' })"
      @action="openSearch"
    />
    <div class="header-end">
      <!-- Folders have it in the shelf, above the list -->
      <ViewSwitch v-if="isAdvancedSearchRoute && !disableNavButtons" />
      <Action
        v-else-if="showOverflowButton"
        class="overflow-menu-button button"
        :icon="iconName"
        :disabled="noItems || isSidebarFloating"
        @click="toggleOverflow"
      />
      <UserMenu />
    </div>
  </header>
</template>

<script setup vapor>
import { computed } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { router } from "@/router/index.ts";
import { getters, state, mutations } from "@/store/index.ts";
import Action from "@/components/Action.vue";
import FolderTitle from "@/components/files/FolderTitle.vue";
import ViewSwitch from "@/components/files/ViewSwitch.vue";
import UserMenu from "@/components/UserMenu.vue";
import { archiveUpQuery } from "@/utils/archiveTree.ts";
import { url } from "@/utils/index.ts";

const { t } = useI18n();

const getTopTitle = computed(() => {
  if (getters.isSettings()) {
    return t("general.settings");
  }
  if (getters.isShare()) {
    if (state.req?.type === "directory" || state.shareInfo?.shareType === "upload") {
      return state.shareInfo?.title;
    }
    return state.req.name;
  }
  const currentTool = getters.currentTool();
  if (currentTool) {
    return currentTool.name;
  }
  return state.req.name;
});

const disableNavButtons = computed(() => getters.navButtonsHidden());

const isOnlyOffice = computed(() => ["onlyOfficeEditor", "wopiEditor"].includes(getters.currentView()));
const isListingView = computed(() => getters.isFolderView());
const isAdvancedSearchRoute = computed(() => (state.route?.path || "") === "/tools/advancedSearch");

// While a folder loads the view is not known yet, the button would only flash up
const showOverflowButton = computed(() => disableNavButtons.value || !(isListingView.value || getters.currentView() === "loading"));

const iconName = computed(() => getters.currentPromptName() === "OverflowMenu"
  ? "keyboard_arrow_up"
  : "more_vert");

const isSidebarFloating = computed(() => getters.isSidebarVisible() && !getters.isStickySidebar());
const noItems = computed(() => !state.contextMenuHasItems && !getters.isPreviewView());

/** On phones the folder name takes the place of the search box, which becomes an icon */
const showFolderTitle = computed(() => getters.isMobile() && (isListingView.value || getters.currentView() === "archiveViewer") && state.shareInfo?.shareType !== "upload");

const showSearch = computed(() => getters.isLoggedIn() && isListingView.value && !getters.isShare());
const besideSidebar = computed(() => getters.isSidebarVisible() && getters.isStickySidebar());
const isSearchActive = computed(() => state.isSearchActive);
const overlayShown = computed(() => state.isSearchActive || getters.currentPromptName() !== "");
const selectionMode = computed(() => getters.isSelectionMode());

const isDisabledMultiAction = computed(() => {
  const regularDisabled = getters.isStickySidebar() && getters.multibuttonState() === "menu";
  const shareDisabled = state.shareInfo?.disableSidebar && getters.multibuttonState() === "menu";
  return regularDisabled || shareDisabled;
});

function openSearch() {
  if (!state.isSearchActive) {
    mutations.closeHovers();
    mutations.closeSidebar();
    mutations.resetSelected();
    mutations.setSearch(true);
    setTimeout(() => {
      document.querySelector("#search-input").focus();
    }, 100);
  }
}

function toggleOverflow() {
  if (getters.currentPromptName() === "OverflowMenu") {
    mutations.closeHovers();
  } else {
    mutations.showPrompt({ name: "OverflowMenu" });
  }
}

function multiAction() {
  const cv = getters.currentView();

  // Check for unsaved editor changes before navigation
  if (cv === "editor" && state.editor.dirty) {
    showSaveBeforeExitPrompt(() => performNavigation(cv));
    return;
  }

  performNavigation(cv);
}

function performNavigation(cv) {
  if (isListingView.value || ( getters.isShare() && getters.multibuttonState() !== "close") || cv === "tools") {
    mutations.toggleSidebar();
  } else if (cv === "settings" && getters.isMobile() && state.activeSettingsView) {
    // From a page to the list of pages
    if (window.history.state?.back === "/settings") router.back();
    else void router.replace({ path: "/settings" });
  } else {
    mutations.closeHovers();
    if (cv === "settings") {
      const prev = state.previousHistoryItem;
      mutations.setPreviousHistoryItem(null);
      // Home has no source
      if (prev?.name && (prev.source || prev.isShare)) {
        url.goToItem(prev.source, prev.path, prev, false, prev.isShare);
        return;
      }
      if (state.shareInfo?.hash && state.req?.source === state.shareInfo.hash) {
        url.goToItem(state.shareInfo.hash, state.req.path, {}, false, true);
        return;
      }
      // otherwise navigate to files
      void router.push({ path: "/files" });
      return;
    }
    if (getters.isPreviewView()) {
      // Inside an archive go up one folder at a time, like in a real folder
      const up = cv === "archiveViewer" ? archiveUpQuery(state.route.query) : null;
      if (up) {
        void router.push({ path: state.route.path, query: up });
        return;
      }
      const prev = state.previousHistoryItem;
      // Consume the remembered item: leaving it set would send the next
      // close back to this same file instead of its parent directory.
      mutations.setPreviousHistoryItem(null);
      if (prev?.name && !isCurrentPreviewItem(prev)) {
        url.goToItem(prev.source, prev.path, prev, false, prev.isShare);
        return;
      }
      // navigate to parent directory of current url
      const parentPath = url.removeLastDir(state.route.path);
      void router.push({ path: parentPath });
      return;
    }

    router.go(-1);
  }
}

/** True when a remembered history item points at the file being previewed. */
function isCurrentPreviewItem(item) {
  const current = state.req;
  if (!item?.path || !current?.path || item.returnTo) return false;
  return item.source === current.source && item.path === current.path;
}

function showSaveBeforeExitPrompt(onConfirmAction) {
  mutations.showPrompt({
    name: "SaveBeforeExit",
    pinned: true,
    confirm: async () => {
      // Save and exit - trigger the save action
      // If save fails, this will throw and be caught by SaveBeforeExit component
      if (!state.editor.saveHandler) {
        throw new Error("No editor save handler registered");
      }
      await state.editor.saveHandler();
      mutations.setEditorDirty(false);
      onConfirmAction();
    },
    discard: () => {
      // Discard changes and exit
      mutations.setEditorDirty(false);
      onConfirmAction();
    },
    cancel: () => {
      // Keep editing - do nothing
    },
  });
}
</script>

<style scoped>
header {
  background-color: var(--panel-bg);
  backdrop-filter: var(--panel-blur);
  color: var(--textPrimary);
  border-bottom: 1px solid var(--divider);
}

:deep(.action.nav-toggle-button .line),
:deep(.action.search-button),
:deep(.action.overflow-menu-button) {
  stroke: var(--textPrimary);
  color: var(--textPrimary);
}

.header-end {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  gap: var(--space-2);
}

.search-bar-container {
  display: flex;
  align-items: center;
  background-color: color-mix(in srgb, var(--surfaceSecondary) 75%, transparent);
  border-radius: var(--radius-full);
  padding: var(--space-2) var(--space-3);
  transition: background-color 0.2s ease;
  gap: var(--space-2);
  min-width: 0;
  max-width: 45rem;
  flex: 1;
  height: 3em;
  box-sizing: border-box;
}

/* Starts at the same line as the page */
.search-bar-container.beside-sidebar {
  position: absolute;
  left: var(--sidebar-width);
  /* the button at the end */
  right: 4rem;
}

.search-bar-container.search-open {
  visibility: hidden;
}

.search-bar-container:hover {
  background-color: var(--surfaceSecondary);
}

#search-bar-input {
  background: transparent;
  border: none;
  outline: none;
  color: var(--textPrimary);
  width: 100%;
  font-size: var(--text-base);
  user-select: none;
}

.search-bar-container .material-symbols {
  font-size: var(--symbol-md);
  user-select: none;
}

#search-bar-input::placeholder {
  color: var(--textSecondary);
}
</style>
