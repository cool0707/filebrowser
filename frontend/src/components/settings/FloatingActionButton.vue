<template>
  <div
    v-if="showZone"
    ref="zoneEl"
    class="fab-zone"
    :class="[`fab-zone--${position}`, { 'fab-zone--interactive': interactiveZone }]"
    :style="zoneStyle"
    @pointerenter="handleZoneEnter"
    @pointerleave="handleZoneLeave"
    @touchstart.passive="handleZoneTouch"
  ></div>

  <button
    type="button"
    class="fab-button floating"
    :class="[
      `fab-button--${position}`,
      `fab-button--${effectiveSize}`,
      `fab-button--${variant}`,
      {
        'fab-button--extended': extended,
        'fab-button--slide-in-visible': topCenterVisible,
        'fab-button--hidden': autoHide && !showButton,
      },
    ]"
    :style="buttonStyle"
    :disabled="disabled"
    :tabindex="autoHide && !showButton ? -1 : 0"
    @click="handleClick"
    @touchstart="resetButtonTimer"
    @pointerenter="setZoneActive(true, $event)"
    @pointerleave="setZoneActive(false, $event)"
    :aria-label="label"
    :title="label"
  >
    <i :class="iconOutlined ? 'material-symbols-outlined' : 'material-symbols'" :style="iconStyle">{{ icon }}</i>
    <span v-if="extended && label" class="fab-label">{{ label }}</span>
    <span v-if="badge" class="fab-badge">{{ badge }}</span>
  </button>
</template>

<script lang="ts">
import { reactive } from "vue";

const buttonGroup = new Map<string, { visible: boolean; zoneActive: boolean; timer: ReturnType<typeof setTimeout> | null }>();

function getGroupState(group: string) {
  let entry = buttonGroup.get(group);
  if (!entry) {
    entry = reactive({ visible: false, zoneActive: false, timer: null });
    buttonGroup.set(group, entry);
  }
  return entry;
}

const POSITIONS = ["top-right", "top-left", "bottom-right", "bottom-left", "top-center"] as const;
</script>

<script setup vapor lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, type PropType, useTemplateRef, watch } from "vue";
import { getters } from "@/store/index.ts";

const props = defineProps({
  icon: {
    type: String,
    default: "",
  },
  iconOutlined: {
    type: Boolean,
    default: false,
  },
  iconSize: {
    type: [Number, String],
    default: null,
  },
  extended: {
    type: Boolean,
    default: false,
  },
  badge: {
    type: [String, Number],
    default: null,
  },
  position: {
    type: String,
    default: "top-right",
    validator: (v: string) => POSITIONS.includes(v as typeof POSITIONS[number]),
  },
  positionMode: {
    type: String,
    default: "fixed",
    validator: (v: string) => ["fixed", "absolute"].includes(v),
  },
  edgeOffset: {
    type: [String, Object] as PropType<string | { top?: string; right?: string; bottom?: string; left?: string }>,
    default: null,
  },
  size: {
    type: String,
    default: "normal",
    validator: (v: string) => ["normal", "small"].includes(v),
  },
  variant: {
    type: String,
    default: "neutral",
    validator: (v: string) => ["neutral", "primary"].includes(v),
  },
  disabled: {
    type: Boolean,
    default: false,
  },
  label: {
    type: String,
    default: "",
  },
  offset: {
    type: Object as PropType<Record<string, string>>,
    default: () => ({}),
  },
  autoHide: {
    type: Boolean,
    default: true,
  },
  autoHideDelay: {
    type: Number,
    default: 3000,
  },
  zoneWidth: {
    type: String,
    default: "5em",
  },
  zoneHeight: {
    type: String,
    default: "5em",
  },
  group: {
    type: String,
    default: "",
  },
  slideIn: {
    type: Boolean,
    default: false,
  },
  /** Enable direct pointer events on the hover zone (needed over iframes e.g. OnlyOffice). */
  interactiveZone: {
    type: Boolean,
    default: false,
  },
});

const emit = defineEmits({ press: (_event: MouseEvent) => true });

const zoneEl = useTemplateRef("zoneEl");

const buttonVisible = ref(false);
const buttonZone = ref(false);
const buttonTimer = ref(null as ReturnType<typeof setTimeout> | null);
const pointerInsideZone = ref(false);
const slideInVisible = ref(false);

const effectiveSize = computed(() => props.extended ? "normal" : props.size);

const iconStyle = computed(() => {
  if (!props.iconSize) return {};
  const size = typeof props.iconSize === "number" ? `${props.iconSize}px` : props.iconSize;
  return { fontSize: size };
});

const sharedState = computed(() => props.group ? getGroupState(props.group) : null);
const isRevealed = computed(() => sharedState.value ? sharedState.value.visible : buttonVisible.value);
const isZoneActive = computed(() => sharedState.value ? sharedState.value.zoneActive : buttonZone.value);
const showZone = computed(() => props.autoHide);
const showButton = computed(() => !props.autoHide || isRevealed.value || isZoneActive.value);
const topCenterVisible = computed(() => !props.slideIn || slideInVisible.value);

const normalizedEdgeOffset = computed(() => {
  if (!props.edgeOffset) return {};
  if (typeof props.edgeOffset === "string") {
    return {
      top: props.edgeOffset,
      right: props.edgeOffset,
      bottom: props.edgeOffset,
      left: props.edgeOffset,
    };
  }
  const edge = props.edgeOffset as { top?: string; right?: string; bottom?: string; left?: string };
  const result: Record<string, string> = {};
  if (edge.top !== undefined) result.top = edge.top;
  if (edge.right !== undefined) result.right = edge.right;
  if (edge.bottom !== undefined) result.bottom = edge.bottom;
  if (edge.left !== undefined) result.left = edge.left;
  return result;
});

const buttonStyle = computed(() => {
  const style: Record<string, string> = {
    position: props.positionMode as "absolute" | "fixed",
    ...(props.offset as Record<string, string>),
    ...normalizedEdgeOffset.value,
  };

  const isLeftPositioned = props.position === "top-left" || props.position === "bottom-left";
  const pushedBySidebar = isLeftPositioned && getters.isSidebarVisible() && getters.isStickySidebar();
  if (pushedBySidebar && style.left === undefined) {
    style.left = `calc(var(--fab-edge-offset-media) + var(--sidebar-width))`;
  }

  return style;
});

const zoneStyle = computed(() => ({
  width: props.zoneWidth,
  height: props.zoneHeight,
  position: props.positionMode as "absolute" | "fixed",
}));

function isInsideZone(x: number, y: number): boolean {
  const el = zoneEl.value as HTMLElement | undefined;
  if (!el) return false;
  const rect = el.getBoundingClientRect();
  return x >= rect.left && x <= rect.right && y >= rect.top && y <= rect.bottom;
}

function handleGlobalPointerMove(event: PointerEvent) {
  if (event.pointerType !== "mouse") return;
  if (!props.autoHide) return;
  const inside = isInsideZone(event.clientX, event.clientY);
  if (inside !== pointerInsideZone.value) {
    pointerInsideZone.value = inside;
    setZoneActive(inside, event);
  } else if (inside) {
    resetButtonTimer();
  }
}

function handleGlobalTouchStart(event: TouchEvent) {
  const touch = event.touches[0];
  if (!touch) return;
  if (!props.autoHide) return;
  if (isInsideZone(touch.clientX, touch.clientY)) resetButtonTimer();
}

function setZoneActive(active: boolean, event?: PointerEvent) {
  if (event && event.pointerType !== "mouse") return;
  if (sharedState.value) {
    sharedState.value.zoneActive = active;
  } else {
    buttonZone.value = active;
  }
  if (active) resetButtonTimer();
}

function resetButtonTimer() {
  if (!props.autoHide) return;
  const shared = sharedState.value;
  if (shared) {
    shared.visible = true;
    if (shared.timer) clearTimeout(shared.timer);
    shared.timer = setTimeout(() => {
      if (!shared.zoneActive) shared.visible = false;
      shared.timer = null;
    }, props.autoHideDelay);
    return;
  }
  buttonVisible.value = true;
  if (buttonTimer.value) clearTimeout(buttonTimer.value);
  buttonTimer.value = setTimeout(() => {
    if (!buttonZone.value) buttonVisible.value = false;
    buttonTimer.value = null;
  }, props.autoHideDelay);
}

function handleClick(event: MouseEvent) {
  resetButtonTimer();
  emit("press", event);
}

function handleZoneEnter() {
  if (!props.interactiveZone) return;
  pointerInsideZone.value = true;
  if (sharedState.value) {
    sharedState.value.zoneActive = true;
  } else {
    buttonZone.value = true;
  }
  resetButtonTimer();
}

function handleZoneLeave() {
  if (!props.interactiveZone) return;
  pointerInsideZone.value = false;
  if (sharedState.value) {
    sharedState.value.zoneActive = false;
  } else {
    buttonZone.value = false;
  }
}

function handleZoneTouch() {
  if (!props.interactiveZone) return;
  resetButtonTimer();
}

watch(() => props.slideIn, (visible: boolean) => {
  if (visible) {
    slideInVisible.value = true;
  }
});

watch(() => props.autoHide, (enabled: boolean) => {
  if (enabled) {
    if (sharedState.value) {
      sharedState.value.visible = true;
    } else {
      buttonVisible.value = true;
    }
    window.addEventListener("pointermove", handleGlobalPointerMove, { passive: true });
    window.addEventListener("touchstart", handleGlobalTouchStart, { passive: true });
    resetButtonTimer();
  } else if (buttonTimer.value) {
    clearTimeout(buttonTimer.value);
    buttonTimer.value = null;
  }
});

onMounted(() => {
  if (props.slideIn) {
    requestAnimationFrame(() => {
      slideInVisible.value = true;
    });
  }
  if (props.autoHide) {
    resetButtonTimer();
    window.addEventListener("pointermove", handleGlobalPointerMove, { passive: true });
    window.addEventListener("touchstart", handleGlobalTouchStart, { passive: true });
  }
});

onBeforeUnmount(() => {
  if (buttonTimer.value) clearTimeout(buttonTimer.value);
  window.removeEventListener("pointermove", handleGlobalPointerMove);
  window.removeEventListener("touchstart", handleGlobalTouchStart);
});
</script>

<style scoped>
.fab-zone {
  pointer-events: none;
  z-index: 1000;
  background: transparent;
}

.fab-zone--interactive {
  pointer-events: auto;
  z-index: 10000;
}

.fab-zone--top-right {
  top: 4em;
  right: 0;
}

.fab-zone--top-left {
  top: 4em;
  left: 0;
}

.fab-zone--top-center {
  top: 0;
  left: 50%;
  transform: translateX(-50%);
  width: 8em !important;
}

.fab-zone--bottom-right {
  bottom: 0;
  right: 0;
}

.fab-zone--bottom-left {
  bottom: 0;
  left: 0;
}

.fab-button {
  width: var(--fab-size);
  height: var(--fab-size);
  border: var(--borderWidth) solid var(--divider);
  border-radius: 50%;
  background: var(--background);
  color: var(--textPrimary);
  cursor: pointer;
  transition:
    background-color var(--fab-transition),
    color var(--fab-transition),
    transform var(--fab-fade-transition),
    box-shadow var(--fab-transition),
    opacity var(--fab-fade-transition);
  display: flex;
  align-items: center;
  justify-content: center;
  box-shadow: var(--shadow-md);
  outline: none;
  z-index: 10001;
  opacity: 1;
}

.fab-button:not(.fab-button--primary) {
  background: var(--surfacePrimary);
}

.fab-button--neutral:hover:not(:disabled) {
  background: var(--primaryColor);
  transform: translateY(-2px) scale(1.05);
  box-shadow: var(--shadow-md);
  color: var(--onPrimary);
}

.fab-button--primary {
  background: var(--primaryColor);
  color: var(--onPrimary);
}

.fab-button--primary:hover:not(:disabled) {
  transform: translateY(-2px) scale(1.05);
  box-shadow: var(--shadow-md);
}

.fab-button:focus-visible {
  outline: 2px solid var(--primaryColor);
  outline-offset: 2px;
}

.fab-button:disabled {
  opacity: 0.5;
  cursor: not-allowed;
  pointer-events: none;
}

.fab-button:active:not(:disabled) {
  box-shadow: var(--shadow-md);
}

.fab-button i.material-symbols,
.fab-button i.material-symbols-outlined {
  font-size: var(--fab-icon-size);
  transition: transform var(--fab-transition), font-variation-settings 0.25s ease, color 0.25s ease;
}

.fab-button--neutral:hover:not(:disabled) i.material-symbols,
.fab-button--neutral:hover:not(:disabled) i.material-symbols-outlined,
.fab-button--primary:hover:not(:disabled) i.material-symbols,
.fab-button--primary:hover:not(:disabled) i.material-symbols-outlined {
  transform: scale(1.1);
}

.fab-button--hidden {
  opacity: 0;
}

.fab-button--extended {
  width: auto;
  min-width: var(--fab-size);
  padding: 0 var(--space-4);
  gap: var(--space-2);
  border-radius: calc(var(--fab-size) / 2);
}

.fab-label {
  font-size: var(--text-sm);
  font-weight: var(--weight-normal);
  line-height: 20px;
  white-space: nowrap;
}

.fab-button--small {
  width: var(--fab-size-small);
  height: var(--fab-size-small);
  min-width: var(--fab-size-small);
}

.fab-button--top-right {
  top: 80px;
  right: var(--fab-edge-offset-media);
}

.fab-button--top-left {
  top: 80px;
  left: var(--fab-edge-offset-media);
}

.fab-button--top-center {
  top: 0;
  left: 50%;
  transform: translate(-50%, -5em);
  animation: none;
  transition:
    transform var(--fab-fade-transition),
    background-color var(--fab-transition),
    color var(--fab-transition),
    box-shadow var(--fab-transition);
}

.fab-button--top-center.fab-button--slide-in-visible {
  transform: translate(-50%, 1em);
}

.fab-button--top-center.fab-button--neutral:hover:not(:disabled) {
  transform: translate(-50%, calc(1em - 2px)) scale(1.05);
}

.fab-button--top-center.fab-button--primary:hover:not(:disabled) {
  transform: translate(-50%, calc(1em - 2px)) scale(1.05);
}

.fab-button--bottom-right {
  bottom: calc(env(safe-area-inset-bottom, 0px) + var(--fab-edge-offset-media));
  right: calc(env(safe-area-inset-right, 0px) + var(--fab-edge-offset-media));
}

.fab-button--bottom-left {
  bottom: calc(env(safe-area-inset-bottom, 0px) + var(--fab-edge-offset-media));
  left: calc(env(safe-area-inset-left, 0px) + var(--fab-edge-offset-media));
}

.fab-button--slide-in {
  animation: none;
}

.fab-badge {
  position: absolute;
  top: -5px;
  right: -5px;
  background: transparent;
  color: var(--onColor);
  border-radius: 50%;
  width: 20px;
  height: 20px;
  font-size: var(--text-xs);
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: var(--weight-normal);
  text-shadow:
    var(--shadow-text);
}

@media (prefers-reduced-motion: reduce) {
  .fab-button {
    transition: background-color var(--fab-transition), color var(--fab-transition), box-shadow var(--fab-transition), opacity 0.01ms;
  }
  .fab-button--top-center {
    transition: background-color var(--fab-transition), color var(--fab-transition), box-shadow var(--fab-transition), opacity 0.01ms, transform 0.01ms;
  }
  .fab-button--top-center.fab-button--slide-in-visible {
    transform: translate(-50%, 1em);
  }
}
</style>
