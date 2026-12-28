<template>
  <div class="sidebar-links card">

    <!-- Links section header -->
    <div class="sidebar-links-header"
      :class="{ 'with-top-spacing': isShare && !disableShareCard }">
      <i :class="{ 'disabled': !isLoggedIn }"
        aria-label="Navigate Home"
        @click="goHome()" class="material-symbols action button">home</i>
      <span
        class="sidebar-mode-toggle-wrap item"
        @mouseenter="showTooltip($event, t('sidebar.switchMode'))"
        @mouseleave="hideTooltip"
      >
        <ToggleSwitch
          class="sidebar-mode-toggle"
          variant="neutral"
          :model-value="mode === 'navigation'"
          off-icon="format_list_bulleted"
          on-icon="link"
          :name="t('general.links')"
          :aria-label="t('sidebar.switchMode')"
          @update:model-value="onSidebarModeToggle"
        />
      </span>
      <i v-if="isShare" aria-label="Edit Share" @mouseenter="showTooltip($event, editShareText)" @mouseleave="hideTooltip"
        :class="{ 'disabled': !canEdit }"
        @click="showEditShareHover" class="material-symbols action button">edit</i>
      <i v-else @mouseenter="showTooltip($event, t('sidebar.customizeLinks'))" @mouseleave="hideTooltip"
        aria-label="Edit Links"
        @click="openSidebarLinksPrompt" class="material-symbols action button">edit</i>
    </div>
    <!-- Source switcher only in navigation mode and when multiple sources exist (hidden in shares).
         Kept outside the scrollable content area so it does not scroll horizontally with the folder tree. -->
    <div
      v-if="mode === 'navigation' && !isShare && sourceNames.length > 1"
      class="source-card-container"
    >
      <ExpandDropdown
        class="sidebar-source-switcher"
        :model-value="activeSource"
        :options="sourceDropdownOptions"
        :aria-label="t('general.source')"
        @update:model-value="navigateToSource"
      />
    </div>
    <!-- Scrollable Content Area -->
    <div class="sidebar-links-content">
      <!-- Links Mode -->
      <template v-if="mode === 'links'">
        <!-- Share Info section - shown when viewing a share -->
        <div v-if="isShare && !disableShareCard" class="share-info-section">
          <ShareInfo />
        </div>
        <transition-group :css="false" tag="div" class="inner-card" @enter="slideEnter" @leave="slideLeave">
          <template v-for="(link, index) in sidebarLinksToDisplay" :key="`link-${index}-${link.category}`">
            <!-- Divider: renders as hr line or text label -->
            <div v-if="link.category === 'divider'" class="sidebar-divider-container">
              <hr v-if="!link.name || link.name.toLowerCase() === 'divider'" class="sidebar-divider" />
              <span v-else class="sidebar-divider-text">{{ link.name }}</span>
            </div>
            <!-- Source Location custom link -->
            <a v-else-if="link.category === 'custom' && link.name === 'sourceLocation'" :href="link.target"
              :aria-label="link.name" class="action button sidebar-link-button" @click.prevent="handleLinkClick(link)">
              <div class="link-container">
                <i class="material-symbols link-icon">open_in_new</i>
                <span>{{ t('buttons.goToSource') }}</span>
              </div>
            </a>
            <!-- Source-type links (source, source-minimal, source-alt, source-hybrid, source-hybrid-2); usage bar hidden for source-minimal -->
            <a v-else-if="isSourceCategory(link.category)" :href="getLinkHref(link)"
              class="action button source-button sidebar-link-button" :class="{
                active: isLinkActive(link),
                disabled: !isLinkAccessible(link)
              }" @click.prevent="handleLinkClick(link)" :aria-label="link.name">
              <div class="source-container" :class="{ 'has-usage-info': hasUsageInfo(link) }">
                <!-- Show custom icon if user has set one -->
                <i v-if="link.icon" :class="`${getIconClass(link.icon)} link-icon`">{{ link.icon }}</i>
                <!-- Otherwise show animated status indicator -->
                <svg v-else-if="isLinkAccessible(link)" class="realtime-pulse" :class="{
                  active: realtimeActive,
                  danger: sourceInfo[link.sourceName]?.status !== 'indexing' && sourceInfo[link.sourceName]?.status !== 'ready',
                  warning: sourceInfo[link.sourceName]?.status === 'indexing',
                  ready: sourceInfo[link.sourceName]?.status === 'ready',
                }">
                  <circle class="center" cx="50%" cy="50%" r="7px"></circle>
                  <circle class="pulse" cx="50%" cy="50%" r="10px"></circle>
                </svg>
                <HelpTooltipIcon
                  v-else
                  icon="warning"
                  icon-style="symbols"
                  icon-class="warning-icon"
                  :text="t('sidebar.sourceNotAccessible')"
                />
                <span>{{ link.name }}</span>
                <i v-if="hasUsageInfo(link)" class="no-select material-symbols-outlined tooltip-info-icon"
                  :class="{ 'tooltip-info-icon--pressed': pressedSourceInfo === link.sourceName }"
                  role="button"
                  tabindex="0"
                  @touchstart.stop="onSourceInfoTouchStart(link.sourceName)"
                  @touchend.stop="onSourceInfoTouchEnd($event, sourceInfo[link.sourceName] || {})"
                  @touchcancel.stop="onSourceInfoTouchCancel"
                  @click.stop="onSourceInfoClick($event, sourceInfo[link.sourceName] || {})"
                  @mouseenter="onSourceInfoMouseEnter($event, sourceInfo[link.sourceName] || {})"
                  @mouseleave="onSourceInfoMouseLeave">
                  info
                </i>
              </div>
              <div v-if="hasUsageInfo(link) && baseSidebarCategory(link.category) !== 'source-minimal'" class="usage-info">
                <!-- For source-hybrid, show single bar with background value for disk usage -->
                <ProgressBar
                  v-if="isHybridCategory(link.category)"
                  :key="`progress-hybrid-${link.sourceName}-${sourceInfo[link.sourceName]?.used || 0}-${getDiskUsed(link, sourceInfo[link.sourceName] || {})}-${getUsageTotal(link, sourceInfo[link.sourceName] || {})}`"
                  :val="sourceInfo[link.sourceName]?.used || 0"
                  :val-background="getDiskUsed(link, sourceInfo[link.sourceName] || {})"
                  :val-text="baseSidebarCategory(link.category) === 'source-hybrid-2' ? getDiskUsed(link, sourceInfo[link.sourceName] || {}) : null"
                  :max="getUsageTotal(link, sourceInfo[link.sourceName] || {})"
                  :status="getProgressBarStatus(link, sourceInfo[link.sourceName] || {})"
                  unit="bytes">
                </ProgressBar>
                <!-- For other source types, show single bar -->
                <ProgressBar
                  v-else
                  :key="`progress-${link.sourceName}-${sourceInfo[link.sourceName]?.used || 0}-${getDiskUsed(link, sourceInfo[link.sourceName] || {})}-${getUsageTotal(link, sourceInfo[link.sourceName] || {})}`"
                  :val="getProgressBarValue(link, sourceInfo[link.sourceName] || {})"
                  :val-background="getProgressBarReserved(sourceInfo[link.sourceName] || {})"
                  :max="getProgressBarMax(link, sourceInfo[link.sourceName] || {})"
                  :status="getProgressBarStatus(link, sourceInfo[link.sourceName] || {})"
                  unit="bytes">
                </ProgressBar>
              </div>
            </a>

            <!-- Non-source links: tool and custom links with simple icon style -->
            <a v-else :aria-label="link.name" :href="getLinkHref(link)" class="action button sidebar-link-button"
              :class="{ active: isLinkActive(link) }" @click.prevent="handleLinkClick(link)">
              <div  class="link-container">
                <i v-if="link.icon" :class="`${getIconClass(link.icon)} link-icon`">{{ link.icon }}</i>
                <span>{{ link.name }}</span>
              </div>
            </a>
          </template>
        </transition-group>
      </template>
      <!-- Navigation Mode -->
      <template v-else>
        <FileTree
          :currentPath="currentPath"
          :currentSource="currentSource"
          class="file-tree-container"
        />
      </template>
    </div>
  </div>
</template>

<script setup vapor>
import { computed, onBeforeUnmount, ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useI18n } from "@/i18n/index.ts";
import HelpTooltipIcon from "@/components/HelpTooltipIcon.vue";
import { state, getters, mutations } from "@/store/index.ts";
import {
  hideInteractiveTooltip,
  onComponentTooltipClick,
  onComponentTooltipTouchEnd,
  showHoverComponentTooltip,
  showHoverTooltip,
  useTapForTooltip,
} from "@/utils/tooltipHelp.js";
import ProgressBar from "@/components/ProgressBar.vue";
import { goToItem } from "@/utils/url.js";
import { getIconClass } from "@/utils/material-symbols.js";
import { baseSidebarCategory, isRootOnlySidebarCategory, isSourceSidebarCategory } from "@/utils/sidebarCategory.ts";
import { getObjectProperty } from '@/utils/object.js';
import IndexInfo from "@/components/files/IndexInfo.vue";
import { globalVars } from "@/utils/constants.ts";
import { availableTools, hasToolAccess, toolIdFromPath } from "@/utils/toolAccess.js";
import { showShareDownloadPrompt } from "@/utils/download.js";
import ShareInfo from "@/components/files/ShareInfo.vue";
import FileTree from '@/components/files/FileTree.vue';
import ExpandDropdown from "@/components/settings/ExpandDropdown.vue";
import { slideEnter, slideLeave } from "@/utils/transitions.ts";
import ToggleSwitch from "@/components/settings/ToggleSwitch.vue";

const { t } = useI18n();
const route = useRoute();
const router = useRouter();

const pressedSourceInfo = ref(null);

const useTapForSourceTooltip = computed(() => useTapForTooltip());
const editShareText = computed(() => t("general.shareManagement"));
const canEdit = computed(() => state.shareInfo?.canEditShare || false);
const isLoggedIn = computed(() => getters.isLoggedIn());
const currentSource = computed(() => state.req?.source || null);
const currentPath = computed(() => state.req?.path || '/');
const isShare = computed(() => getters.isShare());
const user = computed(() => state.user || {username: 'anonymous'});

const sourceInfo = computed(() => {
  // Access state.sources.info to create reactive dependency
  return state.sources.info;
});

const activeSource = computed(() => state.sources.current);
const realtimeActive = computed(() => state.realtimeActive);
const hasSourceInfo = computed(() => state.sources.hasSourceInfo);

const hasCustomLinks = computed(() => {
  // Check if user has customized their links
  return user.value?.sidebarLinks && user.value.sidebarLinks.length > 0;
});

// Share info card props
const disableShareCard = computed(() => state.shareInfo?.disableShareCard);

const sidebarLinksToDisplay = computed(() => {
  // If viewing a share, use share's links
  if (getters.isShare() && state.shareInfo?.sidebarLinks?.length > 0) {
    return state.shareInfo.sidebarLinks;
  }
  // If user has custom links, use those
  if (hasCustomLinks.value) {
    return user.value.sidebarLinks;
  }
  // Otherwise, return default links (sources)
  return getDefaultLinks();
});

// List all source names for the dropdown menu
const sourceNames = computed(() => Object.keys(state.sources.info || {}));

const mode = computed(() => getters.sidebarMode());

// Build a map from source name to its custom link (if any)
const sourceLinkMap = computed(() => {
  const map = {};
  if (user.value?.sidebarLinks) {
    for (const link of user.value.sidebarLinks) {
      if (isSourceCategory(link.category) && link.sourceName && !map[link.sourceName]) {
        map[link.sourceName] = link;
      }
    }
  }
  return map;
});

const dropdownSourceItems = computed(() => sourceNames.value.map(rawName => {
  const customLink = getObjectProperty(sourceLinkMap.value, rawName);
  return {
    rawName,
    displayName: customLink ? customLink.name : rawName,
  };
}));

const sourceDropdownOptions = computed(() => dropdownSourceItems.value.map((item) => ({
  value: item.rawName,
  label: item.displayName,
})));

function isSourceCategory(category) {
  return isSourceSidebarCategory(category);
}

function isHybridCategory(category) {
  const base = baseSidebarCategory(category);
  return base === 'source-hybrid' || base === 'source-hybrid-2';
}

/** Disk capacity for the link's scope: aggregated nested mounts (default) or root filesystem only (-root categories). */
function getUsageTotal(link, sourceInfo) {
  const root = isRootOnlySidebarCategory(link.category);
  const total = root ? (sourceInfo.totalRoot || 0) : (sourceInfo.total || 0);
  return total > 0 ? total : (sourceInfo.total || 1);
}

/** Disk-reported used bytes for the link's scope. */
function getDiskUsed(link, sourceInfo) {
  return isRootOnlySidebarCategory(link.category)
    ? (sourceInfo.usedAltRoot || 0)
    : (sourceInfo.usedAlt || 0);
}

function hasUsageInfo(link) {
  if (!isSourceCategory(link.category) || !link.sourceName) return false;
  if (!hasSourceInfo.value || !isLinkAccessible(link)) return false;
  if (baseSidebarCategory(link.category) === 'source-minimal') return false;
  const info = sourceInfo.value[link.sourceName] || {};
  if (info.scopeQuota?.limitBytes > 0) return true;
  return (info.used || 0) > 0 || (info.usedAlt || 0) > 0;
}

function getLinkHref(link) {
  // Add baseURL to target for href display
  if (!link.target) return '#';
  const lowerTarget = link.target.toLowerCase();
  if (lowerTarget.startsWith('http://') || lowerTarget.startsWith('https://')) return link.target;

  const baseURL = globalVars.baseURL || '';
  let fullPath;

  // Construct full path based on link category
  if (isSourceCategory(link.category)) {
    // For source links, use sourceName and relative target
    if (!link.sourceName) return '#';
    const localSourceInfo = sourceInfo.value[link.sourceName];
    if (!localSourceInfo) return '#'; // Source not found
    const encodedSourceName = encodeURIComponent(link.sourceName);
    const targetPath = link.target.startsWith('/') ? link.target.slice(1) : link.target;
    fullPath = `/files/${encodedSourceName}/${targetPath}`;
  } else {
    // For other links (tools, custom, share), use target as-is
    fullPath = link.target;
  }

  const target = fullPath.startsWith('/') ? fullPath.slice(1) : fullPath;
  return baseURL + target;
}

function goHome() {
  if (!isLoggedIn.value) {
    return;
  }
  router.push('/');
}

function getDefaultLinks() {
  // Generate default links from sources the user can access.
  const defaultLinks = [];
  const scopedSourceNames = new Set(
    (user.value?.scopes || [])
      .map((scope) => scope?.name)
      .filter((name) => typeof name === "string" && name.length > 0),
  );
  const limitToScopes = scopedSourceNames.size > 0;

  if (sourceInfo.value) {
    for (const sourceName of Object.keys(sourceInfo.value)) {
      if (limitToScopes && !scopedSourceNames.has(sourceName)) {
        continue;
      }
      defaultLinks.push({
        name: sourceName,
        category: "source",
        target: "/",
        icon: "",
        sourceName: sourceName,
      });
    }
  }

  return defaultLinks;
}

function isLinkAccessible(link) {
  // Check if link is accessible
  if (isSourceCategory(link.category)) {
    // Use sourceName to check if the source is accessible
    if (!link.sourceName) return false;
    for (const [name] of Object.entries(sourceInfo.value || {})) {
      if (name === link.sourceName) {
        return true;
      }
    }
    return false;
  }
  // Tools and custom links: tools require access; hub requires any tool access
  if (link.category === "tool") {
    const targetPath = String(link.target || "").split(/[?#]/)[0];
    if (targetPath === "/tools") {
      return availableTools().length > 0;
    }
    const toolId = toolIdFromPath(targetPath);
    return toolId ? hasToolAccess(toolId) : false;
  }
  return true;
}

function isLinkActive(link) {
  // Check if the current route matches this link
  if (isSourceCategory(link.category)) {
    // Use sourceName to check if we're currently in this source
    return link.sourceName && state.req.source === link.sourceName;
  }
  // For all other links (tools, custom, share), compare target with route path
  return route.path === link.target;
}

function getProgressBarStatus(link, sourceInfo) {
  if (sourceInfo.status === 'indexing' && sourceInfo.complexity === 0) {
    return 'indexing';
  }
  if (hasUsageScopeMismatch(link, sourceInfo)) {
    return 'conflict';
  }
  return 'default';
}

function hasUsageScopeMismatch(link, sourceInfo) {
  if (!link || !sourceInfo) return false;
  const base = baseSidebarCategory(link.category);
  if (base !== 'source' && base !== 'source-hybrid' && base !== 'source-hybrid-2') {
    return false;
  }
  if (sourceInfo.usageScopeMismatch && !isRootOnlySidebarCategory(link.category)) {
    return true;
  }
  const used = Number(sourceInfo.used) || 0;
  const total = Number(getUsageTotal(link, sourceInfo)) || 0;
  return total > 0 && used > total;
}

function getProgressBarValue(link, sourceInfo) {
  if (sourceInfo.scopeQuota?.limitBytes > 0) {
    return sourceInfo.scopeQuota.usedBytes || 0;
  }
  // Called with (link, sourceInfo) from both modes
  if (baseSidebarCategory(link.category) === 'source-alt') {
    return getDiskUsed(link, sourceInfo);
  }
  return sourceInfo.used || 0;
}

function getProgressBarMax(link, sourceInfo) {
  if (sourceInfo.scopeQuota?.limitBytes > 0) {
    return sourceInfo.scopeQuota.limitBytes;
  }
  return sourceInfo.total || 1;
}

function getProgressBarReserved(sourceInfo) {
  return sourceInfo.scopeQuota?.reservedBytes || 0;
}

function handleLinkClick(link) {
  // Handle special share actions
  if (link.category === 'shareInfo') {
    mutations.showPrompt({ name: "ShareInfo" });
    return;
  }
  if (link.category === 'download') {
    goToDownload();
    return;
  }

  // Don't navigate if link is not accessible
  if (!isLinkAccessible(link)) {
    return;
  }

  if (isSourceCategory(link.category)) {
    // For source links, use sourceName and target (relative path)
    if (!link.sourceName) return;
    const path = link.target || "/";
    goToItem(link.sourceName, path, {}, false, false);
    return;
  }

  const lowerTarget = link.target.toLowerCase();
  if (lowerTarget.startsWith('http://') || lowerTarget.startsWith('https://')) {
    window.open(link.target, "_blank");
    return;
  }
  // For all other links (tools, custom, share), navigate using target directly
  const currentBase = route.path;
  const targetBase = link.target.split('?')[0]; // strip any query from target -- this to avoid an error when navigating back with browser history

  if (currentBase === targetBase) {
    router.replace(link.target);
  } else {
    router.push(link.target);
  }
  mutations.closeTopPrompt();
}

function goToDownload() {
  showShareDownloadPrompt([{
    path: state.req?.path || "/",
    name: state.req?.name,
    type: state.req?.type,
    size: state.req?.size,
    isDir: state.req?.type === "directory",
  }]);
}

function openSidebarLinksPrompt() {
  if (!isLoggedIn.value) {
    return;
  }
  mutations.showPrompt({
    name: "SidebarLinks",
  });
}

function showTooltip(event, text) {
  if (text) {
    showHoverTooltip(text, event);
  }
}

function hideTooltip() {
  hideInteractiveTooltip();
}

function onSourceInfoClick(event, info) {
  onComponentTooltipClick(sourceInfoTooltipOptions(event, info));
}

function onSourceInfoTouchStart(sourceName) {
  if (useTapForTooltip()) {
    pressedSourceInfo.value = sourceName;
  }
}

function onSourceInfoTouchEnd(event, info) {
  pressedSourceInfo.value = null;
  onComponentTooltipTouchEnd(sourceInfoTooltipOptions(event, info));
}

function onSourceInfoTouchCancel() {
  pressedSourceInfo.value = null;
}

function sourceInfoTooltipOptions(event, info) {
  return {
    event,
    component: IndexInfo,
    componentProps: { info },
    pointerEvents: useTapForSourceTooltip.value,
    propsMatcher: (props) => props.info?.name === info?.name,
  };
}

function onSourceInfoMouseEnter(event, info) {
  showSourceHoverTooltip(event, info);
}

function onSourceInfoMouseLeave() {
  pressedSourceInfo.value = null;
  if (useTapForSourceTooltip.value) {
    return;
  }
  hideTooltip();
}

function showSourceHoverTooltip(event, info) {
  if (!info?.name) {
    return;
  }
  showHoverComponentTooltip({
    component: IndexInfo,
    componentProps: { info },
    event,
  });
}

async function showEditShareHover() {
  if (!canEdit.value) {
    return;
  }
  // Get the current share hash and fetch full share details
  const shareHash = state.shareInfo?.hash;
  if (!shareHash) {
    console.error("No share hash found");
    return;
  }

  try {
    // Fetch the full share details to pass to the edit dialog
    // The shareInfo object should already have most details we need
    const shareData = {
      ...state.shareInfo,
      hash: shareHash,
    };

    mutations.showPrompt({
      name: "share",
      props: {
        editing: true,
        link: shareData,
      },
    });
  } catch (err) {
    console.error("Failed to open edit share dialog:", err);
  }
}

function onSidebarModeToggle(isNavigation) {
  mutations.setSidebarMode(isNavigation ? "navigation" : "links");
}

function navigateToSource(sourceName) {
  if (!sourceName || (sourceName === activeSource.value && !getters.isHome())) {
    return;
  }
  goToItem(sourceName, '/', {}, false, false);
}

onBeforeUnmount(() => {
  hideInteractiveTooltip(true);
});
</script>

<style scoped>
.sidebar-links {
  display: flex;
  flex-direction: column;
  height: 100%;
  padding: var(--space-4);
  overflow: auto;
}

.sidebar-links-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 0;
  flex-shrink: 0;
}

.sidebar-links-header .material-symbols.action {
  --button-width: auto;
  --button-padding-x: 0;
  --button-padding-y: 0;
  --button-min-width: 1.5em;
  --button-min-height: 1.5em;
  flex-shrink: 0;
}

.sidebar-links-header .sidebar-mode-toggle-wrap {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  align-self: center;
  min-width: 0;
  max-width: 100%;
  margin: 0 var(--space-1);
}

.sidebar-links-header :deep(.sidebar-mode-toggle) {
  width: auto;
}

.sidebar-links-header :deep(.sidebar-mode-toggle .toggle-row--icon-mode) {
  width: auto;
}

.sidebar-links-content {
  flex: 1;
  overflow: auto;
  min-height: 0;
  margin-top: var(--space-2);
}

.file-tree-container {
  margin-top: 0;
}

.share-info-section {
  margin-top: 0 !important;
  margin-bottom: var(--space-2);
  padding-bottom: var(--space-1);
  border-bottom: 1px solid var(--divider);
}

.vue-simple-progress {
  margin-top: 0 !important;
}

.usage-info .vue-simple-progress {
  border: var(--borderWidth) solid var(--surfaceSecondary);
  /* Full pill ends: a large radius clamps to the half-height semicircle,
     and the border-width offset keeps fills concentric. Override
     --progress-bar-radius here (or in custom CSS) to restyle. */
  --progress-border-width: var(--borderWidth);
  --progress-bar-radius: 999px;
}

.sidebar-links .inner-card {
  display: flex;
  justify-content: center;
  align-items: center;
  flex-direction: column;
  width: 100%;
}

/* Non-source link styles (tools, custom) */
.sidebar-link-button {
  margin: 0;
  margin-top: var(--space-1);
  border-radius: var(--radius-control);

  --button-padding-x: 0.5em;
  --button-padding-y: 0;
  justify-content: flex-start;
  max-width: 98%;
}

.sidebar-link-button:first-child {
  margin-top: 0 !important;
}

.sidebar-link-button.active {
  background: var(--selectedBackground);
}

/* Make anchor tags behave like buttons */
a.source-button,
a.sidebar-link-button {
  text-decoration: none;
  cursor: pointer;
}

.link-container {
  display: flex;
  flex-direction: row;
  color: var(--textPrimary);
  align-content: center;
  align-items: center;
  gap: var(--space-2);
  min-height: 2.75em;
}

.link-icon {
  color: var(--primaryColor);
}

/* Warning icon for inaccessible sources */
.source-button.disabled {
  opacity: 0.5;
  cursor: not-allowed;
  pointer-events: none;
}

.source-button.disabled:hover {
  background: var(--hoverOverlay);
  box-shadow: none !important;
  transform: none !important;
}

.source-button {
  display: block;
}

.source-button.active {
  background: var(--selectedBackground);
}

.realtime-pulse>.pulse {
  display: none;
  fill-opacity: 0;
  transform-origin: 50% 50%;
  animation: pulse 10s infinite backwards;
}

.realtime-pulse.active>.pulse {
  display: block;
}

.realtime-pulse.ready>.pulse {
  fill: var(--success);
  stroke: var(--success);
}

.realtime-pulse.danger>.pulse {
  fill: var(--danger);
  stroke: var(--danger);
}

.realtime-pulse.warning>.pulse {
  fill: var(--warning);
  stroke: var(--warning);
}

@keyframes pulse {
  from {
    stroke-width: 3px;
    stroke-opacity: 1;
    transform: scale(0.3);
  }
  to {
    stroke-width: 0;
    stroke-opacity: 0;
    transform: scale(1.5);
  }
}

.source-container {
  display: flex;
  flex-direction: row;
  color: var(--textPrimary);
  align-content: center;
  align-items: center;
  min-height: 3em;
}

.disabled .source-container {
  display: block;
}

.source-container.has-usage-info {
  min-height: 2.5em;
}

.realtime-pulse {
  width: 2em;
  height: 2em;
  margin: var(--space-1);
}

.realtime-pulse.ready>.center {
  fill: var(--success);
}

.realtime-pulse.danger>.center {
  fill: var(--danger);
}

.realtime-pulse.warning>.center {
  fill: var(--warning);
}

.source-card-container {
  position: relative;
  margin-top: var(--space-2);
  margin-bottom: 0;
  padding-bottom: 0;
}

/* When the source switcher sits above the scroll area, the content keeps its tree flush below it. */
.source-card-container + .sidebar-links-content {
  margin-top: 0;
}

.sidebar-source-switcher {
  margin-top: 0;
  margin-bottom: var(--space-2);
}

.sidebar-divider-container {
  width: 100%;
  margin-top: var(--space-2);
}

.sidebar-divider {
  width: 50%;
  border: none;
  border-top: 0.1em solid var(--divider);
}

.sidebar-divider-text {
  display: flex;
  font-size: var(--text-sm);
  color: var(--textSecondary);
  letter-spacing: .05em;
  place-content: center center;
  align-items: center;
}
</style>
