<template>
  <div class="image-ex-container" ref="container" @touchstart="touchStart" @touchmove.prevent="touchMove" @touchend="touchEnd" @dblclick="zoomAuto"
    @mousedown="mousedownStart" @mousemove="mouseMove" @mouseup="mouseUp" @wheel="wheelMove">
    <!-- Thumbnail placeholder (shown while full image loads, only if cached thumbnail exists) -->
    <img
      v-if="thumbnailSrc && !fullImageLoaded && !isTiff"
      :src="thumbnailSrc"
      class="image-ex-img"
      aria-hidden="true"
    />

    <!-- Loading spinner overlay (shown while full image loads) -->
    <div v-if="!fullImageLoaded" class="image-loading-overlay">
      <LoadingSpinner size="medium" />
    </div>

    <!-- Full image:
         - Always loading in background via JavaScript
         - Hidden until loaded if thumbnail exists, otherwise visible for progressive loading -->
    <img
      v-if="!isTiff"
      class="image-ex-img"
      ref="imgex"
      @load="onLoad"
      @error="onImageError"
      :style="{ display: (thumbnailSrc && !fullImageLoaded) ? 'none' : 'block' }"
      aria-hidden="true"
    />
    <canvas
      v-else
      ref="imgex"
      class="image-ex-img"
      :style="{ display: (thumbnailSrc && !fullImageLoaded) ? 'none' : 'block' }"
    ></canvas>
  </div>
</template>

<script setup vapor>
import { computed, nextTick, onBeforeUnmount, onMounted, ref, useTemplateRef, watch } from "vue";
import LoadingSpinner from "@/components/LoadingSpinner.vue";
import { notify } from "@/notify/index.ts";
import { getters, mutations, state } from "@/store/index.ts";
import { acquireBestCachedThumbnailBlob, getBestCachedImage, releaseThumbnailBlob } from "@/utils/cache/imageCache.ts";
import { isRawImageMimeType } from "@/utils/mimetype.js";
import { resourcesApi } from "@/api/index.js";
import { refreshViewToken, requestViewIdentity } from "@/api/viewToken.js";
import throttle from "@/utils/throttle.js";

const props = defineProps({
  src: {
    type: String,
    default: null,
  },
});

const emit = defineEmits({
  "navigate-previous": () => true,
  "navigate-next": () => true,
  "close-preview": () => true,
});

const containerRef = useTemplateRef("container");
const imgexRef = useTemplateRef("imgex");

const thumbBlobKey = ref(null); // only read in lifecycle/sync code, never during render
const moveDisabledTime = ref(200);
const classList = ref([]);
const zoomStep = ref(0.25);
const scale = ref(1);
const lastX = ref(null);
const lastY = ref(null);
const inDrag = ref(false);
const touches = ref(0);
const lastTouchDistance = ref(0);
const moveDisabled = ref(false);
const disabledTimer = ref(null);
const imageLoaded = ref(false);
const fullImageLoaded = ref(false);
const loadTimeout = ref(null);
const position = ref({
  center: { x: 0, y: 0 },
  relative: { x: 0, y: 0 },
});
const maxScale = ref(4);
const minScale = ref(1);
const isTiff = ref(false);
// Full-frame edge gestures (touch + mouse), zoom scale === 1 only
const edgeKind = ref(null); // null | 'horizontal' | 'vertical-dismiss'
const edgeGestureActive = ref(false); // true only when this touch started at scale 1
const edgeStartX = ref(0);
const edgeStartY = ref(0);
const edgeStartClientX = ref(0);
const edgeDx = ref(0);
const edgeDy = ref(0);
const dragOffsetX = ref(0);
const dragOffsetY = ref(0);
const gestureDecided = ref(false);
const gestureSnapBack = ref(false);
const edgeMouseActive = ref(false);
const showNavHint = ref(false);
const navHintDir = ref('next'); // 'prev' | 'next' — chevrons match nextPrevious.vue
const showDismissHint = ref(false);
const dismissFlashActive = ref(false);
const edgeHintPx = ref(44);
const edgeCommitX = ref(130);
const edgeCommitY = ref(110);
const edgeRubberMax = ref(100);
const pinchActive = ref(false);
const viewTokenRetried = ref(false);
const thumbBlobUrl = ref(null); // blob of the cached thumbnail
const zoomTapStartX = ref(0);
const zoomTapStartY = ref(0);
const zoomTapMoved = ref(false);
const zoomTapToggleTimer = ref(null);
const zoomMouseMoved = ref(false);
const zoomMouseStartX = ref(0);
const zoomMouseStartY = ref(0);

const source = computed(() => state.req?.source);
const path = computed(() => state.req?.path);

const isHeicOrHeif = computed(() => {
  const type = state.req?.type;
  return type === "image/heic" || type === "image/heif";
});

/** Full-resolution source for the viewer (Safari HEIC/HEIF uses the native file, not size=original). */
const fullImageSrc = computed(() => {
  if (!isHeicOrHeif.value || !state.isSafari || !state.req) {
    return props.src;
  }
  const viewToken = state.req.viewToken;
  const typeHint = state.req.type || state.req.name;
  if (getters.isShare()) {
    return resourcesApi.getViewURL(
      state.req.source,
      state.req.path,
      viewToken,
      {
        path: state.shareInfo.subPath,
        hash: state.shareInfo.hash,
      },
      false,
      typeHint,
    );
  }
  return resourcesApi.getViewURL(
    state.req.source,
    state.req.path,
    viewToken,
    null,
    false,
    typeHint,
  );
});

// Cached preview thumbs (from listing's preview API) shown while the full image loads.
const thumbnailLookup = computed(() => {
  if (!state?.req) {
    return null;
  }
  if (!path.value || !state.req.hasPreview) {
    return null;
  }
  const skipHeicThumbnail = isHeicOrHeif.value && !state.isSafari && state.req.hasPreview;
  const skipRawThumbnail = isRawImageMimeType(state.req?.type);
  if (skipHeicThumbnail || skipRawThumbnail) {
    return null;
  }
  // For shares, use shareInfo.hash as the source; otherwise use this.source
  const localSource = getters.isShare() ? state.shareInfo?.hash : source.value;
  return { source: localSource, path: path.value, modified: state.req?.modified };
});

const cachedThumbnailUrl = computed(() => {
  const lookup = thumbnailLookup.value;
  return lookup ? getBestCachedImage(lookup.source, lookup.path, lookup.modified) : null;
});

// Prefer the blob over the URL
const thumbnailSrc = computed(() => thumbBlobUrl.value || cachedThumbnailUrl.value);

const navigationGestureAllowed = computed(() => state.navigation.enabled && getters.currentPrompt() === null);
const hasImagePrevious = computed(() => navigationGestureAllowed.value && state.navigation.previousLink !== '');
const hasImageNext = computed(() => navigationGestureAllowed.value && state.navigation.nextLink !== '');

const navPrevCommitReady = computed(() => {
  const ax = Math.abs(edgeDx.value);
  const ay = Math.abs(edgeDy.value);
  return (
    hasImagePrevious.value &&
    edgeDx.value >= edgeCommitX.value &&
    ax >= ay
  );
});

const navNextCommitReady = computed(() => {
  const ax = Math.abs(edgeDx.value);
  const ay = Math.abs(edgeDy.value);
  return (
    hasImageNext.value &&
    edgeDx.value <= -edgeCommitX.value &&
    ax >= ay
  );
});

const dismissCommitReady = computed(() => {
  const ax = Math.abs(edgeDx.value);
  const ay = Math.abs(edgeDy.value);
  return edgeDy.value >= edgeCommitY.value && ay >= ax;
});

const onResize = throttle(() => {
  if (imageLoaded.value) {
    setCenter();
  }
}, 100);

function dropThumbnailBlob() {
  if (thumbBlobKey.value) {
    releaseThumbnailBlob(thumbBlobKey.value);
    thumbBlobKey.value = null;
  }
  thumbBlobUrl.value = null;
}

/** Takes the cached thumbnail blob for the current image, if one is still held. */
function syncThumbnailBlob() {
  dropThumbnailBlob();
  const lookup = thumbnailLookup.value;
  if (!lookup) {
    return;
  }
  const hit = acquireBestCachedThumbnailBlob(lookup.source, lookup.path, lookup.modified);
  if (hit) {
    thumbBlobKey.value = hit.key;
    thumbBlobUrl.value = hit.blobUrl;
  }
}

function syncNavigationGestureHintToStore() {
  let kind = null;
  let commitReady = false;
  let flashClose = false;
  if (dismissFlashActive.value) {
    kind = 'close';
    commitReady = dismissCommitReady.value;
    flashClose = true;
  } else if (showDismissHint.value) {
    kind = 'close';
    commitReady = dismissCommitReady.value;
  } else if (showNavHint.value && navHintDir.value === 'prev' && hasImagePrevious.value) {
    kind = 'previous';
    commitReady = navPrevCommitReady.value;
  } else if (showNavHint.value && navHintDir.value === 'next' && hasImageNext.value) {
    kind = 'next';
    commitReady = navNextCommitReady.value;
  }
  mutations.setNavigationGestureHint({ kind, commitReady, flashClose });
}

function cancelZoomTapNavToggle() {
  if (zoomTapToggleTimer.value) {
    clearTimeout(zoomTapToggleTimer.value);
    zoomTapToggleTimer.value = null;
  }
}

function scheduleZoomTapNavToggle() {
  cancelZoomTapNavToggle();
  zoomTapToggleTimer.value = setTimeout(() => {
    zoomTapToggleTimer.value = null;
    if (navigationGestureAllowed.value) {
      mutations.toggleNavigationChrome();
    }
  }, 300);
}

function tryToggleNavOnZoomedTap(startX, startY, endX, endY) {
  const ax = Math.abs(endX - startX);
  const ay = Math.abs(endY - startY);
  if (ax < edgeHintPx.value && ay < edgeHintPx.value) {
    scheduleZoomTapNavToggle();
  }
}

async function loadFullImage() {
  const fullSrc = fullImageSrc.value;
  if (!fullSrc) return;
  mutations.setLoading("preview-img", true);

  // Set src directly via JavaScript to avoid Vue's HTML entity encoding in template bindings
  // Vue HTML-encodes & to &amp; when using :src="src" in templates
  await nextTick();
  if (imgexRef.value && 'src' in imgexRef.value) {
    // Decode any HTML entities (Vue shouldn't encode props, but decode just in case)
    const cleanSrc = String(fullSrc).replace(/&amp;/g, '&');
    imgexRef.value.src = cleanSrc;
  }
}

function onLoad() {
  // Step 3: Real image loaded - hide thumbnail and show image
  imageLoaded.value = true;
  fullImageLoaded.value = true;
  dropThumbnailBlob();
  // Clear the timeout if image loaded successfully
  if (loadTimeout.value) {
    clearTimeout(loadTimeout.value);
    loadTimeout.value = null;
  }
  mutations.setLoading("preview-img", false);
  // fullImageLoaded flips display from none → block via :style. Vue hasn't
  // updated the DOM yet, so setCenter() in the same tick sees clientWidth/Height 0.
  // Defer until after layout so centering / transform apply correctly.
  scheduleSetCenter();
}

function onImageError(event) {
  const img = event.target;
  const actualSrc = img?.src || '';

  // If the error is due to &amp; in URL, try to fix it
  if (actualSrc?.includes('&amp;')) {
    const fixedSrc = actualSrc.replace(/&amp;/g, '&');
    if (img) {
      img.src = fixedSrc;
      return; // Let it retry with fixed URL
    }
  }

  if (!viewTokenRetried.value && state.req?.source) {
    viewTokenRetried.value = true;
    const viewIdentity = requestViewIdentity(state.req);
    void refreshViewToken(state.req.source, state.req.viewToken)
      .then((data) => {
        if (requestViewIdentity(state.req) === viewIdentity) {
          mutations.setRequestViewToken(data.viewToken);
        }
      })
      .catch(() => {
        finishImageError(img);
      });
    return;
  }

  finishImageError(img);
}

function finishImageError(img) {
  imageLoaded.value = true;
  fullImageLoaded.value = true;
  mutations.setLoading("preview-img", false);
  if (img) {
    img.style.display = 'block';
  }
  scheduleSetCenter();
}

function checkIfTiff(src) {
  const sufs = ["tif", "tiff", "dng", "cr2", "nef"];
  const suff = src.split(".").pop().toLowerCase();
  return sufs.includes(suff);
}

async function decodeTiff(src) {
  try {
    const response = await fetch(src);
    if (!response.ok) {
      throw new Error("Network response was not ok");
    }
    const blob = await response.blob();
    const imgex = imgexRef.value;
    if (imgex) {
      imgex.src = URL.createObjectURL(blob);
      imgex.onload = () => URL.revokeObjectURL(imgex.src);
    }
  } catch (_e) {
    notify.showError("Error decoding TIFF");
  }
}

function onMouseUp() {
  inDrag.value = false;
}

async function scheduleSetCenter() {
  await nextTick();
  requestAnimationFrame(() => {
    setCenter();
    const img = imgexRef.value;
    const container = containerRef.value;
    if (
      img &&
      fullImageLoaded.value &&
      (!img.clientWidth || !img.clientHeight)
    ) {
      requestAnimationFrame(() => setCenter());
    }
    // Force layout + compositor to pick up the decoded bitmap. Without this,
    // WebKit/Blink sometimes leave the promoted layer black until display/position
    // is toggled in DevTools or the window is resized.
    requestAnimationFrame(() => {
      if (!img || !fullImageLoaded.value) {
        return;
      }
      void container?.offsetHeight;
      void img.offsetHeight;
      const prevOp = img.style.opacity;
      img.style.opacity = '0.9999';
      requestAnimationFrame(() => {
        img.style.opacity = prevOp;
      });
    });
  });
}

function rubberband(value, max) {
  const sign = value < 0 ? -1 : 1;
  const a = Math.abs(value);
  if (a <= max) {
    return value;
  }
  return sign * (max + (a - max) * 0.32);
}

function applyImgTransform() {
  const img = imgexRef.value;
  if (!img) {
    return;
  }
  const transition = gestureSnapBack.value
    ? 'transform 0.22s cubic-bezier(0.32, 0.72, 0, 1)'
    : 'none';
  img.style.transition = transition;
  if (scale.value === 1) {
    img.style.transform = `translate3d(calc(-50% + ${dragOffsetX.value}px), calc(-50% + ${dragOffsetY.value}px), 0) scale(1)`;
  } else {
    const { x: rx, y: ry } = position.value.relative;
    img.style.transform = `translate3d(calc(-50% + ${rx}px), calc(-50% + ${ry}px), 0) scale(${scale.value})`;
  }
}

function decideEdgeKind() {
  if (edgeKind.value) {
    return;
  }
  const ax = Math.abs(edgeDx.value);
  const ay = Math.abs(edgeDy.value);
  if (ax < 12 && ay < 12) {
    return;
  }
  if (edgeDy.value > ax * 1.12 && edgeDy.value > 14) {
    edgeKind.value = 'vertical-dismiss';
    gestureDecided.value = true;
  } else if (ax > ay * 1.12 && ax > 14) {
    edgeKind.value = 'horizontal';
    gestureDecided.value = true;
  }
}

function applyEdgeVisuals() {
  const ax = Math.abs(edgeDx.value);
  const ay = Math.abs(edgeDy.value);
  dragOffsetX.value = 0;
  dragOffsetY.value = 0;
  showNavHint.value = false;
  showDismissHint.value = false;
  // Until the direction is decided, follow the one the pointer went furthest in
  const horizontal = edgeKind.value ? edgeKind.value === 'horizontal' : ax > ay;
  const moved = edgeKind.value || ax > 8 || ay > 8;
  if (moved && horizontal) {
    dragOffsetX.value = rubberband(edgeDx.value, edgeRubberMax.value);
    navHintDir.value = edgeDx.value > 0 ? 'prev' : 'next';
    const canGo = navHintDir.value === 'prev' ? hasImagePrevious.value : hasImageNext.value;
    showNavHint.value = canGo && ax >= edgeHintPx.value;
  } else if (moved) {
    dragOffsetY.value = rubberband(Math.max(edgeDy.value, 0), edgeRubberMax.value);
    showDismissHint.value = edgeDy.value >= edgeHintPx.value;
  }
  applyImgTransform();
  syncNavigationGestureHintToStore();
}

function snapBackEdgeGesture() {
  gestureSnapBack.value = true;
  dragOffsetX.value = 0;
  dragOffsetY.value = 0;
  showNavHint.value = false;
  showDismissHint.value = false;
  edgeKind.value = null;
  gestureDecided.value = false;
  edgeDx.value = 0;
  edgeDy.value = 0;
  applyImgTransform();
  mutations.setNavigationGestureHint({});
  setTimeout(() => {
    gestureSnapBack.value = false;
    applyImgTransform();
  }, 240);
}

function resetEdgeGestureImmediate() {
  edgeKind.value = null;
  edgeGestureActive.value = false;
  gestureDecided.value = false;
  edgeDx.value = 0;
  edgeDy.value = 0;
  dragOffsetX.value = 0;
  dragOffsetY.value = 0;
  showNavHint.value = false;
  showDismissHint.value = false;
  gestureSnapBack.value = false;
  dismissFlashActive.value = false;
  mutations.setNavigationGestureHint({});
}

function finishEdgeGesture() {
  if (scale.value !== 1) {
    resetEdgeGestureImmediate();
    applyImgTransform();
    return;
  }
  let kind = edgeKind.value;
  if (!kind) {
    const ax = Math.abs(edgeDx.value);
    const ay = Math.abs(edgeDy.value);
    if (ax < edgeHintPx.value && ay < edgeHintPx.value) {
      if (navigationGestureAllowed.value) {
        mutations.toggleNavigationChrome();
      }
      snapBackEdgeGesture();
      return;
    }
    kind = ax >= ay ? 'horizontal' : 'vertical-dismiss';
  }
  if (kind === 'horizontal') {
    if (edgeDx.value >= edgeCommitX.value && hasImagePrevious.value) {
      emit('navigate-previous');
      resetEdgeGestureImmediate();
      applyImgTransform();
      return;
    }
    if (edgeDx.value <= -edgeCommitX.value && hasImageNext.value) {
      emit('navigate-next');
      resetEdgeGestureImmediate();
      applyImgTransform();
      return;
    }
  } else if (kind === 'vertical-dismiss') {
    if (edgeDy.value >= edgeCommitY.value) {
      dismissFlashActive.value = true;
      showDismissHint.value = true;
      dragOffsetX.value = 0;
      dragOffsetY.value = 0;
      edgeKind.value = null;
      gestureDecided.value = false;
      applyImgTransform();
      syncNavigationGestureHintToStore();
      setTimeout(() => {
        emit('close-preview');
      }, 120);
      setTimeout(() => {
        dismissFlashActive.value = false;
        showDismissHint.value = false;
        mutations.setNavigationGestureHint({});
      }, 420);
      return;
    }
  }
  snapBackEdgeGesture();
}

function teardownEdgeMouseListeners() {
  document.removeEventListener('mousemove', onEdgeMouseMove, true);
  document.removeEventListener('mouseup', onEdgeMouseUp, true);
  edgeMouseActive.value = false;
}

function onEdgeMouseMove(event) {
  if (!edgeMouseActive.value || scale.value !== 1) {
    return;
  }
  edgeDx.value = event.clientX - edgeStartX.value;
  edgeDy.value = event.clientY - edgeStartY.value;
  decideEdgeKind();
  applyEdgeVisuals();
  event.preventDefault();
}

function onEdgeMouseUp(event) {
  if (!edgeMouseActive.value) {
    return;
  }
  teardownEdgeMouseListeners();
  edgeDx.value = event.clientX - edgeStartX.value;
  edgeDy.value = event.clientY - edgeStartY.value;
  finishEdgeGesture();
  event.preventDefault();
}

function setCenter() {
  const container = containerRef.value;
  const img = imgexRef.value;
  if (!container || !img?.clientWidth || !img?.clientHeight) {
    return;
  }
  position.value.relative = { x: 0, y: 0 };
  position.value.center.x = Math.floor((container.clientWidth - img.clientWidth) / 2);
  position.value.center.y = Math.floor((container.clientHeight - img.clientHeight) / 2);
  resetEdgeGestureImmediate();
  applyImgTransform();
}

function mousedownStart(event) {
  if (event.button !== 0) return;
  if (scale.value === 1) {
    teardownEdgeMouseListeners();
    edgeMouseActive.value = true;
    edgeStartX.value = event.clientX;
    edgeStartY.value = event.clientY;
    edgeStartClientX.value = event.clientX;
    edgeDx.value = 0;
    edgeDy.value = 0;
    edgeKind.value = null;
    gestureDecided.value = false;
    document.addEventListener('mousemove', onEdgeMouseMove, true);
    document.addEventListener('mouseup', onEdgeMouseUp, true);
    event.preventDefault();
    return;
  }
  lastX.value = null;
  lastY.value = null;
  inDrag.value = true;
  zoomMouseMoved.value = false;
  cancelZoomTapNavToggle();
  zoomMouseStartX.value = event.clientX;
  zoomMouseStartY.value = event.clientY;
  event.preventDefault();
}

function mouseMove(event) {
  if (event.button !== 0) return;
  if (scale.value > 1 && inDrag.value) {
    if (event.movementX !== 0 || event.movementY !== 0) {
      zoomMouseMoved.value = true;
    }
    doMove(event.movementX, event.movementY);
    event.preventDefault();
  }
}

function mouseUp(event) {
  if (event.button !== 0) return;
  if (scale.value > 1) {
    if (!zoomMouseMoved.value) {
      tryToggleNavOnZoomedTap(
        zoomMouseStartX.value,
        zoomMouseStartY.value,
        event.clientX,
        event.clientY,
      );
    }
    inDrag.value = false;
    event.preventDefault();
  }
}

function touchStart(event) {
  lastX.value = null;
  lastY.value = null;
  lastTouchDistance.value = null;
  if (event.targetTouches.length >= 2) {
    pinchActive.value = true;
    resetEdgeGestureImmediate();
    applyImgTransform();
    event.preventDefault();
    return;
  }
  if (event.targetTouches.length === 1 && scale.value === 1) {
    const touch = event.targetTouches[0];
    edgeGestureActive.value = true;
    edgeStartX.value = touch.pageX;
    edgeStartY.value = touch.pageY;
    edgeStartClientX.value = touch.clientX;
    edgeDx.value = 0;
    edgeDy.value = 0;
    edgeKind.value = null;
    gestureDecided.value = false;
  } else if (event.targetTouches.length === 1 && scale.value > 1) {
    cancelZoomTapNavToggle();
    const touch = event.targetTouches[0];
    zoomTapStartX.value = touch.pageX;
    zoomTapStartY.value = touch.pageY;
    zoomTapMoved.value = false;
  } else {
    resetEdgeGestureImmediate();
    applyImgTransform();
  }
  // Sequential single-finger taps within 300ms → double-tap zoom
  // (@dblclick is unreliable on mobile because touchend preventDefault blocks click synthesis)
  if (event.targetTouches.length === 1) {
    setTimeout(() => {
      touches.value = 0;
    }, 300);
    touches.value++;
    if (touches.value > 1) {
      cancelZoomTapNavToggle();
      // zoomAuto may set scale back to 1 before touchend; do not treat that
      // touchend as an edge swipe (stale edgeStart would navigate).
      edgeGestureActive.value = false;
      zoomAuto(event);
      event.preventDefault();
    }
  }
  if (scale.value > 1 || event.targetTouches.length >= 2) {
    event.preventDefault();
  }
}

function zoomAuto(event) {
  switch (scale.value) {
    case 1:
      scale.value = 2;
      break;
    case 2:
      scale.value = 4;
      break;
    default:
      scale.value = 1;
      setCenter();
      break;
  }
  setZoom();
  event.preventDefault();
}

function touchMove(event) {
  // Default is prevented via @touchmove.prevent so the browser cannot steal
  // vertical drags (pull-to-refresh) before our edge-gesture thresholds.
  if (event.targetTouches.length === 2) {
    if (!pinchActive.value) {
      pinchActive.value = true;
      resetEdgeGestureImmediate();
      applyImgTransform();
    }
    moveDisabled.value = true;
    clearTimeout(disabledTimer.value);
    disabledTimer.value = setTimeout(() => (moveDisabled.value = false), moveDisabledTime.value);

    const p1 = event.targetTouches[0];
    const p2 = event.targetTouches[1];
    const touchDistance = Math.hypot(p2.pageX - p1.pageX, p2.pageY - p1.pageY);

    if (!lastTouchDistance.value) {
      lastTouchDistance.value = touchDistance;
      return;
    }
    let newScale = scale.value + (touchDistance - lastTouchDistance.value) / (imgexRef.value.width / 5);
    newScale = Math.max(minScale.value, Math.min(maxScale.value, newScale));
    if (newScale !== scale.value) {
      scale.value = newScale;
    }
    lastTouchDistance.value = touchDistance;
    setZoom();
    return;
  }
  if (event.targetTouches.length === 1 && scale.value === 1 && !pinchActive.value) {
    const touch = event.targetTouches[0];
    edgeDx.value = touch.pageX - edgeStartX.value;
    edgeDy.value = touch.pageY - edgeStartY.value;
    decideEdgeKind();
    applyEdgeVisuals();
    return;
  }
  if (event.targetTouches.length === 1 && scale.value > 1) {
    if (moveDisabled.value) return;
    const touch = event.targetTouches[0];
    const ax = Math.abs(touch.pageX - zoomTapStartX.value);
    const ay = Math.abs(touch.pageY - zoomTapStartY.value);
    if (ax > 10 || ay > 10) {
      zoomTapMoved.value = true;
    }
    if (lastX.value === null) {
      lastX.value = touch.pageX;
      lastY.value = touch.pageY;
      return;
    }
    const x = touch.pageX - lastX.value;
    const y = touch.pageY - lastY.value;
    lastX.value = touch.pageX;
    lastY.value = touch.pageY;
    doMove(x, y);
  }
}

function doMove(x, y) {
  position.value.relative.x += x;
  position.value.relative.y += y;
  applyImgTransform();
}

function wheelMove(event) {
  event.preventDefault()
  scale.value += -Math.sign(event.deltaY) * zoomStep.value;
  setZoom();
}

function setZoom() {
  scale.value = Math.max(minScale.value, Math.min(maxScale.value, scale.value));
  if (scale.value === 1) {
    position.value.relative = { x: 0, y: 0 };
    resetEdgeGestureImmediate();
  }
  applyImgTransform();
}

function touchEnd(event) {
  if (pinchActive.value) {
    if (event.touches.length === 0) {
      pinchActive.value = false;
      resetEdgeGestureImmediate();
      applyImgTransform();
    }
    event.preventDefault();
    return;
  }
  // Only finish edge gestures that started at scale 1. Double-tap zoom-out
  // sets scale to 1 on touchstart; without this guard touchend would treat
  // stale edgeStart coords as a swipe and navigate.
  if (scale.value === 1 && edgeGestureActive.value && event.changedTouches.length > 0) {
    const t = event.changedTouches[0];
    edgeDx.value = t.pageX - edgeStartX.value;
    edgeDy.value = t.pageY - edgeStartY.value;
    finishEdgeGesture();
    event.preventDefault();
  } else if (scale.value > 1 && event.changedTouches.length > 0) {
    if (!zoomTapMoved.value) {
      const t = event.changedTouches[0];
      tryToggleNavOnZoomedTap(
        zoomTapStartX.value,
        zoomTapStartY.value,
        t.pageX,
        t.pageY,
      );
    }
    event.preventDefault();
  }
  edgeGestureActive.value = false;
}

watch(() => props.src, async (newSrc) => {
  if (!newSrc) {
    mutations.setLoading("preview-img", false);
    return;
  }

  // Clear any existing timeout
  if (loadTimeout.value) {
    clearTimeout(loadTimeout.value);
    loadTimeout.value = null;
  }

  // Reset and reload when src changes
  viewTokenRetried.value = false;
  fullImageLoaded.value = false;
  imageLoaded.value = false;
  isTiff.value = checkIfTiff(newSrc);
  syncThumbnailBlob();

  // Cache check happens automatically via thumbnailUrl computed property

  // Always load the real image
  if (isTiff.value) {
    decodeTiff(newSrc);
  }

  scale.value = 1;
  position.value.relative = { x: 0, y: 0 };
  resetEdgeGestureImmediate();
  applyImgTransform();

  if (!isTiff.value) {
    await nextTick();
    loadFullImage();
    // Set a timeout to handle cases where image never loads
    loadTimeout.value = setTimeout(() => {
      if (!fullImageLoaded.value && !imageLoaded.value) {
        // Show the image even if load event didn't fire (might be partially loaded)
        fullImageLoaded.value = true;
        imageLoaded.value = true;
        mutations.setLoading("preview-img", false);
        scheduleSetCenter();
      }
    }, 30000); // 30 second timeout
  }
});

syncThumbnailBlob();

onMounted(async () => {
  isTiff.value = checkIfTiff(props.src);

  // Step 1: Cache check happens automatically via thumbnailUrl computed property

  // Step 2: Always start loading the real image
  if (isTiff.value) {
    decodeTiff(props.src);
  }

  const container = containerRef.value;
  for (const className of classList.value) {
    container.classList.add(className);
  }
  if (getComputedStyle(container).width === "0px") {
    container.style.width = "100%";
  }
  if (getComputedStyle(container).height === "0px") {
    container.style.height = "100%";
  }

  window.addEventListener("resize", onResize);

  if (!isTiff.value) {
    // Use nextTick to ensure element exists
    await nextTick();
    loadFullImage();
  }
});

onBeforeUnmount(() => {
  dropThumbnailBlob();
  mutations.setLoading("preview-img", false);
  // Clear any pending timeout
  if (loadTimeout.value) {
    clearTimeout(loadTimeout.value);
    loadTimeout.value = null;
  }
  if (disabledTimer.value) {
    clearTimeout(disabledTimer.value);
    disabledTimer.value = null;
  }
  cancelZoomTapNavToggle();
  teardownEdgeMouseListeners();
  mutations.setNavigationGestureHint({});
  window.removeEventListener("resize", onResize);
  document.removeEventListener("mouseup", onMouseUp);
});
</script>

<style>
.image-ex-container {
  width: 100%;
  height: 100%;
  min-height: 0;
  max-width: 100%;
  max-height: 100%;
  overflow: hidden;
  position: relative;
  display: flex;
  justify-content: center;
  /* Block browser pull-to-refresh / overscroll so vertical dismiss & edge gestures win */
  overscroll-behavior: none;
  touch-action: none;
}

.image-ex-img {
  max-width: 100%;
  max-height: 100%;
  position: absolute;
  top: 50%;
  left: 50%;
  /* translate3d tends to composite more reliably than translate with decoded <img> bitmaps */
  transform: translate3d(-50%, -50%, 0);
  object-fit: contain;
}

.image-loading-overlay {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate3d(-50%, -50%, 0);
  z-index: 10;
  display: flex;
  align-items: center;
  justify-content: center;
}
</style>
