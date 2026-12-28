<!-- This component taken directly from vue-simple-progress
since it didnt support Vue 3 but the component itself does
https://raw.githubusercontent.com/dzwillia/vue-simple-progress/master/src/components/Progress.vue -->
<template>
  <div class="vue-simple-progress" :style="progress_style">
    <div
      class="vue-simple-progress-text"
      :style="text_style"
      v-if="textPosition === 'middle'"
    >
      {{ displayed_text }}
    </div>

    <div v-if="valBackground !== null" class="vue-simple-progress-bar vue-simple-progress-bar-background" :style="bar_background_style"></div>
    <div class="vue-simple-progress-bar" :style="bar_style"></div>
    <div
      class="vue-simple-progress-text"
      :style="text_style"
      v-if="textPosition === 'inside'"
    >
      {{ displayed_text }}
      <HelpTooltipIcon v-if="helpText && status === 'error'" :text="helpText" />
    </div>
  </div>
</template>

<script setup vapor>
import { computed } from "vue";
import HelpTooltipIcon from "@/components/HelpTooltipIcon.vue";
import { getHumanReadableFilesize } from "@/utils/filesizes.js";
import { cappedUsagePercent } from "@/utils/progressDisplay.js";

const props = defineProps({
  val: {
    type: [Number, String],
    default: 0,
  },
  max: {
    type: [Number, String],
    default: 100,
  },
  valBackground: {
    type: [Number, String],
    default: null,
  },
  valText: {
    type: [Number, String],
    default: null,
  },
  unit: {
    type: String,
    default: "",
  },
  size: {
    type: [Number, String],
    // either a number (pixel width/height) or 'tiny', 'small',
    // 'medium', 'large', 'huge', 'massive' for common sizes
    default: "big",
  },
  bgColor: {
    type: String,
    default: "var(--surfaceSecondary)",
  },
  barColor: {
    type: String,
    default: "var(--primaryColor)",
  },
  barTransition: {
    type: String,
    default: "all 0.5s ease",
  },
  barBorderRadius: {
    type: [Number, String],
    default: null, // null = inherit --progress-bar-radius (default 8px)
  },
  spacing: {
    type: Number,
    default: 4,
  },
  text: {
    type: String,
    default: "",
  },
  textAlign: {
    type: String,
    default: "center", // 'left', 'right'
  },
  textPosition: {
    type: String,
    default: "inside", // 'bottom', 'top', 'middle', 'inside'
  },
  fontSize: {
    type: Number,
    default: 13,
  },
  textFgColor: {
    type: String,
    default: "var(--textPrimary)",
  },
  status: {
    type: String,
    default: 'default',
  },
  helpText: {
    type: String,
    default: "",
  },
});

// We're leaving this untouched as you can read in the beginning
const isNumber = (n) => {
  const num = Number(n);
  // Since 'isNaN' nd 'isFinite' are marked as unsafe. We need to do this
  // to still matching the old behavior (the styling).
  if (num === 0 && (n === null || n === '' || n === false)) return true;
  return !Number.isNaN(num) && Number.isFinite(num);
};

const isValNumeric = computed(() => isNumber(props.val));

const pct = computed(() => {
  if (!isValNumeric.value) return 100;
  if (props.max <= 0) return 0;
  const pct = (props.val / props.max) * 100;
  return Math.max(0, Math.min(pct.toFixed(2), 100));
});

const pctBackground = computed(() => {
  if (props.valBackground === null) return 0;
  if (!isNumber(props.valBackground)) return 0;
  if (props.max <= 0) return 0;
  const pct = (props.valBackground / props.max) * 100;
  return Math.max(0, Math.min(pct.toFixed(2), 100));
});

const displayed_text = computed(() => {
  // Use valText if provided (for hybrid mode text override), otherwise use val
  const displayVal = props.valText !== null ? props.valText : props.val;

  if (!isNumber(displayVal)) return displayVal;

  // Cap % like the bar fill so nested-mount indexed size > partition total
  // does not show absurd values (e.g. 1294%); keep byte sizes honest.
  const percentage = cappedUsagePercent(displayVal, props.max);

  if (props.unit === "bytes" && isNumber(displayVal)) {
    const valFormatted = getHumanReadableFilesize(displayVal);
    const maxFormatted = getHumanReadableFilesize(props.max);
    return `${valFormatted} / ${maxFormatted} (${percentage}%)`;
  }

  const unit_string = props.unit ? ` ${props.unit}` : "";
  return `${displayVal}${unit_string} / ${props.max}${unit_string} (${percentage}%)`;
});

const size_px = computed(() => {
  switch (props.size) {
    case "tiny":
      return 2;
    case "small":
      return 4;
    case "medium":
      return 8;
    case "large":
      return 10;
    case "big":
      return 16;
    case "huge":
      return 32;
    case "massive":
      return 64;
  }

  return isNumber(props.size) ? props.size : 32;
});

const text_padding = computed(() => {
  switch (props.size) {
    case "tiny":
    case "small":
    case "medium":
    case "large":
    case "big":
    case "huge":
    case "massive":
      return Math.min(Math.max(Math.ceil(size_px.value / 8), 3), 12);
  }

  return isNumber(props.spacing) ? props.spacing : 4;
});

const text_font_size = computed(() => {
  switch (props.size) {
    case "tiny":
    case "small":
    case "medium":
    case "large":
    case "big":
    case "huge":
    case "massive":
      return Math.min(Math.max(Math.ceil(size_px.value * 0.8), 11), 32);
  }

  return isNumber(props.fontSize) ? props.fontSize : 13;
});

const progress_style = computed(() => {
  const style = {
    background: props.bgColor,
    position: 'relative'
  };

  if (props.status === 'indexing') {
    style.background = 'color-mix(in srgb, var(--warning) 20%, transparent)';
  }

  if (props.textPosition === "middle" || props.textPosition === "inside") {
    style.minHeight = `${size_px.value}px`;
  }

  if (props.barBorderRadius !== null) {
    style.borderRadius = typeof props.barBorderRadius === 'number'
      ? `${props.barBorderRadius}px`
      : props.barBorderRadius;
  }

  return style;
});

const bar_style = computed(() => {
  let barColor = props.barColor;
  if (props.status === 'error') {
    barColor = 'var(--danger)';
  } else if (props.status === 'conflict') {
    barColor = 'var(--icon-orange)';
  } else if (props.status === 'disk') {
    barColor = 'var(--switchTrack)';
  }

  let percentage = pct.value >= 1 && pct.value < 7 ? 6 : pct.value;
  if (percentage < 1) {
    percentage = 0;
  }
  const style = {
    width: `${percentage}%`,
    height: `${size_px.value}px`,
    background: barColor,
    transition: props.barTransition,
    position: props.valBackground !== null ? 'relative' : undefined,
    zIndex: props.valBackground !== null ? 1 : undefined,
  };

  // Add pulse animation for indexing status
  if (props.status === 'indexing') {
    style.animation = 'progress-pulse 4s ease-in-out infinite';
    style.background = 'var(--icon-orange)';
  }

  if (props.barBorderRadius !== null) {
    style.borderRadius = typeof props.barBorderRadius === 'number'
      ? `${props.barBorderRadius}px`
      : props.barBorderRadius;
  }

  if (props.textPosition === "middle") {
    style.position = 'absolute';
    style.top = '0';
    style.height = '100%';
    style.minWidth = '1.5em';
    style.minHeight = `${size_px.value}px`;
    style.zIndex = '-1';
  }

  return style;
});

const bar_background_style = computed(() => {
  let percentage = pctBackground.value >= 1 && pctBackground.value < 7 ? 6 : pctBackground.value;
  if (percentage < 1) {
    percentage = 0;
  }
  const style = {
    width: `${percentage}%`,
    height: `${size_px.value}px`,
    background: 'var(--switchTrack)',
    transition: props.barTransition,
    position: 'absolute',
    top: '0',
    left: '0',
  };

  if (props.barBorderRadius !== null) {
    style.borderRadius = typeof props.barBorderRadius === 'number'
      ? `${props.barBorderRadius}px`
      : props.barBorderRadius;
  }

  return style;
});

const text_style = computed(() => {
  const style = {
    "color": props.textFgColor,
    "font-size": `${text_font_size.value}px`,
    "text-align": props.textAlign,
  };

  if (props.textPosition === 'inside') {
    style.position = 'absolute';
    style.left = '0';
    style.right = '0';
    style.top = '50%';
    style.transform = 'translateY(-50%)';
    style.width = '100%';
    style.padding = '0 0.5em';
    style.boxSizing = 'border-box';
    style.zIndex = props.valBackground !== null ? 2 : undefined;
  }

  if (
    props.textPosition === "top" ||
    props.textPosition === "middle"
  )
    style.paddingBottom = `${text_padding.value}px`;
  if (
    props.textPosition === "bottom" ||
    props.textPosition === "middle"
  )
    style.paddingTop = `${text_padding.value}px`;
  return style;
});
</script>

<style>
.vue-simple-progress {
  margin: var(--space-2);
  background: var(--primaryColor);
  /* Theming hooks: set on this element, an ancestor, or via :root in
     custom CSS. Defaults live in the var() fallbacks (not on the element)
     so inherited values win. --progress-bar-inner-radius defaults to the
     outer radius minus --progress-border-width, keeping a bordered track
     concentric; unbordered bars (width unset/0) get flush corners. */
  border-radius: var(--progress-bar-radius, 8px);
}

.vue-simple-progress-bar {
  border-radius: var(
    --progress-bar-inner-radius,
    calc(var(--progress-bar-radius, 8px) - var(--progress-border-width, 0px))
  );
}

.vue-simple-progress-text {
  color: var(--textPrimary);
}
</style>
