<template>
  <div class="menu-option-list">
    <div v-if="allowSearch" class="menu-option-list-search">
      <input
        ref="searchInput"
        :value="searchQuery"
        type="search"
        class="input menu-option-list-search-input"
        :placeholder="resolvedSearchPlaceholder"
        @input="emit('update:searchQuery', $event.target.value)"
        @keydown.esc.prevent="emit('close')"
      />
    </div>
    <div class="menu-option-list-scroll" :style="scrollStyle">
      <button
        v-for="option in filteredOptions"
        :key="optionKey(option.value)"
        type="button"
        role="option"
        class="action menu-option"
        :class="{
          'menu-option--selected': isSelected(option.value),
          'menu-option--disabled': option.disabled,
        }"
        :aria-selected="isSelected(option.value) ? 'true' : 'false'"
        :disabled="option.disabled"
        @click="emit('option-select', option)"
      >
        <span>{{ option.label }}</span>
      </button>
      <p v-if="filteredOptions.length === 0" class="menu-option-list-empty">
        {{ resolvedEmptyLabel }}
      </p>
    </div>
  </div>
</template>

<script setup vapor>
import { computed, useTemplateRef } from "vue";
import { useI18n } from "@/i18n/index.ts";

const props = defineProps({
  options: {
    type: Array,
    default: () => [],
  },
  selectedKeys: {
    type: Array,
    default: () => [],
  },
  allowSearch: {
    type: Boolean,
    default: false,
  },
  searchQuery: {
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
  maxHeight: {
    type: Number,
    default: undefined,
  },
});

const emit = defineEmits({
  "option-select": (_option) => true,
  "update:searchQuery": (_query) => true,
  close: () => true,
});

const { t } = useI18n();
const searchInputRef = useTemplateRef("searchInput");

const resolvedSearchPlaceholder = computed(() => props.searchPlaceholder || t("general.search"));
const resolvedEmptyLabel = computed(() => props.emptyLabel || t("search.noResults"));

const normalizedOptions = computed(() => (props.options || []).map((option) => ({
  value: option.value,
  label: option.label,
  disabled: !!option.disabled,
})));

const filteredOptions = computed(() => {
  const query = props.searchQuery.trim().toLowerCase();
  if (!props.allowSearch || !query) {
    return normalizedOptions.value;
  }
  return normalizedOptions.value.filter((option) => {
    return String(option.label).toLowerCase().includes(query);
  });
});

const scrollStyle = computed(() => {
  if (props.maxHeight !== undefined  && props.maxHeight !== null) {
    return { maxHeight: `${props.maxHeight}px` };
  }
  return {};
});

function optionKey(value) {
  return String(value);
}

function isSelected(value) {
  return props.selectedKeys.includes(optionKey(value));
}

function focusSearch() {
  searchInputRef.value?.focus();
}

defineExpose({ focusSearch });
</script>

<style scoped>
.menu-option-list {
  display: flex;
  flex-direction: column;
  width: 100%;
  min-width: 0;
}

.menu-option-list-search {
  padding: 0 var(--space-1) var(--space-1);
}

.menu-option-list-search-input {
  width: 100%;
  margin-top: var(--space-half);
}

.menu-option-list-scroll {
  display: flex;
  flex-direction: column;
  gap: var(--space-half);
  max-height: 14rem;
  overflow-y: auto;
  scrollbar-width: none;
}

.menu-option-list-scroll::-webkit-scrollbar {
  display: none;
}

.menu-option-list :deep(.menu-option) {
  display: flex;
  align-items: center;
  justify-content: flex-start;
  width: 100%;
  padding: var(--space-2);
  color: var(--textPrimary);
  font: inherit;
  font-size: var(--text-sm);
}

/* Match listing/search hover inset so scale(1.02) does not clip in the scroll pane */

.menu-option-list :deep(.menu-option span) {
  color: var(--textPrimary);
}

.menu-option-list :deep(.menu-option--selected) {
  background-color: var(--selectedBackground);
  font-weight: var(--weight-normal);
}

.menu-option-list :deep(.menu-option--disabled) {
  opacity: 0.45;
  cursor: not-allowed;
}

.menu-option-list-empty {
  margin: var(--space-1) var(--space-2);
  font-size: var(--text-sm);
  color: var(--textSecondary);
}
</style>
