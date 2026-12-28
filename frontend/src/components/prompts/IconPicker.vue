<template>
  <div class="card-content">
    <p>{{ $t('sidebar.pickIconDescription') }}</p>

    <!-- External Link -->
    <div class="external-link-banner">
      <i class="material-symbols">open_in_new</i>
      <span>{{ $t('tools.materialIconPicker.browseFullLibrary') }}</span>
      <a href="https://fonts.google.com/icons" target="_blank" rel="noopener noreferrer">
        {{ $t('tools.materialIconPicker.iconLibraryUrl') }}
      </a>
    </div>

    <!-- Search Box -->
    <div class="search-box">
      <i class="material-symbols search-icon">search</i>
      <input
        v-model="searchQuery"
        type="text"
        :placeholder="$t('tools.materialIconPicker.searchPlaceholder')"
        class="input"
        ref="searchInput"
        style="padding-left: 2.5em;"
      />
      <button
        type="button"
        v-if="searchQuery"
        @click="searchQuery = ''"
        class="button button--flat clear-button"
      >
        <i class="material-symbols">close</i>
      </button>
    </div>

    <!-- Results Info -->
    <div class="results-info">
      <span v-if="searchQuery">
        {{ $t('tools.materialIconPicker.showingResults', { count: visibleIcons.length }) }}
      </span>
      <span v-else>
        {{ $t('tools.materialIconPicker.popularIcons', { count: filteredIcons.length }) }}
      </span>
    </div>

    <!-- Icon Grid -->
    <div class="icon-grid" :key="searchQueryKey">
      <!-- Custom Icon Preview (if searching and doesn't exactly match existing) -->
      <div
        v-if="showCustomPreview"
        class="icon-card clickable custom-icon"
        @click="selectIcon(searchQuery.trim())"
        :title="$t('tools.materialIconPicker.useCustomIcon', { name: searchQuery.trim() })"
      >
        <div class="icon-display">
          <i :class="getIconClass(searchQuery.trim())">{{ searchQuery.trim() }}</i>
        </div>
        <div class="icon-name">{{ searchQuery.trim() }}</div>
        <div class="custom-badge">{{ $t('tools.materialIconPicker.custom') }}</div>
      </div>

      <!-- Popular Icons -->
      <div
        v-for="iconName in visibleIcons"
        :key="iconName"
        class="icon-card clickable"
        @click="selectIcon(iconName)"
        :title="iconName"
      >
        <div class="icon-display">
          <i :class="getIconClass(iconName)">{{ iconName }}</i>
        </div>
        <div class="icon-name">{{ iconName }}</div>
      </div>
    </div>

    <!-- Empty State -->
    <div v-if="!showCustomPreview && visibleIcons.length === 0" class="empty-state">
      <i class="material-symbols">search_off</i>
      <p>{{ $t('tools.materialIconPicker.noResults') }}</p>
    </div>
  </div>

  <div class="card-actions">
    <button
      type="button"
      @click="closeTopPrompt"
      class="button button--flat button--grey"
      :aria-label="$t('general.cancel')"
      :title="$t('general.cancel')"
    >
      {{ $t("general.cancel") }}
    </button>
  </div>
</template>

<script>
import {
  materialSymbols,
  getIconClass,
} from "@/utils/material-symbols.js";
import { mutations } from "@/store/index.ts";

export default {
  name: "IconPicker",
  props: {
    promptId: {
      type: [String, Number],
      default: null,
    },
    onSelect: {
      type: Function,
      required: true,
    },
  },
  data() {
    return {
      searchQuery: "",
      materialSymbols,
    };
  },
  computed: {
    filteredIcons() {
      // Apply search filter
      if (this.searchQuery.trim()) {
        const query = this.searchQuery.toLowerCase();
        return this.materialSymbols.filter((icon) =>
          icon.toLowerCase().includes(query)
        );
      }
      return this.materialSymbols;
    },
    showCustomPreview() {
      // Show custom preview if:
      // 1. User is searching
      // 2. The search term doesn't exactly match any existing icon
      const trimmed = this.searchQuery.trim();
      if (!trimmed) return false;

      // Check if it's an exact match
      const exactMatch = this.materialSymbols.some(
        (icon) => icon.toLowerCase() === trimmed.toLowerCase()
      );

      return !exactMatch;
    },
    visibleIcons() {
      // Limit results for performance (more now that cards are smaller)
      return this.filteredIcons.slice(0, 150);
    },
    searchQueryKey() {
      return this.searchQuery.trim();
    },
  },
  async mounted() {
    // Focus the search input when the picker opens
    await this.$nextTick();
    this.$refs.searchInput?.focus();
  },
  methods: {
    getIconClass,
    selectIcon(iconName) {
      this.onSelect(iconName);
      this.closeTopPrompt();
    },
    closeTopPrompt() {
      mutations.closeTopPrompt();
    },
  },
};
</script>

<style scoped>
.card-content {
  overflow-y: auto;
}

/* External Link Banner */
.external-link-banner {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  padding: var(--space-2) var(--space-4); /* Use button padding */
  background: var(--surfaceSecondary);
  border: 1px solid var(--divider);
  border-radius: var(--radius-md);
  margin-bottom: var(--space-4);
  font-size: var(--text-sm);
  color: var(--textSecondary);
}

.external-link-banner .material-symbols {
  font-size: var(--symbol-md);
  color: var(--primaryColor);
}

.external-link-banner a {
  color: var(--primaryText);
  text-decoration: none;
  font-weight: var(--weight-normal);
  margin-left: auto;
}

.external-link-banner a:hover {
  text-decoration: underline;
}

/* Search Box - uses .input class from _inputs.css */
.search-box {
  position: relative;
  margin: var(--space-4) 0;
}

.search-box .search-icon {
  position: absolute;
  left: 0.75em;
  top: 50%;
  transform: translateY(-50%);
  color: var(--textSecondary);
  pointer-events: none;
  font-size: var(--symbol-md);
}

.clear-button {
  position: absolute;
  right: 0.25em;
  top: 50%;
  transform: translateY(-50%);
  min-width: auto !important;
  padding: var(--space-1) !important;
}

.clear-button .material-symbols {
  font-size: var(--symbol-md);
}

/* Results Info */
.results-info {
  margin-bottom: var(--space-4);
  color: var(--textSecondary);
  font-size: var(--text-sm);
}

/* Icon Grid */
.icon-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(70px, 1fr));
  gap: var(--space-2);
}

/* Uses .clickable hover effect from styles.css */
.icon-card {
  position: relative;
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: var(--space-2) var(--space-1);
  background: var(--surfaceSecondary);
  border: 1px solid var(--divider);
  border-radius: var(--radius-md);
}

.icon-display {
  font-size: var(--symbol-lg);
  color: var(--primaryColor);
  margin-bottom: var(--space-1);
  display: flex;
  align-items: center;
  justify-content: center;
  height: 1em;
}

.icon-name {
  font-size: var(--text-xs);
  color: var(--textSecondary);
  text-align: center;
  overflow-wrap: break-word;
  line-height: 1.1;
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  display: -webkit-box;
  line-clamp: 2;
  -webkit-box-orient: vertical;
}

/* Custom Icon Badge */
.icon-card.custom-icon {
  border-color: var(--primaryColor);
  border-style: dashed;
}

.custom-badge {
  position: absolute;
  top: 0.25em;
  right: 0.25em;
  background: var(--primaryColor);
  color: var(--onColor);
  padding: var(--space-half) var(--space-2);
  border-radius: var(--radius-md);
  font-size: var(--text-xs);
  font-weight: var(--weight-normal);
  text-transform: uppercase;
}

/* Empty State */
</style>
