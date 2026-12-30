<template>
  <div :class="{ 'sidebar-overlay': floatingSidebar, framed: framed }" @dragover.prevent @drop.prevent>
    <transition name="overlay-fade">
      <div v-show="showOverlay" @contextmenu.prevent="resetItems" @click="resetItems" class="overlay" :class="{ 'overlay-menu': menuOnlyOpen }"></div>
    </transition>
    <transition name="overlay-fade">
      <div v-if="overlayOverPrompt" @contextmenu.prevent="closeContextMenu" @click="closeContextMenu" class="overlay overlay-prompt"></div>
    </transition>
    <div v-if="progress" class="progress">
      <div :style="{ width: `${progress}%` }"></div>
    </div>
    <DefaultBar></DefaultBar>
    <Sidebar v-if="!invalidShare"></Sidebar>
    <Scrollbar id="main" :class="{
      moveWithSidebar: moveWithSidebar.shouldMove,
      'remove-padding-top': isOnlyOffice,
      scrollable: scrollable,
      'has-status-bar': showStatusBar,
    }" :style="[moveWithSidebar.style, spaceForEditorStatusBar]">
      <Shelf />
      <router-view />
    </Scrollbar>
    <Prompts></Prompts>
  </div>
  <Search v-if="showSearch" />
  <Notifications />
  <Toast :toasts="toasts" />
  <StatusBar :class="{ moveWithSidebar: moveWithSidebar.shouldMove, framed: framed }" />
  <CreateMenu v-if="!invalidShare" />
  <ContextMenu v-bind="contextMenuProps"></ContextMenu>
  <Tooltip />
  <NextPrevious />
  <PopupPreview v-if="popupEnabled" />
</template>

<script setup vapor>
import { computed, nextTick, onMounted, ref, watch } from "vue";
import { useRouter } from "vue-router";
import { useI18n } from "@/i18n/index.ts";
import DefaultBar from "./bars/Default.vue";
import Prompts from "@/components/prompts/Prompts.vue";
import Sidebar from "@/components/sidebar/Sidebar.vue";
import ContextMenu from "@/components/ContextMenu.vue";
import CreateMenu from "@/components/files/CreateMenu.vue";
import Notifications from "@/components/Notifications.vue";
import Toast from "@/components/Toast.vue";
import StatusBar from "@/components/StatusBar.vue";
import Scrollbar from "@/components/files/Scrollbar.vue";
import Tooltip from "@/components/Tooltip.vue";
import NextPrevious from "@/components/files/nextPrevious.vue";
import PopupPreview from "@/components/files/PopupPreview.vue";
import Shelf from "@/components/Shelf.vue";
import { settingsApi } from "@/api/index.js";
import { state, getters, mutations } from "@/store/index.ts";
import { events, notify } from "@/notify/index.ts";
import { generateRandomCode } from "@/utils/auth.js";
import { globalVars } from "@/utils/constants.ts";
import { syncDocumentTheme, syncEventTheme } from "@/utils/theme.js";
import Search from "@/components/Search.vue";
import { showHalloweenNotice } from "@/utils/halloweenNotice.ts";
import { registerShareTarget } from "@/utils/shareTarget.ts";

const { t } = useI18n();
const router = useRouter();
const toasts = ref([]);

const showSearch = computed(() => getters.isLoggedIn() && getters.isFolderView() && !getters.isShare());
const isOnlyOffice = computed(() => ["onlyOfficeEditor", "wopiEditor"].includes(getters.currentView()));
const invalidShare = computed(() => getters.isShare() && getters.isInvalidShare());
const scrollable = computed(() => getters.isScrollable());

/** These pages are a panel with round corners on one surface with the top bar and the sidebar. Previews use the whole width. */
const FRAMED_VIEWS = ["listingView", "homeView", "recentView", "archiveViewer", "settings", "tools"];
const framed = ref(false);
watch(() => getters.currentView(), (view) => {
  // Stays as it is until the next page is there
  if (view !== "loading") framed.value = FRAMED_VIEWS.includes(view);
}, { immediate: true });
const showStatusBar = computed(() => getters.showStatusBar());

const moveWithSidebar = computed(() => {
  const shouldMove = getters.isSidebarVisible() && getters.isStickySidebar();
  return {
    shouldMove,
    style: shouldMove ? { [framed.value ? "left" : "paddingLeft"]: "var(--sidebar-width)" } : {}
  };
});

const spaceForEditorStatusBar = computed(() => {
  if (getters.currentView() === 'editor') {
    const height = getters.isMobile() ? '3em' : '2.5em';
    return { paddingBottom: height };
  }
  return {};
});

const progress = computed(() => getters.progress());
const showOverlay = computed(() => getters.showOverlay());
const sidebarWidth = computed(() => getters.sidebarWidth());
const floatingSidebar = computed(() => getters.isSidebarVisible() && !getters.isStickySidebar() && !state.prompts.length && !state.isSearchActive);

// True while the only thing open is a context/overflow menu (no dialog underneath).
const menuOnlyOpen = computed(() => state.prompts.length > 0 &&
state.prompts.every((prompt) => prompt.name === "ContextMenu" || prompt.name === "OverflowMenu"));

const overlayOverPrompt = computed(() => {
  if (getters.currentPromptName() !== "ContextMenu") return false;
  return state.prompts.length > 1 || state.isSearchActive;
});

const isDarkMode = computed(() => getters.isDarkMode());

const contextMenuProps = computed(() => {
  const prompt = getters.currentPrompt();
  if (prompt?.name === "ContextMenu") {
    return prompt.props || {};
  }
  return {};
});

const popupEnabled = computed(() => {
  if (!state.user || state.user?.username === "") {
    return false;
  }
  return getters.previewPerms().popup;
});

function reEval() {
  mutations.setPreviewSource("");
  if (!getters.isLoggedIn()) {
    return;
  }
  const currentView = getters.currentView()
  const currentPrompt = getters.currentPromptName();
  if (currentPrompt !== "success" && currentPrompt !== "generic") {
    mutations.closeTopPrompt();
  }
  if (window.location.hash === "" && getters.isFolderView() || currentView === "share") {
    const element = document.querySelector("#main");
    if (element) {
      element.scrollTop = 0;
    }
  }
}

async function initialize() {
  if (!getters.isLoggedIn()) {
    return;
  }
  const maxUploads = state.user.fileLoading?.maxConcurrentUpload || 0;
  if (maxUploads > 10 || maxUploads < 1) {
    mutations.setMaxConcurrentUpload(1);
  }
  // Public share routes are served without nginx basic auth; skip protected-only APIs.
  if (getters.isShare()) {
    return;
  }
  void registerShareTarget();
  const sourceinfo = await settingsApi.sources();
  mutations.updateSourceInfo(sourceinfo);
  syncEventTheme(getters.eventTheme() === "halloween");
  if (state.user.permissions.realtime) {
    events.startSSE();
  }
  if (state.user.showFirstLogin && !globalVars.noAuth) {
      mutations.showPrompt({
        name: "generic",
        pinned: true,
        props: {
          title: t("prompts.firstLoadTitle"),
          body: t("prompts.firstLoadBody"),
          buttons: [
            {
              label: t("general.ok"),
              action: () => {
                void mutations.updateCurrentUser({
                  showFirstLogin: false,
                });
                mutations.closeTopPrompt();
              },
            },
          ],
        },
      });
    }
  await nextTick();
  showHalloweenNotice();
}

function resetItems() {
  // On phones a row is only selected while its menu is open
  if (getters.isMobile() && !state.multiple && getters.currentPromptName() === "ContextMenu" &&
    ["listingView", "recentView"].includes(getters.currentView())) {
    mutations.resetSelected();
  }
  mutations.closeSidebar();
  mutations.closeHovers();
  mutations.setSearch(false);
}

function closeContextMenu() {
  const prompt = getters.currentPrompt();
  if (prompt?.name === "ContextMenu") {
    mutations.closeTopPrompt(prompt.id);
  }
}

watch(router.currentRoute, () => {
  reEval()
});

watch(isDarkMode, (dark) => {
  syncDocumentTheme(dark);
}, { immediate: true });

watch(sidebarWidth, (width) => {
  document.documentElement.style.setProperty("--sidebar-width", `${width}em`);
}, { immediate: true });

onMounted(() => {
  if (getters.eventTheme() === "halloween") {
    document.documentElement.style.setProperty("--primaryColor", "var(--icon-orange)");
  } else if (state.user.themeColor) {
    document.documentElement.style.setProperty("--primaryColor", state.user.themeColor);
  }
  if (!state.sessionId) {
    mutations.setSession(generateRandomCode(8));
  }
  // Set up toast callback (sync any toasts that were queued before Layout mounted, e.g. OTP on login)
  notify.setToastUpdateCallback((localToasts) => {
    toasts.value = localToasts;
  });
  toasts.value = notify.getToasts();
  notify.showPendingToast();
  reEval()
  initialize();
});
</script>

<style>
.scrollable {
  overflow: scroll !important;
}

.remove-padding-top {
  padding-top: 0 !important;
}

.sidebar-overlay header.flexbar {
  z-index: 5;
  transition: z-index 0s;
}

#main {
  overflow: unset;
  scrollbar-width: none;
  transition: padding-left 0.22s cubic-bezier(0.2, 0, 0, 1), left 0.22s cubic-bezier(0.2, 0, 0, 1);
  color: var(--textPrimary);
}

.framed::before {
  content: "";
  position: fixed;
  inset: 0;
  z-index: -1;
  background: var(--alt-background);
}

html.halloween-theme .framed::before {
  display: none;
}

.framed > header.flexbar {
  border-bottom-color: transparent;
}

.framed > #main {
  inset: var(--header-height) var(--frame-margin) var(--frame-margin);
  width: auto;
  height: auto;
  padding-top: 0;
  border-radius: var(--radius-xl);
  background: var(--background);
}

.framed > #main.has-status-bar {
  bottom: var(--status-bar-height);
}

@media (width <= 768px) {
  .framed > #main {
    bottom: 0;
    border-radius: var(--radius-xl) var(--radius-xl) 0 0;
  }
}

#main::-webkit-scrollbar {
  display: none;
}

#main>div {
  height: 100%;
}
</style>
