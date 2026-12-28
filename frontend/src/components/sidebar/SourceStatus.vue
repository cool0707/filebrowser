<template>
  <span
    class="source-status tooltip-info-icon no-select"
    :class="`source-status--${kind}`"
    :data-status="status"
    role="button"
    tabindex="0"
    :aria-label="getStatusLabel(status)"
    @click.stop="onComponentTooltipClick(tooltipOptions($event))"
    @keydown.enter.stop="onComponentTooltipClick(tooltipOptions($event))"
    @touchend.stop="onComponentTooltipTouchEnd(tooltipOptions($event))"
    @mouseenter="onMouseEnter"
    @mouseleave="onMouseLeave"
  >
    <i v-if="kind !== 'ready'" class="material-symbols" aria-hidden="true">{{ kind === "indexing" ? "sync" : "error" }}</i>
  </span>
</template>

<script setup vapor lang="ts">
import { computed, onBeforeUnmount } from "vue";
import IndexInfo, { getStatusLabel } from "@/components/files/IndexInfo.vue";
import { sourceInfoOf } from "@/utils/sidebarLinks.ts";
import {
  hideInteractiveTooltip,
  onComponentTooltipClick,
  onComponentTooltipTouchEnd,
  showHoverComponentTooltip,
  useTapForTooltip,
} from "@/utils/tooltipHelp.js";

const props = defineProps<{ sourceName: string }>();

/** Whether the index of a source is up to date, being made or failed. Its details are in a tooltip. */
defineOptions({ name: "SourceStatus" });

const info = computed(() => sourceInfoOf(props.sourceName) ?? {});
const status = computed(() => info.value.status ?? "unknown");
const kind = computed(() => (status.value === "ready" || status.value === "indexing" ? status.value : "problem"));

function tooltipOptions(event: Event) {
  return {
    event,
    component: IndexInfo,
    componentProps: { info: info.value },
    pointerEvents: useTapForTooltip(),
    propsMatcher: (shown: { info?: { name?: string } }) => shown.info?.name === info.value.name,
  };
}

function onMouseEnter(event: Event) {
  if (info.value.name) {
    showHoverComponentTooltip({ component: IndexInfo, componentProps: { info: info.value }, event, width: undefined });
  }
}

function onMouseLeave() {
  if (!useTapForTooltip()) hideInteractiveTooltip();
}

onBeforeUnmount(() => hideInteractiveTooltip(true));
</script>

<style scoped>
.source-status {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  width: 2.25rem;
  height: 2.25rem;
  cursor: help;
  opacity: 1;
}

.source-status--ready::before {
  width: 0.5rem;
  height: 0.5rem;
  border-radius: 50%;
  background: var(--successText);
  content: "";
}

.source-status i {
  font-size: var(--symbol-md);
}

.source-status--indexing i {
  color: var(--warningText);
  animation: source-status-spin 2s linear infinite;
}

.source-status--problem i {
  color: var(--dangerText);
}

@keyframes source-status-spin {
  to {
    rotate: -360deg;
  }
}

@media (prefers-reduced-motion: reduce) {
  .source-status--indexing i {
    animation: none;
  }
}
</style>
