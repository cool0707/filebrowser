<template>
  <div class="popup-preview" v-show="sourceInfo" ref="popup" :style="popupStyle"
    :class="{ 'popup-preview--3d': sourceInfo && sourceInfo.type === '3d', 'popup-preview--text': sourceInfo && sourceInfo.type === 'text' }">
    <div v-if="sourceInfo && sourceInfo.type === '3d' && sourceInfo.fbdata" class="popup-preview__3d">
      <ThreeJs
        :key="sourceInfo.path"
        :fbdata="sourceInfo.fbdata"
        :is-thumbnail="true"
      />
    </div>
    <div v-else-if="sourceInfo && sourceInfo.type === 'text' && sourceInfo.textUrl" class="popup-preview__text">
      <TextPreview
        :key="sourceInfo.path"
        :url="sourceInfo.textUrl"
        :modified="sourceInfo.modified"
        @load-error="onTextError"
      />
    </div>
    <img v-else-if="sourceInfo?.url" :src="sourceInfo.url" :alt="t('profileSettings.popupPreview')" @load="onImageLoad" />
  </div>
</template>

<script setup vapor>
import { computed, nextTick, onBeforeUnmount, onMounted, ref, useTemplateRef, watch } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { createAsyncComponent } from "@/utils/asyncComponent.js";
import { state, getters, mutations } from "@/store/index.ts";
import { setImageLoaded } from "@/utils/cache/imageCache.ts";

const ThreeJs = createAsyncComponent(() => import('@/views/files/ThreeJs.vue'));
const TextPreview = createAsyncComponent(() => import('@/components/files/TextPreview.vue'));

const { t } = useI18n();
const popupRef = useTemplateRef("popup");

const popupStyle = ref({
  top: "0px",
  left: "0px",
});
const cursorX = ref(0);
const cursorY = ref(0);
const rafId = ref(null);

const sourceInfo = computed(() => {
  if (state.multiple) {
    return false;
  }
  return state.popupPreviewSourceInfo;
});

function onTextError() {
  // Nothing to show if the text preview failed, so close the popup.
  mutations.setPopupPreview(null);
}

async function onImageLoad() {
  if (!sourceInfo.value || sourceInfo.value.type === "3d") return;
  const { source, path, size, url, modified } = sourceInfo.value;
  // images in motion aren't from the own item image so they're not cached
  if (!url.includes("atPercentage")) {
    setImageLoaded(source, path, size, modified, url);
  }
  if (!getters.isMobile()) {
    await nextTick();
    positionPopup();
  }
}

function updateCursorPosition(event) {
  cursorX.value = event.clientX;
  cursorY.value = event.clientY;
  if (!sourceInfo.value || getters.isMobile() || rafId.value !== null) return;
  rafId.value = requestAnimationFrame(() => {
    rafId.value = null;
    positionPopup();
  });
}

function applyPopupStyle(next) {
  const current = popupStyle.value;
  const nextKeys = Object.keys(next);
  if (nextKeys.length === Object.keys(current).length && nextKeys.every((k) => current[k] === next[k])) {
    return;
  }
  popupStyle.value = next;
}

function positionPopup() {
  if (!sourceInfo.value) return;
  const popup = popupRef.value;
  if (!popup) return;

  const { innerWidth, innerHeight } = window;
  // 3D and text popups have fixed dimensions; img popup sizes to content
  const size3d = 512;
  const hasFixedSize = sourceInfo.value.type === "3d" || sourceInfo.value.type === "text";
  const width = popup.offsetWidth || (hasFixedSize ? size3d : 0);
  const height = popup.offsetHeight || (hasFixedSize ? size3d : 0);
  const padding = 10;

  const minLeft = getters.isSidebarVisible() ? 320 : padding;
  const minTop = padding + 100;

  if (getters.isMobile()) {
    applyPopupStyle({
      top: "50%",
      left: "5%",
      right: "5%",
      margin: "0 auto",
      "max-width": "90vw",
      "max-height": "75vh",
      transform: "translate(0, -50%)",
    });
    return;
  }

  // Keep popup in frame: right/bottom bounds (padding from edges)
  const maxLeft = innerWidth - width - padding;
  const maxTop = innerHeight - height - padding;

  // Position near cursor (prefer center horizontally)
  let left = cursorX.value - width / 2;
  left = Math.max(minLeft, Math.min(left, maxLeft));
  // If that would push popup off the right, prefer staying in frame
  if (left + width > innerWidth - padding) {
    left = Math.max(padding, innerWidth - width - padding);
  }

  // Prefer below or above cursor based on Y position
  let top;
  const isBottomHalf = cursorY.value > innerHeight / 2;

  if (isBottomHalf) {
    top = cursorY.value - height - padding;
  } else {
    top = cursorY.value + padding;
  }
  // Clamp top so popup stays fully in frame (padding on top and bottom)
  top = Math.max(minTop, Math.min(top, maxTop));
  if (top + height > innerHeight - padding) {
    top = Math.max(padding, innerHeight - height - padding);
  }

  const maxW = Math.min(innerWidth - padding * 2, innerWidth * 0.5);
  const maxH = innerHeight - padding * 2;
  applyPopupStyle({
    top: `${top}px`,
    left: `${left}px`,
    "max-width": `${maxW}px`,
    "max-height": `${maxH}px`,
    transform: "none",
  });
}

watch(sourceInfo, async (newVal) => {
  if (newVal) {
    await nextTick();
    positionPopup();
  }
});

onMounted(() => {
  window.addEventListener("mousemove", updateCursorPosition);
});

onBeforeUnmount(() => {
  window.removeEventListener("mousemove", updateCursorPosition);
  if (rafId.value !== null) {
    cancelAnimationFrame(rafId.value);
    rafId.value = null;
  }
});
</script>

<style scoped>
.popup-preview {
  position: fixed;
  pointer-events: none;
  border-radius: var(--radius-md);
  border-style: solid;
  border-width: 0.2em;
  box-shadow: var(--shadow-md);
  border-color: var(--primaryColor);
  overflow: hidden;
  z-index: 1000;
  transition: top 0.3s ease-in-out, left 0.3s ease-in-out, right 0.3s ease-in-out,
    margin 0.3s ease-in-out, max-width 0.3s ease-in-out, max-height 0.3s ease-in-out,
    transform 0.3s ease-in-out;
  background: var(--surfaceSecondary);
  display: flex;
  align-items: center;
  justify-content: center;
  /* Fallback if JS hasn't set max dimensions yet */
  max-width: 50vw;
  max-height: 85vh;
}

.popup-preview--3d .popup-preview__3d {
  width: 512px;
  height: 512px;
  min-width: 512px;
  min-height: 512px;
}

.popup-preview__3d :deep(.threejs-viewer) {
  width: 100%;
  height: 100%;
  min-width: 512px;
  min-height: 512px;
}

/* Text popup: a fixed-size page, scaled down on small screens */
.popup-preview--text {
  background: var(--surfacePrimary);
}

/* Square frame, so the preview keeps one shape whatever the content */
.popup-preview__text {
  width: min(512px, 45vw, 75vh);
  height: min(512px, 45vw, 75vh);
}

.popup-preview img {
  pointer-events: none;
  max-width: 100%;
  max-height: 100%;
  width: auto;
  height: auto;
  object-fit: contain;
  display: block;
}
</style>
