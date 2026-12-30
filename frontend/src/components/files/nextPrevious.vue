<template>
  <!-- Left edge detection zone -->
  <div
    v-if="enabled && hasPrevious"
    class="nav-zone nav-zone-left"
    :style="leftZoneStyle"
    @touchstart="(e) => { handleTouchStart(e); toggleNavigation(e); }"
    @touchmove="handleTouchMove"
  ></div>

  <!-- Right edge detection zone -->
  <div
    v-if="enabled && hasNext"
    class="nav-zone nav-zone-right"
    @touchstart="(e) => { handleTouchStart(e); toggleNavigation(e); }"
    @touchmove="handleTouchMove"
  ></div>

  <!-- Previous button -->
  <button
    v-if="enabled && hasPrevious"
    type="button"
    :tabindex="showNav ? 0 : -1"
    @click.prevent="handlePrevClick"
    @mousedown="startDrag($event, 'previous')"
    @touchstart="handleTouchStart($event, 'previous')"
    @touchmove="handleButtonTouchMove"
    @touchend.prevent="handleTouchEnd"
    @mouseover="setHoverNav(true)"
    @mouseleave="setHoverNav(false)"
    @focus="setHoverNav(true)"
    @blur="setHoverNav(false)"
    class="nav-button nav-previous"
    :class="{
      disabled: !hasPrevious,
      dragging: dragState.type === 'previous',
      active: (dragState.atFullExtent && dragState.type === 'previous') || (gestureHint === 'previous' && gestureHintCommitReady),
      'media-mode': isMediaQueueMode,
      'nav-button--hidden': !showNav,
    }"
    :style="previousButtonStyle"
    :aria-label="t('general.previous')"
    :title="t('general.previous')"
  >
    <i class="material-symbols">
      {{ dragState.type === 'previous' && dragState.atFullExtent ? 'list_alt' : 'chevron_left' }}
    </i>
  </button>

  <!-- Next button -->
  <button
    v-if="enabled && hasNext"
    type="button"
    :tabindex="showNav ? 0 : -1"
    @click.prevent="handleNextClick"
    @mousedown="startDrag($event, 'next')"
    @touchstart="handleTouchStart($event, 'next')"
    @touchmove="handleButtonTouchMove"
    @touchend.prevent="handleTouchEnd"
    @mouseover="setHoverNav(true)"
    @mouseleave="setHoverNav(false)"
    @focus="setHoverNav(true)"
    @blur="setHoverNav(false)"
    class="nav-button nav-next"
    :class="{ dragging: dragState.type === 'next', active: (dragState.atFullExtent && dragState.type === 'next') || (gestureHint === 'next' && gestureHintCommitReady), 'media-mode': isMediaQueueMode, 'nav-button--hidden': !showNav }"
    :style="nextButtonStyle"
    :aria-label="t('general.next')"
    :title="t('general.next')"
  >
    <i class="material-symbols">
      {{ dragState.type === 'next' && dragState.atFullExtent ? 'list_alt' : 'chevron_right' }}
    </i>
  </button>

  <!-- Close preview (same control as swipe-down / back) -->
  <button
    v-if="enabled && showPreviewCloseButton"
    type="button"
    :tabindex="showCloseNavChrome ? 0 : -1"
    @click.prevent="handleClosePreviewClick"
    class="nav-button nav-close"
    :class="{
      active: gestureHint === 'close' && gestureHintCommitReady,
      'media-mode': isMediaQueueMode,
      'gesture-flash': gestureHintFlashClose,
      'nav-button--hidden': !showCloseNavChrome,
    }"
    :style="closeButtonStyle"
  >
    <i class="material-symbols">close</i>
  </button>

  <!-- Prefetch links for better performance -->
  <link v-if="previousRaw" rel="prefetch" :href="previousRaw" />
  <link v-if="nextRaw" rel="prefetch" :href="nextRaw" />
</template>

<script setup vapor>
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from "vue";
import { useRouter } from "vue-router";
import { useI18n } from "@/i18n/index.ts";
import { state, getters, mutations } from "@/store/index.ts";
import throttle from "@/utils/throttle.js";
import { previewViews } from "@/utils/constants.ts";
import { url } from "@/utils/index.ts";
import { resourcesApi } from "@/api/index.js";
import { navigatePlaybackQueue } from "@/utils/playbackQueue.js";
import {
  isInLeftNavHoverZone,
  isInLeftNavTapZone,
  isInRightNavHoverZone,
  isInRightNavTapZone,
} from "@/utils/navigationEdgeZones.js";

const { t } = useI18n();
const router = useRouter();

const hoverNav = ref(false);
const dragState = ref({
  isDragging: false,
  type: null, // 'previous' or 'next'
  startX: 0,
  startY: 0,
  deltaX: 0,
  deltaY: 0,
  threshold: 0, // Will be calculated as 10em in pixels
  atFullExtent: false,
  triggered: false,
  wasDrag: false,
});
// State tracking
const navigationTimeout = ref(null);
/** Bumps on each setupNavigationForCurrentItem start; stale async completions skip applying. */
const navigationSetupGeneration = ref(0);
const isSwipe = ref(false);
const touchStartX = ref(0);
const touchStartY = ref(0);
// Button touch handling
const touchState = ref({
  isButtonTouch: false,
  buttonType: null,
  startTime: 0,
  hasMoved: false,
  tapTimeout: null,
  triggered: false
});

const navigationSortOverride = computed(() => state.navigation.sorting);
const moveWithSidebar = computed(() => getters.isSidebarVisible() && getters.isStickySidebar());
const sidebarWidth = computed(() => state.sidebar?.width || 20);

const enabled = computed(() => {
  // An open archive is a folder, its neighbors are no concern there
  return state.navigation.enabled && getters.currentPrompt() === null && !["archiveViewer", "memoViewer"].includes(getters.currentView());
});

const showNav = computed(() => state.navigation.show || hoverNav.value || !!state.navigation.gestureHint);
const gestureHint = computed(() => state.navigation.gestureHint);
const gestureHintCommitReady = computed(() => state.navigation.gestureHintCommitReady);
const gestureHintFlashClose = computed(() => state.navigation.gestureHintFlashClose);

const showPreviewCloseButton = computed(() => previewViews.includes(currentView.value) &&
state.req &&
state.req.type !== 'directory');

const autoShowNavForMediaPreview = computed(() => getters.previewType() === 'video');
const isImagePreview = computed(() => getters.previewType() === 'image');

/** Close mirrors swipe-down dismiss only (not with prev/next on load or edge hover). */
const showCloseNavChrome = computed(() => enabled.value &&
showPreviewCloseButton.value &&
gestureHint.value === 'close');

/** Centers on the main column when #main has padding-left matching the sticky sidebar (same offset as StatusBar). */
const closeButtonStyle = computed(() => {
  const styles = { right: 'auto' };
  if (moveWithSidebar.value) {
    styles.left = 'calc(50% + var(--sidebar-width) / 2)';
  } else {
    styles.left = '50%';
  }
  return styles;
});

const hasPrevious = computed(() => {
  if (isMediaQueueMode.value) {
    return getters.playbackQueueCanGoPrevious();
  }
  return state.navigation.previousLink !== "";
});

const hasNext = computed(() => {
  if (isMediaQueueMode.value) {
    return getters.playbackQueueCanGoNext();
  }
  return state.navigation.nextLink !== "";
});

const previousRaw = computed(() => state.navigation.previousRaw);
const nextRaw = computed(() => state.navigation.nextRaw);
const navigationRequestKey = computed(() => state.req ? `${state.req.source ?? ""}\u0000${state.req.path ?? ""}` : "");
const navigationParentItems = computed(() => state.req?.parentDirItems);

const currentView = computed(() => {
  const view = getters.currentView();
  return view;
});

const isMediaFile = computed(() => {
  const previewType = getters.previewType();
  return previewType === 'audio' || previewType === 'video';
});

const isMediaQueueMode = computed(() => getters.isPreviewPlaybackQueueNavMode());

const leftZoneStyle = computed(() => {
  const styles = {
    pointerEvents: 'none',
    zIndex: '-1',
    background: 'transparent',
    position: 'fixed',
    top: '25%',
    bottom: '25%',
    width: '5em',
  };
  if (moveWithSidebar.value) {
    styles.left = 'var(--sidebar-width)';
  } else {
    styles.left = '0';
  }
  return styles;
});

const previousButtonStyle = computed(() => {
  const styles = {};
  if (dragState.value.type === 'previous') {
    styles.transform = `translateY(-50%) translate(${dragState.value.deltaX}px, 0)`;
  }
  // Calculate left position based on sidebar
  if (moveWithSidebar.value) {
    styles.left = 'calc(var(--sidebar-width) + 1em)'; // tiny padding next to the sticky sidebar
  } else {
    styles.left = '1em';
  }
  return styles;
});

const nextButtonStyle = computed(() => {
  const styles = {};
  if (dragState.value.type === 'next') {
    styles.transform = `translateY(-50%) translate(${dragState.value.deltaX}px, 0)`;
  }
  // Next button doesn't need account for the sidebar
  styles.right = '1em';
  return styles;
});

const toggleNavigation = throttle(() => {
  if (!enabled.value) {
    return;
  }
  if (isSwipe.value) {
    return;
  }
  showNavigation();
}, 100);

function updateNavigationEnabled() {
  const shouldEnable = previewViews.includes(currentView.value);
  mutations.setNavigationEnabled(shouldEnable);
}

async function checkForUnsavedChanges() {
  // Check if editor has unsaved changes
  const editorDirty = state.editor.dirty || false;
  if (!editorDirty) {
    return true; // No unsaved changes, allow navigation
  }

  // There are unsaved changes - show prompt
  return new Promise((resolve) => {
    mutations.showPrompt({
      name: "SaveBeforeExit",
      pinned: true,
      confirm: async () => {
        // Save and proceed
        try {
          const saveHandler = state.editor.saveHandler;
          if (saveHandler && typeof saveHandler === 'function') {
            await saveHandler();
          }
          // Close the prompt after successful save
          mutations.closeTopPrompt();
          resolve(true); // Allow navigation
        } catch (_e) {
          // Save failed - keep prompt open by not resolving
          resolve(false); // Block navigation
        }
      },
      discard: () => {
        // Discard changes and proceed
        mutations.setEditorDirty(false);
        // Close the prompt
        mutations.closeTopPrompt();
        resolve(true); // Allow navigation
      },
      cancel: () => {
        // Cancel navigation
        // Close the prompt
        mutations.closeTopPrompt();
        resolve(false); // Block navigation
      },
    });
  });
}

async function setupNavigationForCurrentItem() {
  const gen = ++navigationSetupGeneration.value;

  if (!enabled.value || !state.req || state.req.type === 'directory') {
    if (gen !== navigationSetupGeneration.value) {
      return;
    }
    mutations.clearNavigation();
    return;
  }

  let directoryPath = url.removeLastDir(state.req.path);

  // If directoryPath is empty, the file is in root - use '/' as the directory
  if (!directoryPath || directoryPath === '') {
    directoryPath = '/';
  }

  // Special case: if we're viewing a shared single file (where the share itself is the file)
  // and directoryPath equals req.path, there's no directory to navigate within
  if (getters.isShare() && directoryPath === state.req.path) {
    if (gen !== navigationSetupGeneration.value) {
      return;
    }
    mutations.clearNavigation();
    return;
  }

  let listing;

  // Try to get listing from current request first
  if (state.req.items) {
    listing = state.req.items;
  } else if (state.req.parentDirItems) {
    // Use pre-fetched parent directory items from Files.vue
    listing = state.req.parentDirItems;
  } else if (directoryPath !== state.req.path) {
    // Fetch directory listing (now with '/' for root files)
    try {
      let res;
      if (getters.isShare()) {
        res = await resourcesApi.fetchFilesPublic(directoryPath, state.shareInfo.hash);
      } else {
        res = await resourcesApi.fetchFiles(state.req.source, directoryPath);
      }
      listing = res.items;
    } catch (_e) {
      if (gen !== navigationSetupGeneration.value) {
        return;
      }
      mutations.clearNavigation();
      return;
    }
  } else {
    if (gen !== navigationSetupGeneration.value) {
      return;
    }
    mutations.clearNavigation();
    return;
  }

  if (gen !== navigationSetupGeneration.value) {
    return;
  }
  mutations.setupNavigation({
    listing: listing,
    currentItem: state.req,
    directoryPath: directoryPath
  });
}

function showInitialNavigation() {
  if (!enabled.value) {
    return;
  }
  if (!(hasPrevious.value || hasNext.value || autoShowNavForMediaPreview.value || isImagePreview.value)) {
    return;
  }

  mutations.clearNavigationTimeout();
  if (navigationTimeout.value) {
    clearTimeout(navigationTimeout.value);
    navigationTimeout.value = null;
  }

  mutations.setNavigationShow(true);
  navigationTimeout.value = setTimeout(() => {
    if (!hoverNav.value) {
      mutations.setNavigationShow(false);
    }
    navigationTimeout.value = null;
  }, 3000);
  mutations.setNavigationTimeout(navigationTimeout.value);
}

async function handleClosePreviewClick() {
  if (!(await checkForUnsavedChanges())) {
    return;
  }
  mutations.closeHovers();
  hoverNav.value = false;
  mutations.setNavigationGestureHint({});
  const prev = state.previousHistoryItem;
  // Consume the remembered item so a later close does not return here.
  mutations.setPreviousHistoryItem(null);
  const current = state.req;
  const prevIsCurrent = prev?.path && current?.path && !prev.returnTo
    && prev.source === current.source
    && prev.path === current.path;
  if (prev?.name && !prevIsCurrent) {
    url.goToItem(
      prev.source,
      prev.path,
      prev,
      false,
      prev.isShare
    );
    return;
  }
  const parentPath = url.removeLastDir(state.route.path);
  router.push({ path: parentPath });
}

async function prev() {
  if (hasPrevious.value) {
    hoverNav.value = false;

    // Check for unsaved changes in editor before navigating
    if (!await checkForUnsavedChanges()) {
      return; // Navigation blocked
    }

    // Set transitioning state - keeps old req visible until new one loads
    // Editor and other components check isTransitioning to prevent saves
    if (isMediaQueueMode.value) {
      navigatePlaybackQueue(-1);
    } else {
      mutations.setNavigationTransitioning(true);
      router.replace({ path: state.navigation.previousLink });
    }
  }
}

async function next() {
  if (hasNext.value) {
    hoverNav.value = false;

    // Check for unsaved changes in editor before navigating
    if (!await checkForUnsavedChanges()) {
      return; // Navigation blocked
    }

    // Set transitioning state - keeps old req visible until new one loads
    // Editor and other components check isTransitioning to prevent saves
    if (isMediaQueueMode.value) {
      navigatePlaybackQueue(1);
    } else {
      mutations.setNavigationTransitioning(true);
      router.replace({ path: state.navigation.nextLink });
    }
  }
}

function keyEvent(event) {
  // Only handle navigation if enabled and no prompt is active
  if (!enabled.value || state.prompts.length > 0) {
    return;
  }

  // If we're in plyr, only handle arrow keys if Ctrl is pressed
  if (isMediaFile.value && !event.ctrlKey || event.repeat) {
    return;
  }
  // If we're in the editor, don't handle arrow keys to avoid change of file mistakenly.
  const blockedViews = ['editor'];
  if (blockedViews.includes(currentView.value)) {
    return;
  }

  const { key } = event;

  switch (key) {
    case "ArrowRight":
      if (hasNext.value) {
        event.preventDefault();
        void next();
      }
      break;
    case "ArrowLeft":
      if (hasPrevious.value) {
        event.preventDefault();
        void prev();
      }
      break;
  }
}

function handleDocumentClick(event) {
  // Only handle clicks if navigation is enabled
  if (!enabled.value) {
    return;
  }

  // Don't show navigation if this is part of a swipe gesture
  if (isSwipe.value) {
    return;
  }

  // Check if click is in the left edge zone
  if (hasPrevious.value && isClickInLeftZone(event)) {
    showNavigation();
    return;
  }

  // Check if click is in the right edge zone
  if (hasNext.value && isClickInRightZone(event)) {
    showNavigation();
    return;
  }
}

function isClickInLeftZone(event) {
  return isInLeftNavTapZone(event.clientX, {
    moveWithSidebar: moveWithSidebar.value,
    sidebarWidthEm: sidebarWidth.value,
  });
}

function isClickInRightZone(event) {
  return isInRightNavTapZone(event.clientX);
}

function showNavigation() {
  mutations.peekNavigationChrome();
}

function setHoverNav(value) {
  hoverNav.value = value;
  mutations.setNavigationHover(value);
}

// Touch handling and swipe detection (similar to ListingItem.vue)
function handleTouchStart(event, buttonType = null) {
  if (event.touches && event.touches.length > 0) {
    const touch = event.touches[0];
    touchStartX.value = touch.clientX;
    touchStartY.value = touch.clientY;
    isSwipe.value = false;

    // Handle button-specific touch
    if (buttonType) {
      touchState.value = {
        isButtonTouch: true,
        buttonType: buttonType,
        startTime: Date.now(),
        hasMoved: false,
        tapTimeout: null,
        triggered: false
      };
    }
  }
}

function handleTouchMove(event) {
  if (!event.touches || event.touches.length === 0) return;

  const touch = event.touches[0];
  const deltaX = Math.abs(touch.clientX - touchStartX.value);
  const deltaY = Math.abs(touch.clientY - touchStartY.value);
  const movementThreshold = 10;

  if (deltaX > movementThreshold || deltaY > movementThreshold) {
    isSwipe.value = true;
    cancelNavigationTimeout();
  }
}

// Handle touch movement specifically for navigation buttons
function handleButtonTouchMove(event) {
  if (!event.touches || event.touches.length === 0) return;
  if (!touchState.value.isButtonTouch) return;

  event.preventDefault(); // Prevent scrolling while dragging

  const touch = event.touches[0];
  const deltaX = Math.abs(touch.clientX - touchStartX.value);
  const deltaY = Math.abs(touch.clientY - touchStartY.value);
  const movementThreshold = 10;

  // Check if user has moved enough to start dragging
  if (deltaX > movementThreshold || deltaY > movementThreshold) {
    touchState.value.hasMoved = true;

    // Cancel tap timeout since user is dragging
    if (touchState.value.tapTimeout) {
      clearTimeout(touchState.value.tapTimeout);
      touchState.value.tapTimeout = null;
    }

    // Initialize drag state if not already dragging
    if (!dragState.value.isDragging) {
      // Calculate 10em threshold in pixels if not set
      if (!dragState.value.threshold) {
        const emSize = Number.parseFloat(getComputedStyle(document.documentElement).fontSize);
        dragState.value.threshold = 10 * emSize;
      }

      dragState.value = {
        isDragging: true,
        type: touchState.value.buttonType,
        startX: touchStartX.value,
        startY: touchStartY.value,
        deltaX: 0,
        deltaY: 0,
        threshold: dragState.value.threshold,
        atFullExtent: false,
        triggered: false,
      };
    }

    // Update drag position - implement drag logic directly
    if (dragState.value.isDragging) {
      let dragDeltaX = touch.clientX - dragState.value.startX;
      const maxDrag = dragState.value.threshold; // 10em

      // Constrain drag to correct direction and max distance
      if (dragState.value.type === 'previous') {
        // Left button: only allow rightward drag (positive deltaX)
        dragDeltaX = Math.max(0, Math.min(maxDrag, dragDeltaX));
      } else if (dragState.value.type === 'next') {
        // Right button: only allow leftward drag (negative deltaX)
        dragDeltaX = Math.min(0, Math.max(-maxDrag, dragDeltaX));
      }

      dragState.value.deltaX = dragDeltaX;

      // Check if we've reached the full extent
      const atFullExtent = Math.abs(dragDeltaX) >= maxDrag;
      dragState.value.atFullExtent = atFullExtent;
    }
  }
}

function handleTouchEnd() {
  // Handle touch end for buttons
  if (touchState.value.isButtonTouch) {
    // Only navigate on release if  we didn't move our finger significantly (not a drag)
    if (!touchState.value.hasMoved &&
        !dragState.value.triggered &&
        !touchState.value.triggered) {

      // Mark as triggered to prevent double navigation
      touchState.value.triggered = true;

      // Navigate based on button type
      if (touchState.value.buttonType === 'previous' && hasPrevious.value) {
        void prev();
      } else if (touchState.value.buttonType === 'next' && hasNext.value) {
        void next();
      }
    }

    // Reset touch state
    resetTouchState();
  }

  // Reset navigation swipe state
  isSwipe.value = false;

  // Let endDrag handle the drag cleanup
  if (dragState.value.isDragging) {
    endDrag();
  }
}

function cancelNavigationTimeout() {
  mutations.clearNavigationTimeout();
  if (navigationTimeout.value) {
    clearTimeout(navigationTimeout.value);
    navigationTimeout.value = null;
  }
}

function resetTouchState() {
  if (touchState.value.tapTimeout) {
    clearTimeout(touchState.value.tapTimeout);
  }
  touchState.value = {
    isButtonTouch: false,
    buttonType: null,
    startTime: 0,
    hasMoved: false,
    tapTimeout: null,
    triggered: false
  };
}

// Drag functionality for navigation buttons
function startDrag(event, type) {
  event.preventDefault();

  const clientX = event.touches ? event.touches[0].clientX : event.clientX;
  const clientY = event.touches ? event.touches[0].clientY : event.clientY;

  dragState.value = {
    isDragging: true,
    type: type,
    startX: clientX,
    startY: clientY,
    deltaX: 0,
    deltaY: 0,
    threshold: dragState.value.threshold,
    atFullExtent: false,
    triggered: false,
  };

}

function handleDrag(event) {
  if (!dragState.value.isDragging) return;

  const clientX = event.touches ? event.touches[0].clientX : event.clientX;

  let deltaX = clientX - dragState.value.startX;

  // Constrain drag to correct direction and max distance
  const maxDrag = dragState.value.threshold; // 10em
  if (dragState.value.type === 'previous') {
    // Left button: only allow rightward drag (positive deltaX)
    deltaX = Math.max(0, Math.min(maxDrag, deltaX));
  } else if (dragState.value.type === 'next') {
    // Right button: only allow leftward drag (negative deltaX)
    deltaX = Math.min(0, Math.max(-maxDrag, deltaX));
  }

  dragState.value.deltaX = deltaX;

  // Check if we've reached the full extent
  const atFullExtent = Math.abs(deltaX) >= maxDrag;
  dragState.value.atFullExtent = atFullExtent;

  // Prevent default to avoid text selection during drag
  event.preventDefault();
}

function endDrag() {
  if (!dragState.value.isDragging && !touchState.value.isButtonTouch) return;

  // Only show file list if user released at full extent
  if (dragState.value.atFullExtent) {
    showFileList(dragState.value.type);
    dragState.value.triggered = true; // Mark that drag triggered an action
  }

  // We check if there was any movement (deltaX != 0) to distinguish from a simple click
  if (dragState.value.deltaX !== 0) {
    dragState.value.wasDrag = true;
  }
  resetDragState();
  resetTouchState();
}

function resetDragState() {
  dragState.value = {
    isDragging: false,
    type: null,
    startX: 0,
    startY: 0,
    deltaX: 0,
    deltaY: 0,
    threshold: dragState.value.threshold,
    atFullExtent: false,
    triggered: false,
    wasDrag: dragState.value.wasDrag,
  };
}

function handlePrevClick() {
  // If a drag was not at the maximum, don't navigate and return the button to its initial position
  if (dragState.value.wasDrag) {
    dragState.value.wasDrag = false;
    resetDragState();
    return;
  }
  // Only navigate if this wasn't a drag
  if (!dragState.value.triggered) {
    void prev();
  }
  resetDragState();
}

function handleNextClick() {
  // If a drag was not at the maximum, don't navigate and return the button to its initial position
  if (dragState.value.wasDrag) {
    dragState.value.wasDrag = false;
    resetDragState();
    return;
  }
  // Only navigate if this wasn't a drag
  if (!dragState.value.triggered) {
    void next();
  }
  resetDragState();
}

function showFileList(type) {
  // Hide navigation buttons when showing file list
  mutations.setNavigationShow(false);

  if (type === 'previous' || type === 'next') {
    // Show current listing items for quick jumping
    showCurrentListing();
  }
}

function showCurrentListing() {
  const currentItems = getCurrentListingItems();
  mutations.showPrompt({
    name: "file-list",
    props: {
      fileList: currentItems,
      filterable: true,
      title: t("prompts.quickJump")
    }
  });
}

function getCurrentListingItems() {
  // Get items from the current navigation listing (files in same directory)
  const listing = state.navigation.listing || [];
  return listing.map(item => ({
    name: item.name,
    path: item.path,
    source: item.source || state.req.source,
    type: item.type,
    isDirectory: item.type === 'directory',
    size: item.size,
    modified: item.modified,
    created: item.created,
    pinned: !!item.pinned,
    metadata: item.metadata,
    originalItem: item
  }));
}

function handleGlobalMouseMove(event) {
  // Check if mouse is in the nav zone areas to show navigation buttons
  if (!enabled.value) return;

  const opts = {
    moveWithSidebar: moveWithSidebar.value,
    sidebarWidthEm: sidebarWidth.value,
  };

  if (hasPrevious.value && isInLeftNavHoverZone(event.clientX, opts)) {
    const viewportHeight = window.innerHeight;
    const zoneTop = viewportHeight * 0.25;
    const zoneBottom = viewportHeight * 0.75;

    if (event.clientY >= zoneTop && event.clientY <= zoneBottom) {
      toggleNavigation();
    }
  }

  if (hasNext.value && isInRightNavHoverZone(event.clientX)) {
    const viewportHeight = window.innerHeight;
    const zoneTop = viewportHeight * 0.25;
    const zoneBottom = viewportHeight * 0.75;

    if (event.clientY >= zoneTop && event.clientY <= zoneBottom) {
      toggleNavigation();
    }
  }
}

watch(currentView, async () => {
  updateNavigationEnabled();

  // Also trigger navigation setup if we're now in a preview view
  await nextTick();
  if (enabled.value && state.req) {
    await setupNavigationForCurrentItem();
  }
});

watch(enabled, async (newEnabled) => {
  if (newEnabled && state.req) {
    await nextTick();
    await setupNavigationForCurrentItem();
  }
});

watch(router.currentRoute, () => {
  // Give time for state.req to be updated, then setup navigation
  setTimeout(() => {
    void nextTick().then(() => {
      if (enabled.value && state.req) {
        void setupNavigationForCurrentItem();
      }
    });
  }, 100);
});

watch(navigationRequestKey, () => {
  if (enabled.value && state.req) {
    void setupNavigationForCurrentItem();
  }
});

watch(navigationParentItems, () => {
  if (enabled.value && state.req) {
    void setupNavigationForCurrentItem();
  }
});

watch(navigationSortOverride, () => {
  if (enabled.value && state.req) {
    void setupNavigationForCurrentItem();
  }
});

onMounted(async () => {
  window.addEventListener("keydown", keyEvent);
  window.addEventListener("mousemove", handleDrag);
  window.addEventListener("mouseup", endDrag);
  window.addEventListener("touchmove", handleDrag, { passive: false });
  window.addEventListener("touchend", endDrag);
  document.addEventListener("click", handleDocumentClick);
  // Capture phase: run before preview gesture handlers (document-level capture mousemove)
  // that may stopPropagation, which would skip bubble-phase window listeners.
  window.addEventListener("mousemove", handleGlobalMouseMove, true);

  // Calculate 10em threshold in pixels
  const emSize = Number.parseFloat(getComputedStyle(document.documentElement).fontSize);
  dragState.value.threshold = 10 * emSize;

  updateNavigationEnabled();

  // Setup navigation if enabled and we have a current item
  if (enabled.value && state.req) {
    await nextTick();
    await setupNavigationForCurrentItem();
  } else {
    await nextTick();
    showInitialNavigation();
  }
});

onBeforeUnmount(() => {
  window.removeEventListener("keydown", keyEvent);
  window.removeEventListener("mousemove", handleDrag);
  window.removeEventListener("mouseup", endDrag);
  window.removeEventListener("touchmove", handleDrag);
  window.removeEventListener("touchend", endDrag);
  document.removeEventListener("click", handleDocumentClick);
  window.removeEventListener("mousemove", handleGlobalMouseMove, true);

  // Clear our local timeout
  if (navigationTimeout.value) {
    clearTimeout(navigationTimeout.value);
    navigationTimeout.value = null;
  }

  // Clean up touch state
  resetTouchState();

  mutations.clearNavigation();
});
</script>

<style scoped>
/* Thin edge detection zones - minimal interference with content */
.nav-zone {
  position: fixed;
  top: 25%; /* Start at 25% from top */
  bottom: 25%; /* End at 25% from bottom (so middle 50%) */
  width: 5em;
  pointer-events: none; /* Allow clicks and interactions to pass through */
  z-index: -1; /* Behind content, only used for geometric detection */
  background: transparent; /* Invisible zones for mouse/touch detection */
}

.nav-zone-right {
  right: 0;
}

/* Removed navigation-buttons container to prevent content interaction blocking */

.nav-button {
  position: fixed;
  top: 50%;
  transform: translateY(-50%);
  width: var(--fab-size);
  height: var(--fab-size);
  border: var(--borderWidth) solid var(--divider);
  border-radius: 50%;
  background: var(--surfacePrimary);
  color: var(--textPrimary);
  cursor: pointer;
  transition:
    opacity var(--fab-fade-transition),
    transform var(--fab-fade-transition),
    background-color var(--fab-transition),
    box-shadow var(--fab-transition),
    left 0.2s ease;
  pointer-events: auto;
  z-index: 1001;
  display: flex;
  align-items: center;
  justify-content: center;
  box-shadow: var(--shadow-md);
  opacity: 1;
  margin-top: var(--space-8);
  user-select: none;
}

.nav-button.media-mode {
  color: var(--primaryColor);
}

.nav-button:hover,
.nav-button.active {
  background: var(--primaryColor);
  transform: translateY(-50%) scale(1.1);
  box-shadow: var(--shadow-md);
  color: var(--onPrimary);
  opacity: 1;
}

.nav-button.nav-close {
  /* Below header; +4em vs previous placement; horizontal position from closeButtonStyle when sidebar offsets main */
  top: calc(1.25em + 4em);
  right: auto;
  margin-top: 0;
  transform: translateX(-50%);
}

.nav-button.nav-close:hover,
.nav-button.nav-close.active {
  transform: translateX(-50%) scale(1.1);
}

.nav-button.nav-close.gesture-flash {
  animation: nav-close-gesture-flash 0.38s ease-out;
}

@keyframes nav-close-gesture-flash {
  0% {
    transform: translateX(-50%) scale(1);
    filter: brightness(1);
  }
  40% {
    transform: translateX(-50%) scale(1.12);
    filter: brightness(1.08);
  }
  100% {
    transform: translateX(-50%) scale(1);
    filter: brightness(1);
  }
}

.nav-button.dragging {
  z-index: 1002;
  cursor: grabbing;
  transition: none !important; /* Disable transitions during drag */
}

.nav-button--hidden {
  opacity: 0;
  transform: translateY(-50%) scale(0.9);
}

.nav-button--hidden.nav-close {
  transform: translateX(-50%) scale(0.9);
  pointer-events: none;
}

.nav-button i.material-symbols {
  font-size: var(--fab-icon-size);
  line-height: 1;
  transition: transform var(--fab-transition);
}

.nav-button:hover i.material-symbols,
.nav-button.active i.material-symbols {
  transform: scale(1.1);
}

/* Mobile styles */
@media (width <= 768px) {
  .nav-button {
    width: var(--fab-size-small);
    height: var(--fab-size-small);
  }
  .nav-button i.material-symbols {
    font-size: var(--symbol-md);
  }

}

/* Ensure buttons don't interfere with scrollbars */
@media (width <= 480px) {
  .nav-next {
    right: 8px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .nav-button {
    transition: background-color var(--fab-transition), box-shadow var(--fab-transition), opacity 0.01ms, transform 0.01ms, left 0.2s ease;
  }
}
</style>
