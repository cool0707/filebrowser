<template>
  <nav
    id="sidebar"
    :class="{ active: active, 'behind-overlay': behindOverlay, 'scrollable': isSettings }"
    :style="{ width: 'var(--sidebar-width)', translate: active ? 'none' : '-100%' }"
  >
    <div v-if="shouldShow" class="button release-banner">
      <a :href="releaseUrl">{{ t("sidebar.updateIsAvailable") }}</a>
      <i
        @click="setSeenUpdate"
        @keydown.enter.prevent="setSeenUpdate"
        @keydown.space.prevent="setSeenUpdate"
        role="button"
        tabindex="0"
        aria-label="close-banner"
        class="material-symbols"
      >close</i>
    </div>
    <div v-if="showPwaInstall" class="button release-banner">
      <a @click="installPwa">{{ t("pwa.install") }}</a>
      <i @click="dismissPwaInstall" role="button" tabindex="0" aria-label="close-banner" class="material-symbols">close</i>
    </div>
    <SidebarSettings v-if="isSettings"></SidebarSettings>
    <SidebarGeneral v-if="!isSettings"></SidebarGeneral>
    <div class="buffer"></div>
    <div v-if="!isSettings" class="credits">
      <span v-for="item in externalLinks" :key="item.title">
        <a
          v-if="item.url === 'help prompt'"
          href="#help"
          @click.prevent="help"
          :title="t('general.help')"
          >{{ t("general.help") }}</a
        >
        <a v-else :href="item.url" target="_blank" :title="item.title">{{
          item.text
        }}</a>
      </span>
      <span v-if="name !== ''">
        <h4 style="margin: 0">{{ name }}</h4>
      </span>
    </div>
    <!-- Resize Handle -->
    <div v-if="active && !isMobile" class="sidebar-resizer" @mousedown="startResize" @touchstart="startResize" >
      <div class="resizer-handle"></div>
    </div>
    <Teleport to="body">
      <div v-if="isResizing" class="sidebar-is-resizing"></div>
    </Teleport>
  </nav>
</template>

<script setup vapor>
import { computed, onBeforeUnmount, onMounted, ref, watch } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { globalVars } from "@/utils/constants.ts";
import { getters, mutations, state } from "@/store/index.ts";
import { installAvailable, promptInstall } from "@/utils/pwaInstall.js";
import SidebarGeneral from "./General.vue";
import SidebarSettings from "./Settings.vue";

const { t } = useI18n();

const resizeStartX = ref(0);
const resizeStartWidth = ref(0);
const resizeBaseFontSize = ref(16);
const resizePendingWidth = ref(0);
const resizeFrame = ref(0);
const previousSidebarSize = ref(null); // Remember the previous width when switching from desktop to mobile.
const pwaInstallDismissed = ref(localStorage.getItem("pwaInstallDismissed") === "true");

const externalLinks = computed(() => globalVars.externalLinks);
const name = computed(() => globalVars.name);
const releaseUrl = computed(() => globalVars.updateAvailable);
const isSettings = computed(() => getters.isSettings());
const isMobile = computed(() => getters.isMobile());
const active = computed(() => getters.isSidebarVisible());
const behindOverlay = computed(() => state.isSearchActive || (state.prompts && state.prompts.length > 0));
const sidebarWidth = computed(() => getters.sidebarWidth());
const isResizing = computed(() => state.sidebar.isResizing);

const shouldShow = computed(() => globalVars.updateAvailable !== "" &&
state.user.permissions.admin &&
state.seenUpdate !== globalVars.updateAvailable &&
!state.user.disableUpdateNotifications);

const showPwaInstall = computed(() => installAvailable.value && !pwaInstallDismissed.value && !isSettings.value && !globalVars.disablePWAInstall);

function handleKeydown(event) {
  if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 'b') {
    event.preventDefault();
    const sidebarVisible = getters.isSidebarVisible();
    const isSticky = getters.isStickySidebar();
    if (!sidebarVisible) {
      void mutations.updateCurrentUser({ stickySidebar: true });
      mutations.toggleSidebar();
    } else if (isSticky) {
      void mutations.updateCurrentUser({ stickySidebar: false });
    } else {
      mutations.toggleSidebar();
    }
  }
}

function getBaseFontSize() {
  const rootFontSize = getComputedStyle(document.documentElement).fontSize;
  return Number.parseFloat(rootFontSize);
}

function handleMobileStateChange(isMobile) {
  if (isMobile) {
    // If we switch to mobile, save current width and reset to default
    if (!previousSidebarSize.value) {
      previousSidebarSize.value = state.sidebar.width;
    }
    mutations.setSidebarWidth(20); // 20 em
  } else if (previousSidebarSize.value) {
    // When switching to desktop, restore previous width
    mutations.setSidebarWidth(previousSidebarSize.value);
    previousSidebarSize.value = null;
  }
}

function startResize(event) {
  event.preventDefault();
  event.stopPropagation();
  // Handle mouse and touch events (maybe someone will want to resize in a big tablet)
  const clientX = event.clientX || (event.touches?.[0].clientX);
  resizeStartX.value = clientX;
  resizeStartWidth.value = sidebarWidth.value;
  resizePendingWidth.value = sidebarWidth.value;
  resizeBaseFontSize.value = getBaseFontSize();
  mutations.setSidebarResizing(true);
  document.body.classList.add('sidebar-resizing');
}

function handleResize(event) {
  if (!state.sidebar.isResizing) return;
  event.preventDefault();
  // Same here
  const clientX = event.clientX || (event.touches?.[0].clientX);
  if (!clientX) return;
  const deltaEm = (clientX - resizeStartX.value) / resizeBaseFontSize.value;
  const newWidth = resizeStartWidth.value + deltaEm;
  resizePendingWidth.value = Math.max(state.sidebar.minWidth, Math.min(newWidth, state.sidebar.maxWidth));
  if (!resizeFrame.value) {
    resizeFrame.value = requestAnimationFrame(applyResizeWidth);
  }
}

// Only the CSS variable moves during the drag, so no component re-renders per mouse move.
function applyResizeWidth() {
  resizeFrame.value = 0;
  document.documentElement.style.setProperty("--sidebar-width", `${resizePendingWidth.value}em`);
}

function stopResize() {
  if (!state.sidebar.isResizing) return;
  cancelAnimationFrame(resizeFrame.value);
  applyResizeWidth();
  mutations.setSidebarWidth(resizePendingWidth.value);
  mutations.setSidebarResizing(false);
  mutations.persistSidebarWidth();
  document.body.classList.remove('sidebar-resizing');
}

// Show the help overlay
function help() {
  mutations.showPrompt("help");
}

function setSeenUpdate() {
  mutations.setSeenUpdate(globalVars.updateAvailable);
}

async function installPwa() {
  const accepted = await promptInstall();
  if (accepted) {
    dismissPwaInstall();
  }
}

function dismissPwaInstall() {
  pwaInstallDismissed.value = true;
  localStorage.setItem("pwaInstallDismissed", "true");
}

watch(isMobile, (newIsMobile, oldIsMobile) => {
  if (newIsMobile !== oldIsMobile) {
    handleMobileStateChange(newIsMobile);
  }
}, { immediate: true });

onMounted(() => {
  // Ensure the sidebar is initialized correctly
  mutations.setSeenUpdate(localStorage.getItem("seenUpdate"));
  // Add keyboard event listener for Ctrl+B to toggle sidebar
  document.addEventListener('keydown', handleKeydown);
  document.addEventListener('mousemove', handleResize);
  document.addEventListener('touchmove', handleResize, { passive: true });
  document.addEventListener('mouseup', stopResize);
  document.addEventListener('touchend', stopResize);
});

onBeforeUnmount(() => {
  cancelAnimationFrame(resizeFrame.value);
  if (state.sidebar.isResizing) {
    document.documentElement.style.setProperty("--sidebar-width", `${state.sidebar.width}em`);
    mutations.setSidebarResizing(false);
    document.body.classList.remove('sidebar-resizing');
  }
  document.removeEventListener('keydown', handleKeydown);
  document.removeEventListener('mousemove', handleResize);
  document.removeEventListener('touchmove', handleResize);
  document.removeEventListener('mouseup', stopResize);
  document.removeEventListener('touchend', stopResize);
});
</script>

<style>
#sidebar {
  display: flex;
  flex-direction: column;
  padding: var(--space-4);
  width: 20em;
  position: fixed;
  left: 0;
  z-index: 4;
  transform: translateZ(0);
  height: 100%;
  /* `translate` slides on the compositor; animating `left`/`width` re-lays out every frame. */
  transition: translate 0.22s cubic-bezier(0.2, 0, 0, 1), z-index 0s linear 0.11s;
  top: var(--header-height);
  padding-bottom: 4em;
  background-color: var(--panel-bg);
  backdrop-filter: var(--panel-blur);
  will-change: translate;
  backface-visibility: hidden;
  isolation: isolate;
}

#sidebar.behind-overlay {
  z-index: 3;
  transition: translate 0.22s cubic-bezier(0.2, 0, 0, 1), z-index 0s;
}

#sidebar.sticky {
  z-index: 3;
}

body.rtl nav {
  transform: translateX(100%);
}

#sidebar.active {
  transform: translateZ(0);
}

#sidebar.rtl nav.active {
  left: unset;
  right: 0;
}

#sidebar .button {
  width: var(--button-width, 100%);
  text-overflow: ellipsis;
}

body.rtl .action {
  direction: rtl;
  text-align: right;
}

.sidebar-is-resizing {
  position: fixed;
  inset: 0;
  z-index: 10000;
  cursor: col-resize;
}

body.sidebar-resizing :is(#main, #status-bar, #shelf, .progress-line, .nav-button) {
  transition: none !important;
}

#sidebar .action > * {
  vertical-align: middle;
}

.credits {
  font-size: var(--text-base);
  color: var(--textPrimary);
  padding-left: var(--space-4);
  padding-bottom: var(--space-4);
}

.credits > span {
  display: block;
  margin-top: var(--space-2);
  margin-left: 0;
}

.buffer {
  flex-grow: 1;
}

.release-banner {
  background-color: var(--primaryColor);
  display: flex !important;
  height: fit-content !important;
  justify-content: space-between;
  align-items: center;
  margin-bottom: var(--space-4);
}

#sidebar.scrollable {
  overflow: auto;
  scrollbar-width: none; /* Firefox */
}

#sidebar.scrollable::-webkit-scrollbar {
  display: none; /* Chrome, Safari, and Opera */
}

.sidebar-resizer {
  position: absolute;
  top: 0;
  right: -0.3em;
  width: 0.5em;
  height: 100%;
  cursor: col-resize;
  z-index: 1000;
}

.resizer-handle {
  position: absolute;
  top: 44%;
  right: 0;
  width: 0.125em;
  height: 2.5em;
}

body.sidebar-resizing .resizer-handle,
.sidebar-resizer:hover .resizer-handle {
  background-color: var(--primaryColor);
  border-radius: var(--radius-md);
  width: 0.3em;
}
</style>
