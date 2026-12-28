<template>
  <div class="scroll-wrapper" :class="{ 'halloween-theme': eventTheme === 'halloween' }" ref="wrapper">
    <slot />
    <div
      class="custom-scrollbar"
      ref="scrollbar"
      :class="{ ready: isReady, visible: isVisible && canScroll && showScrollbar }"
      @mouseenter="handleMouseEnter"
      @mouseleave="handleMouseLeave"
    >
      <div
        class="thumb no-select"
        ref="thumb"
        :class="{ ready: isReady, visible: isVisible && canScroll && showScrollbar }"
        @mousedown="startDrag"
        @touchstart.passive="startDrag"
      >
        <div v-if="isNotListing" class="thumb-letters">
          <hr />
        </div>
        <div v-else class="thumb-letters no-select">
          <i class="material-symbols" :class="{ 'primary-icons': thumbIcon === 'push_pin' || isFolder }">
            {{ thumbIcon }}
          </i>
        </div>
      </div>
      <div :class="{ hidden: isNotListing }" class="thumb-section-id no-select" ref="sectionId">
        <span>{{ letter() }}</span>
      </div>
    </div>
  </div>
</template>

<script setup vapor>
import { computed, onBeforeUnmount, onMounted, ref, useTemplateRef, watch } from "vue";
import { state, mutations, getters } from "@/store/index.ts";
import { eventBus } from "@/store/eventBus.ts";
import { isHtmlMimeType } from "@/utils/mimetype.js";

const props = defineProps({
  // to bypass the currentView for the editor split-view where currentView is editor
  forceEnabled: {
    type: Boolean,
    default: false,
  },
});

const offsetFromBottomListing = 110;

const offsetFromBottomFull = 75;

const offsetFromBottomEmbedded = 12;

const wrapperRef = useTemplateRef("wrapper");
const scrollbarRef = useTemplateRef("scrollbar");
const thumbRef = useTemplateRef("thumb");
const sectionIdRef = useTemplateRef("sectionId");

const isDragging = ref(false);
const isHovering = ref(false);
const startY = ref(0);
const startScrollTop = ref(0);
const scrollTimeout = ref(null);
const isReady = ref(false);
const isVisible = ref(false);
const scrollFrame = ref(null);
const overflowFrame = ref(null);
const canScroll = ref(false);
const resizeObserver = ref(null);
const mutationObserver = ref(null);
const wrapperObserver = ref(null);
const wrapperRect = ref(null);
const readyTimeout = ref(null);
const isNotListing = computed(() => getters.currentView() !== "listingView");
const isFolder = computed(() => category() === "folders");
const eventTheme = computed(() => getters.eventTheme());

const thumbIcon = computed(() => {
  const localCategory = category();
  if (localCategory === 'pinned') return 'push_pin';
  return isFolder.value ? 'folder' : 'description';
});

const showScrollbar = computed(() => {
  if (props.forceEnabled) return true;
  const view = getters.currentView();
  if (view === 'markdownViewer' && isHtmlMimeType(state.req?.type)) return false;
  return getters.isFolderView() || view === 'settings' || view === 'tools' || view === 'markdownViewer' || view === 'archiveViewer';
});

function getBottomOffset() {
  if (props.forceEnabled) return offsetFromBottomEmbedded;
  // A framed page (Layout.vue) ends above the status bar, the others are behind it and the top bar
  if (wrapperRef.value.offsetTop > 0) return offsetFromBottomEmbedded;
  return getters.showStatusBar() ? offsetFromBottomListing : offsetFromBottomFull;
}

function handleResize() {
  if (!isReady.value) return;
  // Force scroll event to re-compute thumb position
  const content = wrapperRef.value;
  updateThumbPosition(content.scrollTop);
  updateScrollableContent();
}

function category() {
  return state.listing.category;
}

function letter() {
  return state.listing.letter;
}

function handleMouseEnter() {
  if (!showScrollbar.value || !canScroll.value) return;
  isHovering.value = true;
  isVisible.value = true;
  clearHideTimeout();
}

function handleMouseLeave() {
  isHovering.value = false;
  scheduleHide();
}

function clearHideTimeout() {
  if (scrollTimeout.value) {
    clearTimeout(scrollTimeout.value);
    scrollTimeout.value = null;
  }
}

function scheduleHide() {
  clearHideTimeout();
  scrollTimeout.value = setTimeout(() => {
    if (!isDragging.value && !isHovering.value) {
      isVisible.value = false;
      if (!props.forceEnabled) {
        mutations.updateListing({ ...state.listing, scrolling: false });
      }
    }
  }, 800);
}

function handleMouseMove(e) {
  if (!showScrollbar.value || !canScroll.value) return;
  const bounds = wrapperRect.value ?? wrapperRef.value.getBoundingClientRect();
  const relativeX = e.clientX - bounds.left;
  if (relativeX >= bounds.width - 64) {
    isVisible.value = true;
    scheduleHide();
  }
}

function updateThumbPosition(scrollTop) {
  if (!showScrollbar.value || !canScroll.value) return;
  const content = wrapperRef.value;
  const scrollbar = scrollbarRef.value;
  const thumb = thumbRef.value;
  const sectionId = sectionIdRef.value;
  const scrollableHeight = content.scrollHeight - content.clientHeight;
  if (scrollableHeight <= 0) return;
  const scrollRatio = scrollTop / scrollableHeight;
  const thumbHeight = thumb.clientHeight;
  const maxThumbTop = scrollbar.clientHeight - thumbHeight - getBottomOffset();
  const thumbPosition = scrollRatio * maxThumbTop;

  thumb.style.transform = `translateY(${thumbPosition}px)`;
  sectionId.style.transform = `translateY(${thumbPosition}px)`;
}

function handleScroll() {
  if (!isReady.value) return;
  if (!showScrollbar.value || !canScroll.value || scrollFrame.value) return;
  // Use requestAnimationFrame to throttle updates
  scrollFrame.value = requestAnimationFrame(() => {
    const content = wrapperRef.value;
    isVisible.value = true;
    scheduleHide();
    updateThumbPosition(content.scrollTop);
    if (props.forceEnabled) {
      scrollFrame.value = null;
      return;
    }
    mutations.setPreviewSource("");
    const scrollRatio = Math.trunc(
      (content.scrollTop / (content.scrollHeight - content.clientHeight)) * 100
    );
    // replace state.listing only when something changed
    const scrollTop = content.scrollTop;
    if (
      !state.listing.scrolling ||
      state.listing.scrollRatio !== scrollRatio ||
      state.listing.listingScrollTop !== scrollTop
    ) {
      mutations.updateListing({
        ...state.listing,
        scrolling: true,
        scrollRatio,
        listingScrollTop: scrollTop,
      });
    }
    scrollFrame.value = null;
  });
}

function startDrag(e) {
  if (!showScrollbar.value || !canScroll.value) return;
  const clientY = e.touches ? e.touches[0].clientY : e.clientY;
  isDragging.value = true;
  startY.value = clientY;
  startScrollTop.value = wrapperRef.value.scrollTop;
  clearHideTimeout();
  document.addEventListener("mousemove", onDrag, { passive: true });
  document.addEventListener("mouseup", stopDrag);
  document.addEventListener("touchmove", onDrag, { passive: true });
  document.addEventListener("touchend", stopDrag);
}

function onDrag(e) {
  if (!isDragging.value) return;
  const clientY = e.touches ? e.touches[0].clientY : e.clientY;
  const content = wrapperRef.value;
  const scrollbar = scrollbarRef.value;
  const thumb = thumbRef.value;

  const deltaY = clientY - startY.value;
  const scrollableHeight = content.scrollHeight - content.clientHeight;
  const offsetFromBottom = getBottomOffset();
  const scrollbarHeight = scrollbar.clientHeight - thumb.clientHeight - offsetFromBottom;
  const scrollRatio = scrollableHeight / scrollbarHeight;

  let newScrollTop = startScrollTop.value + deltaY * scrollRatio;

  // Clamp scrollTop within bounds
  newScrollTop = Math.max(0, Math.min(newScrollTop, scrollableHeight));
  content.scrollTop = newScrollTop;

  updateThumbPosition(newScrollTop);
}

function stopDrag() {
  isDragging.value = false;
  scheduleHide();
  document.removeEventListener("mousemove", onDrag);
  document.removeEventListener("mouseup", stopDrag);
  document.removeEventListener("touchmove", onDrag);
  document.removeEventListener("touchend", stopDrag);
}

function observeMutations() {
  if (!mutationObserver.value) return;
  const options = { childList: true, subtree: true, characterData: true };
  if (isNotListing.value) {
    options.attributes = true;
    options.attributeFilter = ['style', 'class'];
  }
  mutationObserver.value.observe(wrapperRef.value, options);
}

function updateScrollableContent() {
  if (overflowFrame.value) return;
  overflowFrame.value = requestAnimationFrame(() => {
    overflowFrame.value = null;
    const wrapper = wrapperRef.value;
    if (!wrapper) return;
    const isOverflowing = wrapper.scrollHeight > wrapper.clientHeight;
    if (canScroll.value !== isOverflowing) {
      canScroll.value = isOverflowing;
      if (!isOverflowing) isVisible.value = false;
    }
    wrapperRect.value = wrapper.getBoundingClientRect();
  });
}

watch(isNotListing, () => {
  observeMutations();
  updateScrollableContent();
});

onMounted(() => {
  readyTimeout.value = setTimeout(() => {
    isReady.value = true;
  }, 100);
  wrapperRef.value.addEventListener("mousemove", handleMouseMove, { passive: true });
  wrapperRef.value.addEventListener("scroll", handleScroll, { passive: true });
  window.addEventListener("resize", handleResize);
  resizeObserver.value = new ResizeObserver(() => updateScrollableContent());
  resizeObserver.value.observe(wrapperRef.value);

  mutationObserver.value = new MutationObserver((records) => {
    const scrollbarEl = scrollbarRef.value;
    const relevant = records.some((r) => {
      if (scrollbarEl?.contains(r.target)) return false;
      return r.type !== "attributes" || !r.target.classList?.contains("listing-item");
    });
    if (relevant) updateScrollableContent();
  });
  observeMutations();
  // Attribute changes on the wrapper itself are always watched.
  wrapperObserver.value = new MutationObserver(() => updateScrollableContent());
  wrapperObserver.value.observe(wrapperRef.value, { attributes: true, attributeFilter: ['style', 'class'] });
  // the listinh reports its own size changes, so item class/style isn't observed there
  eventBus.on("scrollContentResized", updateScrollableContent);
  updateScrollableContent();
});

onBeforeUnmount(() => {
  eventBus.off("scrollContentResized", updateScrollableContent);
  wrapperObserver.value?.disconnect();
  clearTimeout(readyTimeout.value);
  clearHideTimeout();
  document.removeEventListener("mousemove", onDrag);
  document.removeEventListener("mouseup", stopDrag);
  document.removeEventListener("touchmove", onDrag);
  document.removeEventListener("touchend", stopDrag);
  // Cancel any pending animation frame
  if (scrollFrame.value) {
    cancelAnimationFrame(scrollFrame.value);
  }
  if (overflowFrame.value) {
    cancelAnimationFrame(overflowFrame.value);
  }
  window.removeEventListener("resize", handleResize);
  wrapperRef.value.removeEventListener("mousemove", handleMouseMove);
  wrapperRef.value.removeEventListener("scroll", handleScroll);
  if (resizeObserver.value) {
    resizeObserver.value.disconnect();
  }
  if (mutationObserver.value) {
    mutationObserver.value.disconnect();
  }
});

defineExpose({ el: wrapperRef });
</script>

<style scoped>
.scroll-wrapper {
  position: relative;
  width: 100%;
  height: 100%;
}

.custom-scrollbar {
  position: absolute;
  top: 0;
  right: 0;
  height: 100%;
  display: none;
  width: 2em;
  z-index: 1000;
  pointer-events: none;
  transition: right 0.25s ease;
}

.custom-scrollbar.ready {
  display: block;
}

.thumb.ready {
  display: flex;
}

.thumb.visible {
  right: 0.25em;
}

.thumb {
  right: -5em;
  display: none;
  border: var(--borderWidth) solid var(--background);
  position: fixed;
  top: 4em;
  height: 6em;
  border-radius: var(--radius-lg);
  cursor: pointer;
  pointer-events: auto;
  touch-action: none;
  justify-content: center;
  align-items: center;
  transition: right 0.25s ease, opacity 0.2s;
  z-index: 1001;
}

.thumb-letters {
  width: 2em;
  height: 2em;
  border-radius: var(--radius-full);
  color: var(--textPrimary);
  font-size: var(--text-base);
  display: flex;
  justify-content: center;
  align-items: center;
  pointer-events: none;
}

.thumb-section-id {
  top: 5.5em;
  right: 3em;
  width: 3em;
  height: 2.75em;
  border-radius: var(--radius-full);
  font-size: var(--text-base);
  justify-content: center;
  align-items: center;
  pointer-events: none;
  transition: opacity 0.2s;
  position: fixed;
  display: none;
  z-index: 1001;
}

.thumb, .thumb-section-id {
  background-color: var(--panel-bg);
  backdrop-filter: var(--panel-blur);
  border: var(--borderWidth) solid var(--background);
}

.custom-scrollbar.visible .thumb-section-id {
  display: flex;
}
</style>
