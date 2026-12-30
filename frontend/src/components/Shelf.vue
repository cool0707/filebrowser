<template>
  <transition name="shelf-slide">
    <div
      v-show="!isHidden && showShelf"
      id="shelf"
      :class="{ 'add-padding': addPadding }"
      :style="moveWithSidebar"
    >
      <div v-if="showBreadcrumbs" class="shelf-row">
        <Breadcrumbs />
        <ViewSwitch v-if="showViewSwitch" />
      </div>
      <RecentBar v-if="isRecent" />
      <div v-if="showListingHeader && isMobile && !isRecent" class="shelf-row">
        <SortBar :hasDuration="hasDuration" />
        <ViewSwitch v-if="showViewSwitch" />
      </div>
      <ListingHeader v-else-if="showListingHeader && !isMobile" :hasDuration="hasDuration" />
      <DuplicateFinderActions
        v-if="showDuplicateFinderActions"
        :selectedCount="duplicateFinderSelectedCount"
        :deleting="duplicateFinderDeleting"
        @delete="handleDuplicateFinderDelete"
        @clear="handleDuplicateFinderClear"
      />
    </div>
  </transition>
</template>

<script setup vapor lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from "vue";
import { useRoute } from "vue-router";
import Breadcrumbs from "@/components/files/Breadcrumbs.vue";
import RecentBar from "@/components/files/RecentBar.vue";
import ListingHeader from "@/components/files/ListingHeader.vue";
import SortBar from "@/components/files/SortBar.vue";
import ViewSwitch from "@/components/files/ViewSwitch.vue";
import DuplicateFinderActions from "@/components/tools/DuplicateFinderActions.vue";
import { getters, state } from "@/store/index.ts";
import { eventBus } from "@/store/eventBus.ts";

const route = useRoute();

const isHidden = ref(false);
const duplicateFinderSelectedCount = ref(0);
const duplicateFinderDeleting = ref(false);

let lastScrollTop = 0;
let scrollElement: Element | null = null;
let scrollFrame: number | null = null;

const addPadding = computed(() => getters.isStickySidebar() || getters.isShare());
const isRecent = computed(() => getters.isRecent());
const isMobile = computed(() => getters.isMobile());
const showViewSwitch = computed(() => !getters.navButtonsHidden());
const showBreadcrumbs = computed(() => getters.showBreadCrumbs());
const showListingHeader = computed(() => {
  if ((state.route.path || "") === "/tools/advancedSearch") return false;
  if ((state.req?.items?.length ?? 0) <= 0) return false;
  return getters.isFolderView();
});

// Show duplicate finder actions when on that route and there are selected items
const showDuplicateFinderActions = computed(() => duplicateFinderSelectedCount.value > 0);

const showShelf = computed(
  () => showBreadcrumbs.value || isRecent.value || showListingHeader.value || showDuplicateFinderActions.value,
);

// Whether any file has duration metadata (scanned once per listing, shared with ListingView)
const hasDuration = computed(() => getters.hasDuration());

const moveWithSidebar = computed(() =>
  getters.isStickySidebar() && getters.isSidebarVisible() ? { left: "var(--sidebar-width)" } : {},
);

function handleScroll(event: Event) {
  // Use requestAnimationFrame to throttle updates (like Scrollbar component)
  if (scrollFrame) return;
  const target = event.target as HTMLElement;

  scrollFrame = requestAnimationFrame(() => {
    scrollFrame = null;
    const scrollTop = target.scrollTop;

    // Always show when at the top
    if (scrollTop <= 10) {
      isHidden.value = false;
      lastScrollTop = scrollTop;
      return;
    }
    // Only trigger if scrolled enough (at least 30px)
    const scrollDiff = scrollTop - lastScrollTop;
    if (Math.abs(scrollDiff) < 30) return;
    // Hide when scrolling down, show when scrolling up
    isHidden.value = scrollDiff > 0;
    lastScrollTop = scrollTop;
  });
}

function attachScrollListener() {
  // Try to find the scroll wrapper (used by Scrollbar component)
  const scrollWrapper = document.querySelector(".scroll-wrapper");
  if (scrollWrapper) {
    scrollWrapper.addEventListener("scroll", handleScroll, { passive: true });
    scrollElement = scrollWrapper;
  }
}

function detachScrollListener() {
  if (scrollElement) {
    scrollElement.removeEventListener("scroll", handleScroll);
    scrollElement = null;
  }
  // Cancel any pending animation frame
  if (scrollFrame) {
    cancelAnimationFrame(scrollFrame);
    scrollFrame = null;
  }
}

// Duplicate finder event handlers
function handleDuplicateFinderSelectionChanged(count: number) {
  duplicateFinderSelectedCount.value = count;
}
function handleDuplicateFinderDeletingChanged(deleting: boolean) {
  duplicateFinderDeleting.value = deleting;
}
function handleDuplicateFinderDelete() {
  eventBus.emit("duplicateFinderDeleteRequested");
}
function handleDuplicateFinderClear() {
  eventBus.emit("duplicateFinderClearRequested");
}

watch(
  () => route.fullPath,
  () => {
    isHidden.value = false;
    lastScrollTop = 0;
  },
);

watch(showShelf, (visible, wasVisible) => {
  if (visible && !wasVisible) isHidden.value = false;
});

onMounted(async () => {
  eventBus.on<number>("duplicateFinderSelectionChanged", handleDuplicateFinderSelectionChanged);
  eventBus.on<boolean>("duplicateFinderDeletingChanged", handleDuplicateFinderDeletingChanged);
  await nextTick();
  attachScrollListener();
});

onBeforeUnmount(() => {
  detachScrollListener();
  eventBus.off<number>("duplicateFinderSelectionChanged", handleDuplicateFinderSelectionChanged);
  eventBus.off<boolean>("duplicateFinderDeletingChanged", handleDuplicateFinderDeletingChanged);
});
</script>

<style scoped>
#shelf {
  position: fixed;
  padding: var(--space-1) var(--space-3) 0;
  background: var(--background);
  border-radius: var(--radius-xl) var(--radius-xl) 0 0;
  z-index: 1000;
  right: var(--frame-margin);
  left: var(--frame-margin);
  transition: left 0.22s cubic-bezier(0.2, 0, 0, 1);
  box-sizing: border-box;
  height: auto;
  min-height: 0;
  pointer-events: auto;
}

.shelf-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-4);
}

.shelf-row > :first-child {
  min-width: 0;
}

.shelf-slide-enter-active,
.shelf-slide-leave-active {
  transition: transform 0.3s ease, opacity 0.3s ease !important;
}

.shelf-slide-enter-from,
.shelf-slide-leave-to {
  transform: translateY(-100%);
  opacity: 0;
}

.shelf-slide-enter-to,
.shelf-slide-leave-from {
  transform: translateY(0);
  opacity: 1;
}
</style>
