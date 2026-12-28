<template>
  <div class="icon-browser" :class="{ compact }">
    <div class="search-box">
      <i class="material-symbols search-icon">search</i>
      <input
        ref="searchInput"
        v-model="search"
        type="text"
        class="input"
        :placeholder="t('tools.materialIconPicker.searchPlaceholder')"
      />
      <button v-if="search" type="button" class="button button--outline clear-button" @click="search = ''">
        <i class="material-symbols">close</i>
      </button>
    </div>

    <p class="results-info">
      <template v-if="search">
        {{ t("tools.materialIconPicker.showingResults", { count: shown.length }) }}
      </template>
      <template v-else>{{ t("tools.materialIconPicker.popularIcons", { count: materialSymbols.length }) }}</template>
    </p>

    <EmptyState
      v-if="!customName && shown.length === 0"
      icon="search_off"
      :text="t('tools.materialIconPicker.noResults')"
    />
    <!-- A new grid for each search: the icon font draws a changed name late -->
    <div v-else :key="query" class="icon-grid">
      <div
        v-if="customName"
        class="icon-card clickable custom-icon"
        :title="t('tools.materialIconPicker.useCustomIcon', { name: customName })"
        @click="emit('pick', customName)"
      >
        <i class="icon-display" :class="getIconClass()">{{ customName }}</i>
        <span class="icon-name">{{ customName }}</span>
        <span class="custom-badge">{{ t("tools.materialIconPicker.custom") }}</span>
      </div>
      <div
        v-for="name in shown"
        :key="name"
        class="icon-card clickable"
        :title="name"
        @click="emit('pick', name)"
      >
        <i class="icon-display" :class="getIconClass()">{{ name }}</i>
        <span class="icon-name">{{ name }}</span>
      </div>
    </div>
  </div>
</template>

<script setup vapor lang="ts">
import { useI18n } from "@/i18n/index.ts";
import { computed, nextTick, onMounted, ref, useTemplateRef } from "vue";
import EmptyState from "@/components/EmptyState.vue";
import { getIconClass, materialSymbols } from "@/utils/material-symbols.js";

/** The icons of the icon font with a search field. A name that is not in the list can be used too. */
const props = defineProps<{
  /** Small cards for a dialog, with the search field focused. */
  compact?: boolean;
  /** The most icons to show at once. */
  limit?: number;
}>();
const emit = defineEmits<{ pick: [name: string] }>();

const { t } = useI18n();

const search = ref("");
const searchInput = useTemplateRef<HTMLInputElement>("searchInput");
const query = computed(() => search.value.trim());

const shown = computed(() => {
  const wanted = query.value.toLowerCase();
  const found = wanted ? materialSymbols.filter((name) => name.toLowerCase().includes(wanted)) : materialSymbols;
  return props.limit ? found.slice(0, props.limit) : found;
});
const customName = computed(() => {
  const wanted = query.value.toLowerCase();
  return materialSymbols.some((name) => name.toLowerCase() === wanted) ? "" : query.value;
});

onMounted(async () => {
  if (!props.compact) return;
  await nextTick();
  searchInput.value?.focus();
});
</script>

<style scoped>
.search-box {
  position: relative;
  margin: var(--space-4) 0;
}

.search-box .input {
  padding-inline: var(--space-8);
}

.search-icon,
.clear-button {
  position: absolute;
  top: 50%;
  transform: translateY(-50%);
}

.search-icon {
  left: var(--space-3);
  color: var(--textSecondary);
  font-size: var(--symbol-md);
  pointer-events: none;
}

.clear-button {
  right: var(--space-1);
  min-width: auto;
  padding: var(--space-1);
  border: 0;
  background: transparent;
}

.clear-button .material-symbols {
  font-size: var(--symbol-md);
}

.results-info {
  margin: 0 0 var(--space-4);
  color: var(--textSecondary);
  font-size: var(--text-sm);
}

.icon-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(100px, 1fr));
  gap: var(--space-3);
}

.icon-card {
  position: relative;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: var(--space-2);
  padding: var(--space-4) var(--space-2);
  border: 1px solid var(--divider);
  border-radius: var(--radius-md);
  background: var(--surfaceSecondary);
}

.icon-display {
  color: var(--primaryColor);
  font-size: var(--symbol-xl);
}

.icon-name {
  max-width: 100%;
  overflow: hidden;
  color: var(--textSecondary);
  font-size: var(--text-xs);
  line-height: 1.2;
  overflow-wrap: break-word;
  text-align: center;
  text-overflow: ellipsis;
}

.compact .icon-grid {
  grid-template-columns: repeat(auto-fill, minmax(70px, 1fr));
  gap: var(--space-2);
}

.compact .icon-card {
  gap: var(--space-1);
  padding: var(--space-2) var(--space-1);
}

.compact .icon-display {
  font-size: var(--symbol-lg);
}

.custom-icon {
  border-color: var(--primaryColor);
  border-style: dashed;
}

.custom-badge {
  position: absolute;
  top: var(--space-1);
  right: var(--space-1);
  padding: var(--space-half) var(--space-2);
  border-radius: var(--radius-full);
  background: var(--primaryColor);
  color: var(--onPrimary);
  font-size: var(--text-xs);
  text-transform: uppercase;
}
</style>
