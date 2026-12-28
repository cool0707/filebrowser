<template>
  <div class="sidebar-links">
    <div class="sidebar-row">
      <a
        v-if="isLoggedIn"
        class="sidebar-item"
        :class="{ active: getters.isHome() }"
        aria-label="Navigate Home"
        :href="globalVars.baseURL || '/'"
        @click.prevent="router.push('/')"
      >
        <i aria-hidden="true" class="material-symbols-outlined sidebar-item__icon">home</i>
        <span class="sidebar-item__label">{{ t("general.home") }}</span>
      </a>
      <button
        v-if="isShare ? canEditShare : isLoggedIn"
        type="button"
        class="action sidebar-edit"
        :aria-label="isShare ? 'Edit Share' : 'Edit Links'"
        :title="isShare ? t('general.shareManagement') : t('sidebar.customizeLinks')"
        @click="edit"
      >
        <i class="material-symbols-outlined">edit</i>
      </button>
    </div>

    <!-- The folders of the open share -->
    <template v-if="shareRoot">
      <div class="sidebar-row">
        <button
          type="button"
          class="sidebar-expand"
          :aria-expanded="shareTreeOpen"
          :aria-label="t('general.folders')"
          @click="shareTreeOpen = !shareTreeOpen"
        >
          <i class="material-symbols">chevron_right</i>
        </button>
        <a
          class="sidebar-item"
          :class="{ active: currentPath === '/' }"
          :href="shareRoot.href"
          @click.prevent="goToItem(shareRoot.hash, '/', {}, false, true)"
        >
          <i aria-hidden="true" class="material-symbols-outlined sidebar-item__icon">folder</i>
          <span class="sidebar-item__label">{{ shareRoot.name }}</span>
        </a>
      </div>
      <div v-if="shareTreeOpen" class="file-tree-container">
        <FileTree :current-path="currentPath" />
      </div>
    </template>

    <div v-if="isShare && !state.shareInfo?.disableShareCard" class="share-info-section">
      <ShareInfo />
    </div>

    <transition-group :css="false" tag="div" class="inner-card" @enter="slideEnter" @leave="slideLeave">
      <div v-for="(link, index) in links" :key="`link-${index}-${link.category}`">
        <!-- A line, or a text as heading -->
        <template v-if="link.category === 'divider'">
          <hr v-if="!link.name || link.name.toLowerCase() === 'divider'" class="sidebar-separator" />
          <div v-else class="sidebar-heading">{{ link.name }}</div>
        </template>
        <template v-else>
          <div class="sidebar-row">
            <button
              v-if="canExpand(link)"
              type="button"
              class="sidebar-expand"
              :aria-expanded="isExpanded(link)"
              :aria-label="`${t('general.folders')}: ${link.name}`"
              @click="mutations.toggleSidebarTree(treeKey(link))"
            >
              <i class="material-symbols">chevron_right</i>
            </button>
            <a
              :href="getLinkHref(link)"
              class="sidebar-item sidebar-link-button"
              :class="{
                'source-button': isSource(link),
                active: isLinkActive(link),
                disabled: isSource(link) && !isLinkAccessible(link),
              }"
              :aria-label="link.name"
              @click.prevent="handleLinkClick(link)"
            >
              <HelpTooltipIcon
                v-if="isSource(link) && !isLinkAccessible(link)"
                icon="warning"
                icon-style="symbols"
                icon-class="warning-icon"
                :text="t('sidebar.sourceNotAccessible')"
              />
              <i v-else aria-hidden="true" :class="`${iconClass(link)} sidebar-item__icon link-icon`">{{ linkIcon(link) }}</i>
              <span class="sidebar-item__label">{{ isSourceLocation(link) ? t("buttons.goToSource") : link.name }}</span>
              <span
                v-if="sourceProblem(link)"
                class="source-status"
                :class="`source-status--${sourceProblem(link)}`"
                role="img"
                :title="getStatusLabel(sourceInfoOf(link.sourceName)?.status)"
                :aria-label="getStatusLabel(sourceInfoOf(link.sourceName)?.status)"
              ></span>
            </a>
          </div>
          <div v-if="canExpand(link) && isExpanded(link)" class="file-tree-container">
            <FileTree
              :current-source="link.sourceName"
              :current-path="link.sourceName === state.req?.source ? currentPath : '/'"
              :root-path="link.target || '/'"
            />
          </div>
        </template>
      </div>
    </transition-group>
  </div>
</template>

<script setup vapor>
import { computed, onBeforeUnmount, ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useI18n } from "@/i18n/index.ts";
import HelpTooltipIcon from "@/components/HelpTooltipIcon.vue";
import { state, getters, mutations } from "@/store/index.ts";
import { hideInteractiveTooltip } from "@/utils/tooltipHelp.js";
import { goToItem } from "@/utils/url.js";
import { getIconClass } from "@/utils/material-symbols.js";
import { isSourceSidebarCategory } from "@/utils/sidebarCategory.ts";
import { displayedSidebarLinks, isLinkAccessible, sourceInfoOf } from "@/utils/sidebarLinks.ts";
import { getStatusLabel } from "@/components/files/IndexInfo.vue";
import { globalVars } from "@/utils/constants.ts";
import { showShareDownloadPrompt } from "@/utils/download.js";
import ShareInfo from "@/components/files/ShareInfo.vue";
import FileTree from '@/components/files/FileTree.vue';
import { slideEnter, slideLeave } from "@/utils/transitions.ts";

const { t } = useI18n();
const route = useRoute();
const router = useRouter();

const shareTreeOpen = ref(false);

const isLoggedIn = computed(() => getters.isLoggedIn() && state.user?.username !== "anonymous");
const isShare = computed(() => getters.isShare());
const canEditShare = computed(() => !!state.shareInfo?.canEditShare);
const currentPath = computed(() => state.req?.path || '/');
const links = computed(() => displayedSidebarLinks());

const shareRoot = computed(() => {
  const info = state.shareInfo;
  if (!isShare.value || !info?.hash || info.shareType === "upload" || info.singleFileShare) return null;
  if (info.isPasswordProtected && !info.passwordValid) return null;
  return {
    hash: info.hash,
    name: info.title || t("general.home"),
    href: `${globalVars.baseURL || "/"}public/share/${info.hash}/`,
  };
});

function isSource(link) {
  return isSourceSidebarCategory(link.category);
}

function isSourceLocation(link) {
  return link.category === "custom" && link.name === "sourceLocation";
}

function linkIcon(link) {
  if (isSourceLocation(link)) return "open_in_new";
  return link.icon || (isSource(link) ? "hard_drive" : "link");
}

function iconClass(link) {
  return isSourceLocation(link) || !link.icon ? "material-symbols-outlined" : getIconClass(link.icon);
}

/** A source that is not up to date is marked, a ready one is not */
function sourceProblem(link) {
  if (!isSource(link) || !isLinkAccessible(link)) return null;
  const status = sourceInfoOf(link.sourceName)?.status;
  if (status === "ready") return null;
  return status === "indexing" ? "warning" : "danger";
}

function treeKey(link) {
  return JSON.stringify([link.sourceName, link.target || "/"]);
}

function canExpand(link) {
  return !isShare.value && isSource(link) && isLinkAccessible(link);
}

function isExpanded(link) {
  return state.sidebar.expanded.includes(treeKey(link));
}

function getLinkHref(link) {
  // Add baseURL to target for href display
  if (!link.target) return '#';
  const lowerTarget = link.target.toLowerCase();
  if (lowerTarget.startsWith('http://') || lowerTarget.startsWith('https://')) return link.target;

  let fullPath = link.target;
  if (isSource(link)) {
    // For source links, use sourceName and relative target
    if (!isLinkAccessible(link)) return '#';
    const targetPath = link.target.startsWith('/') ? link.target.slice(1) : link.target;
    fullPath = `/files/${encodeURIComponent(link.sourceName)}/${targetPath}`;
  }

  const target = fullPath.startsWith('/') ? fullPath.slice(1) : fullPath;
  return (globalVars.baseURL || '') + target;
}

function isLinkActive(link) {
  if (isSource(link)) {
    // In an open tree the folder itself is marked
    if (!link.sourceName || state.req?.source !== link.sourceName || getters.isHome()) return false;
    return !isExpanded(link) || currentPath.value === (link.target || "/");
  }
  // For all other links (tools, custom, share), compare target with route path
  return route.path === link.target;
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

  if (isSource(link)) {
    goToItem(link.sourceName, link.target || "/", {}, false, false);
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

function edit() {
  if (!isShare.value) {
    mutations.showPrompt({ name: "SidebarLinks" });
    return;
  }
  if (!state.shareInfo?.hash) {
    console.error("No share hash found");
    return;
  }
  // The shareInfo object already has the details the dialog needs
  mutations.showPrompt({ name: "share", props: { editing: true, link: { ...state.shareInfo } } });
}

onBeforeUnmount(() => {
  hideInteractiveTooltip(true);
});
</script>

<style scoped>
.sidebar-row {
  position: relative;
  display: flex;
  align-items: center;
}

.sidebar-row .sidebar-item {
  flex: 1;
  min-width: 0;
}

/* On top of the row, before its symbol */
.sidebar-expand {
  position: absolute;
  z-index: 1;
  inset-block: 0;
  inset-inline-start: 0;
  width: var(--sidebar-item-indent);
  min-width: 0;
  min-height: 0;
  padding: 0;
  border-radius: 50%;
  background: transparent;
  color: var(--textSecondary);
  cursor: pointer;
}

.sidebar-expand:hover {
  --hover-shadow: none;
  color: var(--textPrimary);
}

.sidebar-edit i {
  padding: 0;
  font-size: var(--symbol-md);
}

.sidebar-expand i {
  font-size: var(--symbol-md);
  transition: rotate 0.2s ease;
}

.sidebar-expand[aria-expanded="true"] i {
  rotate: 90deg;
}

.sidebar-edit {
  flex-shrink: 0;
  width: 2.25rem;
  height: 2.25rem;
  margin-inline-start: auto;
  color: var(--textSecondary);
}

.sidebar-heading {
  padding: var(--space-3) var(--space-4) var(--space-1);
  color: var(--textSecondary);
  font-size: var(--text-xs);
}

/* Deep folders scroll sideways on their own, the rows around them stay */
.file-tree-container {
  overflow-x: auto;
  padding-inline-start: var(--space-4);
}

.share-info-section {
  margin: var(--space-2) 0;
  padding: 0 var(--space-2);
}

/* Warning icon for inaccessible sources */
.source-button.disabled {
  opacity: 0.5;
  cursor: not-allowed;
  pointer-events: none;
}

.source-status {
  flex-shrink: 0;
  width: 0.5rem;
  height: 0.5rem;
  margin-inline-start: auto;
  border-radius: 50%;
}

.source-status--warning {
  background: var(--warning);
}

.source-status--danger {
  background: var(--danger);
}
</style>
