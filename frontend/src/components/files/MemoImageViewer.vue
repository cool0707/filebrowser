<template>
  <Teleport to="body">
    <div class="image-viewer no-select" role="dialog" aria-modal="true" :aria-label="t('general.preview', { suffix: '' })">
      <div class="image-viewer-bar">
        <button type="button" class="action image-viewer-button" data-action="close-image" :title="t('general.close', { suffix: '' })" :aria-label="t('general.close', { suffix: '' })" @click="emit('close')">
          <i class="material-symbols">arrow_back</i>
        </button>
        <span class="image-viewer-count">{{ index + 1 }}/{{ images.length }}</span>
        <button type="button" class="action image-viewer-button" data-action="image-menu" aria-haspopup="menu" :title="t('editor.md.moreOptions')" :aria-label="t('editor.md.moreOptions')" @click="onMenuButton">
          <i class="material-symbols">more_vert</i>
        </button>
      </div>
      <div
        ref="stage"
        class="image-viewer-stage"
        @pointerdown="onPointerDown"
        @pointermove="onPointerMove"
        @pointerup="onPointerUp"
        @pointercancel="onPointerCancel"
        @wheel.prevent="onWheel"
        @contextmenu="trigger.onContextMenu"
        @touchstart="trigger.onTouchStart"
        @touchmove.prevent="trigger.onTouchMove"
        @touchend="trigger.cancel"
        @touchcancel="trigger.cancel"
      >
        <img
          ref="picture"
          :src="current?.src"
          alt=""
          draggable="false"
          :class="{ settling: !touching }"
          :style="{ transform: `translate(${zoom.x + drag.x}px, ${zoom.y + drag.y}px) scale(${zoom.scale})` }"
        />
      </div>
    </div>
  </Teleport>
</template>

<script setup vapor lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, useTemplateRef, watch } from "vue";
import { useImageMenuTrigger } from "@/composables/useImageMenuTrigger.ts";
import { useI18n } from "@/i18n/index.ts";
import { getters } from "@/store/index.ts";
import {
  DOUBLE_TAP_ZOOM,
  distance,
  keepInStage,
  middle,
  NO_ZOOM,
  type Point,
  zoomAt,
  type ZoomState,
} from "@/utils/imageZoom.ts";

const props = defineProps<{
  images: { name: string; src: string }[];
  /** Name of the image that is shown */
  name: string;
  /** A menu is open above it and gets the keys */
  covered?: boolean;
}>();

const emit = defineEmits<{
  close: [];
  show: [name: string];
  menu: [at: { name: string; x: number; y: number }];
}>();

defineOptions({ name: "MemoImageViewer" });

const { t } = useI18n();

const SWIPE_DISTANCE = 70;
const DOUBLE_TAP_MS = 300;
const TAP_TOLERANCE = 12;

const stage = useTemplateRef<HTMLElement>("stage");
const picture = useTemplateRef<HTMLImageElement>("picture");
const zoom = ref<ZoomState>(NO_ZOOM);
/** Movement of a swipe to the next image, or down to close */
const drag = ref<Point>({ x: 0, y: 0 });
const touching = ref(false);

const pointers = new Map<number, Point>();
let start: Point | null = null;
let wasPinch = false;
let lastTap: (Point & { time: number }) | null = null;

const index = computed(() => Math.max(0, props.images.findIndex((image) => image.name === props.name)));
const current = computed(() => props.images[index.value]);

const trigger = useImageMenuTrigger((_target, x, y) => {
  if (!current.value) return false;
  emit("menu", { name: current.value.name, x, y });
  return true;
});

function within(state: ZoomState): ZoomState {
  if (!picture.value || !stage.value) return state;
  return keepInStage(
    state,
    { width: picture.value.offsetWidth, height: picture.value.offsetHeight },
    { width: stage.value.clientWidth, height: stage.value.clientHeight },
  );
}

/** Position relative to the middle of the stage */
function pointOf(event: MouseEvent): Point {
  const box = (stage.value as HTMLElement).getBoundingClientRect();
  return { x: event.clientX - box.left - box.width / 2, y: event.clientY - box.top - box.height / 2 };
}

function showNext(step: number) {
  const next = props.images[index.value + step];
  if (next) emit("show", next.name);
}

function onMenuButton(event: MouseEvent) {
  const box = (event.currentTarget as HTMLElement).getBoundingClientRect();
  if (current.value) emit("menu", { name: current.value.name, x: box.right, y: box.bottom });
}

function onPointerDown(event: PointerEvent) {
  if (event.pointerType === "mouse" && event.button !== 0) return;
  stage.value?.setPointerCapture(event.pointerId);
  const point = pointOf(event);
  if (pointers.size === 0) {
    start = point;
    wasPinch = false;
  }
  pointers.set(event.pointerId, point);
  if (pointers.size > 1) {
    wasPinch = true;
    drag.value = { x: 0, y: 0 };
  }
  touching.value = true;
}

function onPointerMove(event: PointerEvent) {
  const before = pointers.get(event.pointerId);
  if (!before || pointers.size > 2) return;
  const now = pointOf(event);
  const other = [...pointers].find(([id]) => id !== event.pointerId)?.[1];
  pointers.set(event.pointerId, now);
  if (other) {
    const from = middle(before, other);
    const to = middle(now, other);
    const next = zoomAt(zoom.value, (zoom.value.scale * distance(now, other)) / Math.max(1, distance(before, other)), from);
    zoom.value = within({ ...next, x: next.x + to.x - from.x, y: next.y + to.y - from.y });
  } else if (zoom.value.scale > 1) {
    zoom.value = within({ ...zoom.value, x: zoom.value.x + now.x - before.x, y: zoom.value.y + now.y - before.y });
  } else if (!wasPinch && start) {
    const x = now.x - start.x;
    const y = now.y - start.y;
    drag.value = Math.abs(x) > Math.abs(y) ? { x, y: 0 } : { x: 0, y: Math.max(0, y) };
  }
}

function endTouch(event: PointerEvent): boolean {
  if (!pointers.delete(event.pointerId) || pointers.size > 0) return false;
  touching.value = false;
  return true;
}

function onPointerUp(event: PointerEvent) {
  if (!endTouch(event) || wasPinch || !start) return;
  const { x, y } = drag.value;
  drag.value = { x: 0, y: 0 };
  if (y > SWIPE_DISTANCE) emit("close");
  else if (Math.abs(x) > SWIPE_DISTANCE) showNext(x < 0 ? 1 : -1);

  const point = pointOf(event);
  if (distance(point, start) > TAP_TOLERANCE) return;
  const time = event.timeStamp;
  if (lastTap && time - lastTap.time < DOUBLE_TAP_MS && distance(point, lastTap) < TAP_TOLERANCE * 2) {
    zoom.value = zoom.value.scale > 1 ? NO_ZOOM : within(zoomAt(zoom.value, DOUBLE_TAP_ZOOM, point));
    lastTap = null;
  } else {
    lastTap = { ...point, time };
  }
}

function onPointerCancel(event: PointerEvent) {
  endTouch(event);
  drag.value = { x: 0, y: 0 };
}

function onWheel(event: WheelEvent) {
  zoom.value = within(zoomAt(zoom.value, zoom.value.scale * Math.exp(-event.deltaY * 0.002), pointOf(event)));
}

function onKeydown(event: KeyboardEvent) {
  if (props.covered || getters.currentPromptName()) return;
  if (event.key === "Escape") emit("close");
  else if (event.key === "ArrowLeft") showNext(-1);
  else if (event.key === "ArrowRight") showNext(1);
  else return;
  event.preventDefault();
  event.stopImmediatePropagation();
}

function onResize() {
  zoom.value = within(zoom.value);
}

watch(() => props.name, () => {
  zoom.value = NO_ZOOM;
});

onMounted(() => {
  window.addEventListener("keydown", onKeydown, true);
  window.addEventListener("resize", onResize);
});

onBeforeUnmount(() => {
  trigger.cancel();
  window.removeEventListener("keydown", onKeydown, true);
  window.removeEventListener("resize", onResize);
});
</script>

<style scoped>
/* Dark in both themes, like other places that show a picture alone */
.image-viewer {
  position: fixed;
  inset: 0;
  z-index: 5;
  display: flex;
  flex-direction: column;
  /* design-allow: a picture alone is on black in both themes */
  background: #000;
  color: var(--onColor);
}

.image-viewer-bar {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  gap: var(--space-3);
  padding: var(--space-2);
}

.image-viewer-button {
  width: 2.75rem;
  height: 2.75rem;
  color: inherit;
}

.image-viewer-count {
  flex: 1;
  font-size: var(--text-lg);
}

.image-viewer-stage {
  display: flex;
  flex: 1;
  align-items: center;
  justify-content: center;
  min-height: 0;
  overflow: hidden;
  touch-action: none;
}

.image-viewer-stage img {
  max-width: 100%;
  max-height: 100%;
  -webkit-touch-callout: none;
}

.image-viewer-stage img.settling {
  transition: transform 0.2s ease-out;
}
</style>
