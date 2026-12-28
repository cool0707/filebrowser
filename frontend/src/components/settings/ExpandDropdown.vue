<template>
  <div
    ref="root"
    class="expand-dropdown"
    :class="{
      'expand-dropdown--open': open,
      'expand-dropdown--transparent': transparent,
    }"
  >
    <div
      ref="anchor"
      class="expand-dropdown-anchor menu-panel no-select"
      :class="{
        'expand-upward': open && expandUpward && !transparent,
        'expand-dropdown-anchor--placeholder': open && transparent,
      }"
    >
      <button
        ref="trigger"
        type="button"
        class="action expand-dropdown-trigger"
        :id="resolvedInputId"
        :aria-expanded="open ? 'true' : 'false'"
        aria-haspopup="listbox"
        :aria-label="resolvedAriaLabel"
        :disabled="disabled"
        @click="togglePanel"
        @keydown.down.prevent="openPanel"
        @keydown.enter.prevent="togglePanel"
        @keydown.space.prevent="togglePanel"
        @keydown.esc="onEscape"
      >
        <span class="expand-dropdown-trigger-label">{{ displayLabel }}</span>
        <i
          class="material-symbols expand-dropdown-chevron"
          :class="{ 'expand-dropdown-chevron--open': isExpanded }"
        >expand_more</i>
      </button>
    </div>

    <Teleport to="body">
      <div
        v-if="open"
        ref="overlay"
        class="expand-dropdown expand-dropdown--open expand-dropdown-overlay"
        :class="overlayRootClasses"
        :style="overlayStyle"
      >
        <!-- A transparent anchor gets its surface only while open, so it is drawn again here. -->
        <div
          v-if="transparent"
          class="expand-dropdown-anchor menu-panel no-select"
          :class="{ 'expand-upward': expandUpward }"
          :style="overlayAnchorStyle"
        >
          <button
            ref="overlayTrigger"
            type="button"
            class="action expand-dropdown-trigger"
            aria-expanded="true"
            aria-haspopup="listbox"
            :aria-label="resolvedAriaLabel"
            :disabled="disabled"
            @click="togglePanel"
            @keydown.esc="onEscape"
          >
            <span class="expand-dropdown-trigger-label">{{ displayLabel }}</span>
            <i class="material-symbols expand-dropdown-chevron expand-dropdown-chevron--open">expand_more</i>
          </button>
        </div>
        <transition
          :css="false"
          @enter="enter"
          @leave="leave"
          @after-leave="onPanelAfterLeave"
        >
          <div
            v-if="panelOpen"
            ref="panel"
            class="expand-dropdown-body menu-panel no-select"
            :class="{ 'expand-upward': expandUpward }"
            role="listbox"
            :aria-multiselectable="allowMultiple ? 'true' : 'false'"
            :aria-label="resolvedAriaLabel"
          >
            <MenuOptionList
              ref="menuOptions"
              :options="normalizedOptions"
              :selected-keys="selectedKeys"
              :allow-search="allowSearch"
              v-model:search-query="searchQuery"
              :search-placeholder="searchPlaceholder"
              :empty-label="emptyLabel"
              :max-height="dropdownMaxHeight"
              @option-select="selectOption"
              @close="close"
            />
          </div>
        </transition>
      </div>
    </Teleport>
  </div>
</template>

<script>
let expandDropdownIdCounter = 0;

const EXPAND_OPEN_MS = 200;

const EXPAND_CLOSE_MS = 120;

const PANEL_FROM_SCALE_X = 1;
</script>

<script setup vapor>
import { computed, nextTick, onBeforeUnmount, onMounted, ref, useTemplateRef, watch } from "vue";
import { useI18n } from "@/i18n/index.ts";
import MenuOptionList from "@/components/MenuOptionList.vue";
import { popEnter, popLeave } from "@/utils/transitions.ts";

const props = defineProps({
  modelValue: {
    type: [String, Number, Array],
    default: "",
  },
  options: {
    type: Array,
    default: () => [],
  },
  allowMultiple: {
    type: Boolean,
    default: false,
  },
  allowSearch: {
    type: Boolean,
    default: false,
  },
  defaultPlaceholderIfEmpty: {
    type: String,
    default: "",
  },
  defaultValue: {
    type: [String, Number, Array],
    default: undefined,
  },
  ariaLabel: {
    type: String,
    default: "",
  },
  searchPlaceholder: {
    type: String,
    default: "",
  },
  emptyLabel: {
    type: String,
    default: "",
  },
  inputId: {
    type: String,
    default: "",
  },
  allSelectedLabel: {
    type: String,
    default: "",
  },
  /** When allowMultiple: "labels" joins names; "count" uses general.source / general.sources with a numeric prefix. */
  multiSummaryMode: {
    type: String,
    default: "labels",
    validator: (value) => value === "labels" || value === "count",
  },
  allValue: {
    type: [String, Number],
    default: undefined,
  },
  emptyMeansAll: {
    type: Boolean,
    default: false,
  },
  disabled: {
    type: Boolean,
    default: false,
  },
  transparent: {
    type: Boolean,
    default: false,
  },
});

const emit = defineEmits({ "update:modelValue": (_value) => true });

const { t } = useI18n();
const rootRef = useTemplateRef("root");
const anchorRef = useTemplateRef("anchor");
const overlayTriggerRef = useTemplateRef("overlayTrigger");
const triggerRef = useTemplateRef("trigger");
const menuOptionsRef = useTemplateRef("menuOptions");
const panelRef = useTemplateRef("panel");
const overlayRef = useTemplateRef("overlay");

expandDropdownIdCounter += 1;
const open = ref(false);
const panelOpen = ref(false);
const isExpanded = ref(false);
const searchQuery = ref("");
const overlayStyle = ref({});
const overlayAnchorStyle = ref({});
const localInputId = ref(`expand-dropdown-${expandDropdownIdCounter}`);
const panelResizeObserver = ref(null);
const expandUpward = ref(false);
const dropdownMaxHeight = ref(null);
const overlayContextClassSnapshot = ref([]);

const resolvedInputId = computed(() => props.inputId || localInputId.value);
const resolvedAriaLabel = computed(() => props.ariaLabel || displayLabel.value);
const overlayContextClassNames = computed(() => overlayContextClassSnapshot.value);

const overlayRootClasses = computed(() => [
  {
    "expand-dropdown--transparent": props.transparent,
    "expand-dropdown-overlay--anchored": props.transparent,
    "expand-upward": expandUpward.value,
  },
  ...overlayContextClassNames.value,
]);

const normalizedOptions = computed(() => (props.options || []).map((option) => ({
  value: option.value,
  label: option.label,
  disabled: !!option.disabled,
})));

const normalizedModelArray = computed(() => {
  if (!props.allowMultiple) {
    return [];
  }
  if (Array.isArray(props.modelValue)) {
    return props.modelValue.map((value) => optionKey(value));
  }
  if (props.modelValue === undefined || props.modelValue === null || props.modelValue === "") {
    return [];
  }
  return [optionKey(props.modelValue)];
});

const selectedKeys = computed(() => {
  if (props.allowMultiple) {
    if (
      props.emptyMeansAll
      && normalizedModelArray.value.length === 0
      && normalizedOptions.value.length > 0
    ) {
      return normalizedOptions.value.map((option) => optionKey(option.value));
    }
    return normalizedModelArray.value;
  }
  return [optionKey(effectiveSingleValue.value)];
});

const effectiveSingleValue = computed(() => {
  if (props.allowMultiple) {
    return "";
  }
  if (props.modelValue !== undefined && props.modelValue !== null) {
    return props.modelValue;
  }
  if (props.defaultValue !== undefined && props.defaultValue !== null) {
    return props.defaultValue;
  }
  return "";
});

const resolvedAllSelectedLabel = computed(() => props.allSelectedLabel || t("general.all"));

const isAllSelected = computed(() => {
  if (props.allowMultiple) {
    if (normalizedOptions.value.length === 0) {
      return false;
    }
    const selected = normalizedModelArray.value;
    if (props.emptyMeansAll && selected.length === 0) {
      return true;
    }
    return selected.length === normalizedOptions.value.length;
  }
  if (props.allValue === undefined) {
    return false;
  }
  return optionKey(effectiveSingleValue.value) === optionKey(props.allValue);
});

const displayLabel = computed(() => {
  if (isAllSelected.value) {
    return resolvedAllSelectedLabel.value;
  }
  if (props.allowMultiple) {
    const selected = normalizedModelArray.value;
    if (selected.length === 0) {
      return props.defaultPlaceholderIfEmpty || labelForValue(props.defaultValue) || "";
    }
    if (props.multiSummaryMode === "count") {
      if (selected.length === 1) {
        return t("general.source", { prefix: "1 " });
      }
      return t("general.sources", { prefix: `${selected.length} ` });
    }
    const labels = selected
      .map((key) => labelForKey(key))
      .filter(Boolean);
    if (labels.length === 0) {
      return props.defaultPlaceholderIfEmpty || "";
    }
    if (labels.length <= 2) {
      return labels.join(", ");
    }
    return t("general.selected", { prefix: `${labels.length} ` });
  }
  return labelForValue(effectiveSingleValue.value)
    || props.defaultPlaceholderIfEmpty
    || "";
});

function optionKey(value) {
  return String(value);
}

function labelForValue(value) {
  const match = normalizedOptions.value.find(
    (option) => optionKey(option.value) === optionKey(value),
  );
  return match ? match.label : "";
}

function labelForKey(key) {
  const match = normalizedOptions.value.find(
    (option) => optionKey(option.value) === key,
  );
  return match ? match.label : key;
}

function syncOverlayContextClasses() {
  const el = rootRef.value;
  if (!el) {
    overlayContextClassSnapshot.value = [];
    return;
  }
  const skip = new Set([
    "expand-dropdown",
    "expand-dropdown--open",
    "expand-dropdown--transparent",
  ]);
  overlayContextClassSnapshot.value = [...el.classList].filter((name) => !skip.has(name));
}

function resolveDropdownPlacement(anchorRect) {
  const viewportHeight = window.innerHeight;
  const padding = 15;
  const cap = viewportHeight * 0.5;
  const spaceBelow = viewportHeight - anchorRect.bottom;
  const spaceAbove = anchorRect.top;
  const searchHeight = props.allowSearch ? 48 : 0;
  const estimatedHeight = Math.min(
    Math.max(100, normalizedOptions.value.length * 40 + searchHeight + 16),
    cap,
  );
  const minPreferredSpace = estimatedHeight + padding;
  const expandUpward = spaceBelow >= minPreferredSpace
    ? false
    : spaceAbove >= minPreferredSpace
      ? true
      : spaceAbove > spaceBelow;
  const availableSpace = expandUpward ? spaceAbove : spaceBelow;
  const dropdownMaxHeight = Math.max(
    0,
    Math.min(availableSpace - padding, cap),
  );
  return { expandUpward, dropdownMaxHeight };
}

function openPanel() {
  if (props.disabled || open.value) {
    return;
  }
  const anchor = anchorRef.value;
  if (anchor) {
    const placement = resolveDropdownPlacement(anchor.getBoundingClientRect());
    expandUpward.value = placement.expandUpward;
    dropdownMaxHeight.value = placement.dropdownMaxHeight;
  } else {
    expandUpward.value = false;
    dropdownMaxHeight.value = null;
  }
  panelOpen.value = false;
  isExpanded.value = true;
  syncOverlayContextClasses();
  updateOverlayPosition();
  open.value = true;
  void nextTick().then(() => {
    panelOpen.value = true;
    if (props.transparent) {
      overlayTriggerRef.value?.focus();
    }
  });
}

function togglePanel() {
  if (props.disabled) {
    return;
  }
  if (open.value && !isExpanded.value) {
    // Clicked while it closes: open it again
    isExpanded.value = true;
    panelOpen.value = true;
    return;
  }
  if (open.value) {
    close();
    return;
  }
  openPanel();
}

/** Without an open list the key is for the dialog around it */
function onEscape(event) {
  if (!isExpanded.value) return;
  event.preventDefault();
  close();
}

function close() {
  if (!open.value) {
    return;
  }
  isExpanded.value = false;
  if (!panelOpen.value) {
    finishClose();
    return;
  }
  panelOpen.value = false;
}

function finishClose() {
  open.value = false;
  panelOpen.value = false;
  isExpanded.value = false;
  searchQuery.value = "";
  overlayStyle.value = {};
  overlayAnchorStyle.value = {};
  expandUpward.value = false;
  dropdownMaxHeight.value = null;
  unobservePanelResize();
  if (props.transparent) {
    void nextTick().then(() => triggerRef.value?.focus());
  }
}

function onPanelAfterLeave() {
  if (!panelOpen.value) {
    finishClose();
  }
}

function enter(el, done) {
  if (props.allowSearch) {
    menuOptionsRef.value?.focusSearch();
  }
  popEnter(el, () => {
    updateOverlayPosition();
    done();
  }, EXPAND_OPEN_MS, PANEL_FROM_SCALE_X);
}

function leave(el, done) {
  popLeave(el, done, EXPAND_CLOSE_MS, PANEL_FROM_SCALE_X);
}

function observePanelResize() {
  const panel = panelRef.value;
  if (panel && panelResizeObserver.value) {
    panelResizeObserver.value.observe(panel);
  }
}

function unobservePanelResize() {
  panelResizeObserver.value?.disconnect();
}

function updateOverlayPosition() {
  const anchor = anchorRef.value;
  if (!anchor) {
    return;
  }
  const anchorRect = anchor.getBoundingClientRect();
  const viewportHeight = window.innerHeight;
  if (open.value) {
    const placement = resolveDropdownPlacement(anchorRect);
    expandUpward.value = placement.expandUpward;
    dropdownMaxHeight.value = placement.dropdownMaxHeight;
  }
  const style = {
    position: "fixed",
    left: `${anchorRect.left}px`,
    width: `${anchorRect.width}px`,
    zIndex: 1000,
  };
  if (props.transparent) {
    if (expandUpward.value) {
      style.bottom = `${viewportHeight - anchorRect.bottom}px`;
    } else {
      style.top = `${anchorRect.top}px`;
    }
    overlayAnchorStyle.value = {
      minHeight: `${anchorRect.height}px`,
    };
  } else if (expandUpward.value) {
    style.bottom = `${viewportHeight - anchorRect.top + 1}px`;
  } else {
    style.top = `${anchorRect.bottom - 1}px`;
  }
  overlayStyle.value = style;
}

function onViewportChange() {
  if (open.value) {
    updateOverlayPosition();
  }
}

function onDocumentMouseDown(event) {
  if (!open.value) {
    return;
  }
  const overlay = overlayRef.value;
  const anchor = anchorRef.value;
  if (overlay?.contains(event.target) || anchor?.contains(event.target)) {
    return;
  }
  close();
}

function selectOption(option) {
  if (option.disabled) {
    return;
  }
  if (props.allowMultiple) {
    const key = optionKey(option.value);
    const next = [...normalizedModelArray.value];
    const index = next.indexOf(key);
    if (index >= 0) {
      next.splice(index, 1);
    } else {
      next.push(key);
    }
    const values = next.map((entryKey) => {
      const match = normalizedOptions.value.find(
        (item) => optionKey(item.value) === entryKey,
      );
      return match ? match.value : entryKey;
    });
    emit("update:modelValue", values);
    return;
  }
  emit("update:modelValue", option.value);
  close();
}

watch(open, async (isOpen) => {
  if (isOpen) {
    await nextTick();
    updateOverlayPosition();
  }
});

watch(panelOpen, async (isOpen) => {
  if (isOpen) {
    await nextTick();
    observePanelResize();
    updateOverlayPosition();
  } else {
    unobservePanelResize();
  }
});

watch(() => props.options, async () => {
  if (open.value) {
    await nextTick();
    updateOverlayPosition();
  }
}, { deep: true });

onMounted(() => {
  document.addEventListener("mousedown", onDocumentMouseDown);
  window.addEventListener("resize", onViewportChange);
  window.addEventListener("scroll", onViewportChange, true);
  panelResizeObserver.value = new ResizeObserver(() => {
    if (open.value) {
      updateOverlayPosition();
    }
  });
});

onBeforeUnmount(() => {
  document.removeEventListener("mousedown", onDocumentMouseDown);
  window.removeEventListener("resize", onViewportChange);
  window.removeEventListener("scroll", onViewportChange, true);
  unobservePanelResize();
  panelResizeObserver.value = null;
});
</script>

<style scoped>
.expand-dropdown {
  position: relative;
  width: 100%;
  min-width: 0;
}

.menu-panel {
  background-color: var(--background);
  padding: var(--space-2);
  display: flex;
  flex-direction: column;
  width: 100%;
  min-width: 0;
  max-width: 100%;
  box-sizing: border-box;
}

.expand-dropdown-anchor {
  box-sizing: border-box;
  border: var(--borderWidth) solid var(--inputBorder);
  justify-content: center;
  transition:
    border-bottom-left-radius 0.3s cubic-bezier(0.4, 0, 0.2, 1),
    border-bottom-right-radius 0.3s cubic-bezier(0.4, 0, 0.2, 1),
    border-top-left-radius 0.3s cubic-bezier(0.4, 0, 0.2, 1),
    border-top-right-radius 0.3s cubic-bezier(0.4, 0, 0.2, 1),
    border-bottom-color 0.3s cubic-bezier(0.4, 0, 0.2, 1),
    border-top-color 0.3s cubic-bezier(0.4, 0, 0.2, 1);
  padding: 0;
  border-radius: var(--radius-control);
}

.expand-dropdown--open .expand-dropdown-anchor:not(.expand-upward) {
  position: relative;
  z-index: 1000;
  border-bottom-left-radius: 0 !important;
  border-bottom-right-radius: 0 !important;
  border-bottom-color: var(--background);
}

.expand-dropdown--open .expand-dropdown-anchor.expand-upward {
  position: relative;
  z-index: 1000;
  border-top-left-radius: 0 !important;
  border-top-right-radius: 0 !important;
  border-top-color: var(--background);
  border-bottom-color: var(--inputBorder);
}

.expand-dropdown-anchor--placeholder {
  visibility: hidden;
}

.expand-dropdown--open .expand-dropdown-anchor--placeholder {
  z-index: auto;
  border: none !important;
  box-shadow: none !important;
  background-color: transparent !important;
  padding: 0 !important;
  border-radius: 0 !important;
}

.expand-dropdown-trigger {
  /* The border already shows the shape, so hover draws no second one inside it. */
  --hover-shadow: none;

  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-2);
  width: 100%;
  padding: 0 var(--space-4);
  text-align: left;
  cursor: pointer;
  min-height: calc(var(--control-height) - 2 * var(--borderWidth));
}

.expand-dropdown-trigger:disabled,
.expand-dropdown-trigger[disabled] {
  cursor: not-allowed;
  opacity: 0.6;
}

.expand-dropdown-anchor--placeholder .expand-dropdown-trigger {
  padding: 0;
}

.expand-dropdown--transparent:not(.expand-dropdown--open) .expand-dropdown-trigger {
  padding: 0;
  color: inherit;
}

.expand-dropdown-overlay {
  display: flex;
  flex-direction: column;
  box-sizing: border-box;
  background: transparent;
  overflow: visible;
  z-index: 1000;
}

/* Above the anchor: grows from the bottom, with the options over the anchor. */
.expand-dropdown-overlay.expand-upward {
  flex-direction: column-reverse;
}

.expand-dropdown-body {
  box-sizing: border-box;
  overflow: hidden;
  width: 100%;
  background-color: var(--background);
  border: var(--borderWidth) solid var(--inputBorder);
  padding: var(--space-1) var(--space-2) var(--space-2);
  justify-content: flex-start;
  align-items: stretch;
  box-shadow: var(--shadow-md);
  border-radius: var(--radius-control);
}

.expand-dropdown-body:not(.expand-upward) {
  transform-origin: top center;
  margin-top: -2px;
  border-width: 0 var(--borderWidth) var(--borderWidth);
  border-top-left-radius: 0 !important;
  border-top-right-radius: 0 !important;
}

.expand-dropdown-body.expand-upward {
  transform-origin: bottom center;
  margin-bottom: -2px;
  border-width: var(--borderWidth) var(--borderWidth) 0;
  border-bottom-left-radius: 0 !important;
  border-bottom-right-radius: 0 !important;
  margin-top: 0;
  padding-top: var(--space-2);
  padding-bottom: var(--space-1);
}

.expand-dropdown-trigger-label {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--textPrimary);
}

.expand-dropdown-chevron {
  flex-shrink: 0;
  font-size: var(--symbol-md);
  color: var(--textSecondary);
  padding: 0;
  border-radius: 0;
  transform: rotate(0deg);
  transition: transform 0.3s cubic-bezier(0.4, 0, 0.2, 1);
}

.expand-dropdown-trigger.action i {
  padding: 0;
  border-radius: 0;
}

.expand-dropdown-chevron--open {
  transform: rotate(180deg);
}

/* Transparent anchor only when closed; full surface styling while open */
.expand-dropdown--transparent:not(.expand-dropdown--open) .expand-dropdown-anchor {
  border: none;
  box-shadow: none;
  background-color: transparent;
  border-radius: 0;
  padding: 0;
}

.expand-dropdown--transparent:not(.expand-dropdown--open) .expand-dropdown-trigger-label,
.expand-dropdown--transparent:not(.expand-dropdown--open) .expand-dropdown-chevron {
  color: inherit;
}
</style>
