<template>
  <i
    :class="[iconClasses, { 'tooltip-info-icon--pressed': pressed }]"
    :aria-label="ariaLabel || undefined"
    @click.stop="onClick"
    @touchstart.stop="onTouchStart"
    @touchend.stop="onTouchEnd"
    @touchcancel.stop="onTouchCancel"
    @mouseenter="onMouseEnter"
    @mouseleave="onMouseLeave"
  >
    {{ icon }}
  </i>
</template>

<script setup vapor>
import { computed, ref } from "vue";
import {
  onTooltipHelpClick,
  onTooltipHelpMouseEnter,
  onTooltipHelpMouseLeave,
  onTooltipHelpTouchEnd,
  useTapForTooltip,
} from "@/utils/tooltipHelp.js";

const props = defineProps({
  text: {
    type: String,
    required: true,
  },
  icon: {
    type: String,
    default: "help",
  },
  iconStyle: {
    type: String,
    default: "outlined",
    validator: (value) => value === "outlined" || value === "symbols",
  },
  iconClass: {
    type: String,
    default: "",
  },
  ariaLabel: {
    type: String,
    default: "",
  },
});

const pressed = ref(false);

const iconClasses = computed(() => [
  "no-select",
  "tooltip-info-icon",
  props.iconStyle === "symbols"
    ? "material-symbols"
    : "material-symbols-outlined",
  props.iconClass,
]);

function onClick(event) {
  onTooltipHelpClick(event, props.text);
}

function onTouchStart() {
  if (useTapForTooltip()) {
    pressed.value = true;
  }
}

function onTouchEnd(event) {
  pressed.value = false;
  onTooltipHelpTouchEnd(event, props.text);
}

function onTouchCancel() {
  pressed.value = false;
}

function onMouseEnter(event) {
  onTooltipHelpMouseEnter(event, props.text);
}

function onMouseLeave() {
  pressed.value = false;
  onTooltipHelpMouseLeave();
}
</script>
