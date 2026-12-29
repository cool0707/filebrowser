<template>
  <section v-if="entries.length > 0" class="sidebar-storage">
    <component
      :is="canAnalyze ? 'a' : 'div'"
      class="sidebar-item"
      :class="{ 'sidebar-item--plain': !canAnalyze }"
      :href="canAnalyze ? analyzerHref : undefined"
      @click.prevent="openAnalyzer"
    >
      <i aria-hidden="true" class="material-symbols-outlined sidebar-item__icon">cloud</i>
      <span class="sidebar-item__label">{{ t("sidebar.storage") }}</span>
    </component>
    <div v-for="entry in entries" :key="entry.sourceName" class="usage-info" :data-source="entry.sourceName">
      <div v-if="entries.length > 1" class="usage-info__name">{{ entry.name }}</div>
      <ProgressBar
        size="small"
        text-position="none"
        :val="entry.usage.value"
        :val-background="entry.usage.background"
        :max="entry.usage.max"
        :status="entry.usage.status"
      />
      <div class="usage-info__details">
        <span class="usage-info__text">{{ usageText(entry.usage) }}</span>
        <i
          class="no-select material-symbols-outlined tooltip-info-icon"
          :class="{ 'tooltip-info-icon--pressed': pressed === entry.sourceName }"
          role="button"
          tabindex="0"
          :aria-label="t('general.info')"
          @touchstart.stop="onTouchStart(entry.sourceName)"
          @touchend.stop="onTouchEnd($event, entry.sourceName)"
          @touchcancel.stop="pressed = null"
          @click.stop="onComponentTooltipClick(tooltipOptions($event, entry.sourceName))"
          @mouseenter="onMouseEnter($event, entry.sourceName)"
          @mouseleave="onMouseLeave"
        >info</i>
      </div>
    </div>
  </section>
</template>

<script setup vapor lang="ts">
import { computed, onBeforeUnmount, ref } from "vue";
import { useRouter } from "vue-router";
import IndexInfo from "@/components/files/IndexInfo.vue";
import ProgressBar from "@/components/ProgressBar.vue";
import { useI18n } from "@/i18n/index.ts";
import { getters, state } from "@/store/index.ts";
import { globalVars } from "@/utils/constants.ts";
import { getHumanReadableFilesize } from "@/utils/filesizes.js";
import { displayedSidebarLinks, sourceInfoOf, sourceUsage, type UsageBar } from "@/utils/sidebarLinks.ts";
import { hasToolAccess } from "@/utils/toolAccess.js";
import {
  hideInteractiveTooltip,
  onComponentTooltipClick,
  onComponentTooltipTouchEnd,
  showHoverComponentTooltip,
  useTapForTooltip,
} from "@/utils/tooltipHelp.js";

interface StorageEntry {
  name: string;
  sourceName: string;
  usage: UsageBar;
}

const ANALYZER_PATH = "/tools/sizeViewer";

const { t } = useI18n();
const router = useRouter();
const pressed = ref<string | null>(null);

/** One bar per source, in the order of the links */
const entries = computed<StorageEntry[]>(() => {
  if (state.user?.hideSidebarStorage) return [];
  const result = new Map<string, StorageEntry>();
  for (const link of displayedSidebarLinks()) {
    const sourceName = link.sourceName;
    if (!sourceName || result.has(sourceName)) continue;
    const usage = sourceUsage(link);
    if (usage) result.set(sourceName, { name: link.name || sourceName, sourceName, usage });
  }
  return [...result.values()];
});

const canAnalyze = computed(() => getters.isLoggedIn() && !getters.isShare() && hasToolAccess("sizeViewer"));
const analyzerHref = computed(() => `${globalVars.baseURL || "/"}${ANALYZER_PATH.slice(1)}`);

function openAnalyzer() {
  if (canAnalyze.value) void router.push(ANALYZER_PATH);
}

function usageText(usage: UsageBar) {
  return t("sidebar.storageUsed", {
    used: getHumanReadableFilesize(usage.used),
    total: getHumanReadableFilesize(usage.max),
  });
}

function tooltipOptions(event: Event, sourceName: string) {
  const info = sourceInfoOf(sourceName) ?? {};
  return {
    event,
    component: IndexInfo,
    componentProps: { info },
    pointerEvents: useTapForTooltip(),
    propsMatcher: (props: { info?: { name?: string } }) => props.info?.name === info.name,
  };
}

function onTouchStart(sourceName: string) {
  if (useTapForTooltip()) pressed.value = sourceName;
}

function onTouchEnd(event: Event, sourceName: string) {
  pressed.value = null;
  onComponentTooltipTouchEnd(tooltipOptions(event, sourceName));
}

function onMouseEnter(event: Event, sourceName: string) {
  const info = sourceInfoOf(sourceName);
  if (info?.name) showHoverComponentTooltip({ component: IndexInfo, componentProps: { info }, event, width: undefined });
}

function onMouseLeave() {
  pressed.value = null;
  if (!useTapForTooltip()) hideInteractiveTooltip();
}

onBeforeUnmount(() => hideInteractiveTooltip(true));
</script>

<style scoped>
.usage-info {
  padding: var(--space-1) var(--space-4) var(--space-2) var(--sidebar-item-indent);
  font-size: var(--text-xs);
}

.usage-info__name {
  overflow: hidden;
  margin-bottom: var(--space-1);
  font-size: var(--text-sm);
  text-overflow: ellipsis;
  white-space: nowrap;
}

.usage-info :deep(.vue-simple-progress) {
  --progress-bar-radius: var(--radius-full);
  overflow: hidden;
  margin: 0;
}

.usage-info__details {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-2);
  margin-top: var(--space-1);
  color: var(--textSecondary);
}
</style>
