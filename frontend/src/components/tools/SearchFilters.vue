<template>
  <div class="search-filters">
    <slot name="before" />
    <SearchOption :label="t('general.type', { suffix: '' })">
      <ExpandDropdown
        v-model="filters.selectedMediaTypes"
        :options="mediaTypeOptions"
        allow-multiple
        empty-means-all
        :all-selected-label="t('search.allFileTypes')"
        :disabled="foldersOnly"
        :aria-label="t('search.allFileTypes')"
      />
      <ExpandDropdown
        v-model="filters.entryTypeFilter"
        :options="entryTypeOptions"
        all-value="all"
        :all-selected-label="t('search.filesAndFolders')"
        :aria-label="t('search.filesAndFolders')"
      />
    </SearchOption>
    <SearchOption :label="t('files.lastModified')">
      <ExpandDropdown v-model="datePreset" :options="dateOptions" :aria-label="t('files.lastModified')" />
      <div v-if="datePreset === 'custom'" class="search-filters__pair">
        <label class="sizeInputWrapper">
          <span>{{ t("search.newerThanDate") }}</span>
          <input class="sizeInput input" v-model="filters.modifiedNewerThan" type="date" />
        </label>
        <label class="sizeInputWrapper">
          <span>{{ t("search.olderThanDate") }}</span>
          <input class="sizeInput input" v-model="filters.modifiedOlderThan" type="date" />
        </label>
      </div>
    </SearchOption>
    <SearchOption :label="t('general.size', { suffix: '' })">
      <div class="search-filters__pair">
        <label class="sizeInputWrapper">
          <span>{{ t("search.largerThan") }}</span>
          <!-- i18n-ignore -->
          <input class="sizeInput input" v-model="filters.largerThan" type="number" min="0" placeholder="MB" />
        </label>
        <label class="sizeInputWrapper">
          <span>{{ t("search.smallerThan") }}</span>
          <!-- i18n-ignore -->
          <input class="sizeInput input" v-model="filters.smallerThan" type="number" min="0" placeholder="MB" />
        </label>
      </div>
    </SearchOption>
    <div class="settings-items">
      <slot name="extra-settings" />
      <ToggleSwitch
        class="item"
        v-model="filters.useWildcardSearch"
        :name="t('search.useWildcardSearch')"
        :description="t('search.useWildcardSearchDescription')"
      />
      <ToggleSwitch
        class="item"
        v-model="filters.caseExactSearch"
        :name="t('search.caseExact')"
        :description="t('search.caseExactDescription')"
      />
    </div>
  </div>
</template>

<script setup vapor lang="ts">
import { computed } from "vue";
import { useI18n } from "@/i18n/index.ts";
import ExpandDropdown from "@/components/settings/ExpandDropdown.vue";
import ToggleSwitch from "@/components/settings/ToggleSwitch.vue";
import SearchOption from "@/components/tools/SearchOption.vue";
import { useSearchFilterOptions } from "@/composables/useSearchFilterOptions.ts";
import type { SearchFilters } from "@/composables/useSearchFilters.ts";

/** The date fields are open although their range is one of the presets */
const customDates = defineModel<boolean>("customDates", { required: true });
const props = defineProps<{ filters: SearchFilters }>();
defineSlots<{ before?(): unknown; "extra-settings"?(): unknown }>();
defineOptions({ name: "search-filters" });
const filters = props.filters;

const { t } = useI18n();
const { entryTypeOptions, mediaTypeOptions, dateOptions, currentDatePreset, setDatePreset } = useSearchFilterOptions(filters);

const foldersOnly = computed(() => filters.entryTypeFilter === "type:folder");
const datePreset = computed({
  get: () => (customDates.value ? "custom" : currentDatePreset.value),
  set: (id: string) => {
    customDates.value = id === "custom";
    setDatePreset(id);
  },
});
</script>

<style scoped>
.search-filters {
  display: flex;
  flex-direction: column;
  gap: var(--space-3);
  box-sizing: border-box;
  width: 100%;
}

.search-filters__pair {
  display: flex;
  flex: 1 1 100%;
  flex-wrap: wrap;
  gap: var(--space-2);
}

.sizeInputWrapper {
  flex: 1 1 12rem;
  gap: var(--space-2);
  margin: 0;
  padding: 0 var(--space-1) 0 var(--space-4);
  font-size: var(--text-sm);
  white-space: nowrap;
}

.sizeInputWrapper .sizeInput {
  flex: 1;
  min-width: 0;
}
</style>
