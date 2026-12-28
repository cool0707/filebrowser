<template>
  <span v-if="isBlank" class="details-muted">—</span>
  <div v-else class="table-value-cell">
    <span
      :class="badgeClasses"
      @click.stop="onBadgeClick"
      @touchend.stop="onBadgeTouchEnd"
      @mouseenter="onBadgeMouseEnter"
      @mouseleave="hideTooltip"
    >{{ displayText }}</span>
  </div>
</template>

<script setup vapor>
import { computed } from "vue";
import ActivityTableValueInfo from "@/components/tools/ActivityTableValueInfo.vue";
import {
  hideInteractiveTooltip,
  onComponentTooltipClick,
  onComponentTooltipTouchEnd,
  showHoverComponentTooltip,
} from "@/utils/tooltipHelp.js";

const props = defineProps({
  value: {
    type: [String, Number],
    default: "",
  },
  display: {
    type: String,
    default: "",
  },
  label: {
    type: String,
    default: "",
  },
  tooltip: {
    type: String,
    default: "",
  },
  variant: {
    type: String,
    default: "default",
    validator: (value) => value === "default" || value === "eventType",
  },
  badgeClass: {
    type: [String, Array, Object],
    default: "",
  },
});

const isBlank = computed(() => {
  if (props.value === null || props.value === undefined) {
    return true;
  }
  if (typeof props.value === "number") {
    return false;
  }
  return String(props.value).trim() === "";
});

const displayText = computed(() => {
  if (props.display) {
    return props.display;
  }
  if (typeof props.value === "number") {
    return String(props.value);
  }
  return props.value || "";
});

const tooltipText = computed(() => props.tooltip || displayText.value);

const badgeClasses = computed(() => {
  if (props.variant === "eventType") {
    return ["event-type-badge", "border-radius", props.badgeClass].filter(Boolean);
  }
  return ["table-value-badge", "detail-badge", "border-radius"];
});

function componentPropsMatcher(localProps) {
  return localProps.label === props.label && localProps.value === tooltipText.value;
}

function showComponentTooltip(event) {
  const text = tooltipText.value;
  if (!text || !props.label) {
    return;
  }
  showHoverComponentTooltip({
    component: ActivityTableValueInfo,
    componentProps: {
      label: props.label,
      value: text,
    },
    event,
    width: "22rem",
  });
}

function onBadgeClick(event) {
  const text = tooltipText.value;
  if (!text || !props.label) {
    return;
  }
  onComponentTooltipClick(badgeTooltipOptions(event, text));
}

function onBadgeTouchEnd(event) {
  const text = tooltipText.value;
  if (!text || !props.label) {
    return;
  }
  onComponentTooltipTouchEnd(badgeTooltipOptions(event, text));
}

function badgeTooltipOptions(event, text) {
  return {
    event,
    component: ActivityTableValueInfo,
    componentProps: {
      label: props.label,
      value: text,
    },
    width: "22rem",
    propsMatcher: (props) => componentPropsMatcher(props),
  };
}

function onBadgeMouseEnter(event) {
  showComponentTooltip(event);
}

function hideTooltip() {
  hideInteractiveTooltip();
}
</script>
