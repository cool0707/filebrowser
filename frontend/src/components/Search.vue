<template>
  <div
    v-if="active"
    id="search"
    :class="{ active, ongoing: isRunning, 'prompt-open': promptOpen, halloween: eventTheme === 'halloween' }"
    :style="barPosition"
    @click="clearContext"
    @keydown.esc="onEscape"
  >
    <form v-if="optionsOpen" class="search-options" :aria-label="t('search.options')" @submit.prevent="showAllResults">
      <div class="search-options__title">
        <h3>{{ t("search.options") }}</h3>
        <button type="button" class="action" @click="optionsOpen = false" :aria-label="t('general.close', { suffix: '' })" :title="t('general.close', { suffix: '' })">
          <i class="material-symbols">close</i>
        </button>
      </div>
      <div class="search-options__fields">
        <SearchFilters v-model:custom-dates="customDates" :filters="filters">
          <template #before>
            <SearchOption :label="t('general.name', { suffix: '' })">
              <input
                class="input"
                type="text"
                :value="value"
                @input="onInput"
                :aria-label="t('general.name', { suffix: '' })"
                :placeholder="t('general.search', { suffix: '...' })"
              />
            </SearchOption>
            <SearchOption :label="t('search.location')">
              <ExpandDropdown
                :model-value="locationId"
                :options="locationOptions"
                :aria-label="t('search.location')"
                @update:model-value="updateSource"
              />
            </SearchOption>
          </template>
          <template #extra-settings>
            <ToggleSwitch
              class="item"
              v-model="showPreviewImages"
              :name="t('search.showPreviewImages')"
              :description="t('search.showPreviewImagesDescription')"
            />
          </template>
        </SearchFilters>
      </div>
      <DialogActions
        :cancel-label="t('general.reset', { suffix: '' })"
        :confirm-label="t('general.search', { suffix: '' })"
        :confirm-disabled="!canSearch"
        @cancel="resetOptions"
        @confirm="showAllResults"
      />
    </form>

    <div v-show="!optionsOpen" class="search-panel">
      <div class="search-input-container">
        <button v-if="isMobile" type="button" class="action" @click="close" :aria-label="t('general.close', { suffix: '' })"
          :title="t('general.close', { suffix: '' })">
          <i class="material-symbols">arrow_back</i>
        </button>
        <i v-else class="material-symbols">search</i>
        <input id="search-input" type="text" autocomplete="off" enterkeyhint="search"
          @keydown.enter="onEnter" :value="value" @input="onInput" ref="input" :autofocus="active"
          aria-label="search input" :placeholder="t('general.search', { suffix: '...' })" />
        <div v-if="eventTheme === 'halloween'" class="halloween-eyes" aria-hidden="true">
          <div class="eye"><div class="pupil"></div></div>
          <div class="eye right"><div class="pupil"></div></div>
        </div>
        <button v-if="!disableSearchOptions" type="button" class="action search-options-button" :class="{ 'has-options': hasHiddenOptions }"
          @click="openOptions()" :aria-label="t('search.options')" :title="t('search.options')">
          <i class="material-symbols">tune</i>
        </button>
        <button v-if="!isMobile" type="button" class="action" @click="close" :aria-label="t('general.close', { suffix: '' })"
          :title="t('general.close', { suffix: '' })">
          <i class="material-symbols">close</i>
        </button>
      </div>

      <div class="search-chips">
        <div v-for="chip in chips" :key="chip.id" class="search-chip" :class="{ 'search-chip--set': chip.isSet }" :data-chip="chip.id">
          <PickMenu :label="`${chip.title}: ${chip.label}`" :title="chip.title" :groups="chip.groups" @pick="chip.pick">
            <span>{{ chip.label }}</span>
            <i class="material-symbols" aria-hidden="true">arrow_drop_down</i>
          </PickMenu>
        </div>
      </div>

      <div id="results">
        <div id="result-list" ref="resultListEl">
          <!-- Loading icon when search is ongoing -->
          <LoadingSpinner v-if="isEmpty && showSpinner" size="medium" />
          <!-- Message when no results are found -->
          <div class="searchPrompt" v-show="isEmpty && !showSpinner && !showRecent">
            <p>{{ noneMessage }}</p>
            <HelpTooltipIcon :text="searchHelpText" />
          </div>
          <section v-if="showRecent" class="recent-searches" :aria-label="t('search.recent')">
            <div class="recent-searches__title">
              <span>{{ t("search.recent") }}</span>
              <button type="button" class="action search-link" @click="clearRecent">{{ t("search.clearRecent") }}</button>
            </div>
            <ul>
              <li v-for="term in recentSearches" :key="term" class="recent-search">
                <button type="button" class="action recent-search__term" @click="useRecent(term, !isMobile)">
                  <i class="material-symbols" aria-hidden="true">history</i>
                  <span>{{ term }}</span>
                </button>
                <!-- Phones: tapping the term hides the keyboard, the arrow is to go on typing -->
                <button v-if="isMobile" type="button" class="action" @click="useRecent(term, true)"
                  :aria-label="t('search.editRecent', { term })" :title="t('search.editRecent', { term })">
                  <i class="material-symbols">north_west</i>
                </button>
                <button v-else type="button" class="action recent-search__remove" @click="removeRecent(term)"
                  :aria-label="t('search.removeRecent', { term })" :title="t('search.removeRecent', { term })">
                  <i class="material-symbols">close</i>
                </button>
              </li>
            </ul>
          </section>
          <!-- List of search results -->
          <ul v-show="results.length > 0">
            <li
              v-for="(s, k) in results"
              :key="`${s.source}::${s.path}`"
              class="search-entry clickable"
              :class="{
                active: activeStates[k],
                'current-item': itemState[k] || k === highlightedIndex,
                'large-icons': showPreviewImages,
                'small-icons': !showPreviewImages
              }"
              :aria-label="resultName(s)"
              :data-result-index="k"
            >
              <a
                :href="getItemUrl(s)"
                @click="openResult($event, k)"
              >
                <Icon
                  :mimetype="s.type"
                  :filename="baseName(s.path)"
                  :path="s.path"
                  :has-preview="showPreviewImages && (s.hasPreview || false)"
                  :thumbnail-url="showPreviewImages ? getThumbnailUrl(s) : ''"
                />
                <span class="search-entry__text">
                  <span class="search-entry__name">{{ resultName(s) }}</span>
                  <span class="search-entry__detail">{{ folderOf(s) }}</span>
                </span>
                <span class="search-entry__end">
                  <time v-if="s.modified" :datetime="s.modified">{{ getters.getTime(s.modified) }}</time>
                  <span>{{ humanSize(s.size) }}</span>
                </span>
              </a>
            </li>
          </ul>
        </div>
      </div>

      <div class="search-footer">
        <button v-if="!disableSearchOptions" type="button" class="action search-link" @click="openOptions()">
          {{ t("search.options") }}
        </button>
        <button type="button" class="action search-link search-link--end" :disabled="!canSearch" @click.stop="showAllResults">
          <i class="material-symbols" aria-hidden="true">keyboard_return</i>
          {{ t("search.allResults") }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup vapor lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, toRefs, useTemplateRef, watch, type Ref } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { useListingContextMenu } from "@/composables/useListingContextMenu.ts";
import { useSearchFilterOptions } from "@/composables/useSearchFilterOptions.ts";
import { useSearchFilters } from "@/composables/useSearchFilters.ts";
import { useSearchRequest } from "@/composables/useSearchRequest.ts";
import { resourcesApi, toolsApi } from "@/api/index.js";
import DialogActions from "@/components/DialogActions.vue";
import HelpTooltipIcon from "@/components/HelpTooltipIcon.vue";
import Icon from "@/components/files/Icon.vue";
import LoadingSpinner from "@/components/LoadingSpinner.vue";
import PickMenu, { type PickItem } from "@/components/PickMenu.vue";
import SearchFilters from "@/components/tools/SearchFilters.vue";
import SearchOption from "@/components/tools/SearchOption.vue";
import ExpandDropdown from "@/components/settings/ExpandDropdown.vue";
import ToggleSwitch from "@/components/settings/ToggleSwitch.vue";
import { router } from "@/router/index.ts";
import { getters, mutations, state } from "@/store/index.ts";
import type { FileListItem } from "@/store/types.ts";
import { url } from "@/utils/index.ts";
import { globalVars } from "@/utils/constants.ts";
import { debounce } from "@/utils/debounce.js";
import {
  addRecentSearch, clearRecentSearches, loadRecentSearches, removeRecentSearch,
} from "@/utils/recentSearches.ts";
import { sortedItems } from "@/utils/sort.ts";
import { getHumanReadableFilesize } from "@/utils/filesizes.js";
import { isTypeAheadSessionActive } from "@/utils/listingTypeAhead.js";
import { shouldIgnoreOutsideTap } from "@/utils/tooltipHelp.js";

defineOptions({ name: "search" });

interface SearchResult {
  source?: string;
  path: string;
  type: string;
  size?: number;
  modified?: string;
  created?: string;
  hasPreview?: boolean;
}

const { t } = useI18n();

const resultListEl = useTemplateRef<HTMLElement>("resultListEl");
const input = useTemplateRef<HTMLInputElement>("input");
const noneMessage = ref(t("search.typeToSearch", { minSearchLength: globalVars.minSearchLength }));
const showPreviewImages = ref(false);
const optionsOpen = ref(false);
const customDates = ref(false);
const value = ref("");
const results = ref<SearchResult[]>([]);
const selectedSource = ref("");
const highlightedIndex = ref(-1);
let restoring = false;

// Coalesce fast typing; short, so that results appear to follow each character.
const debouncedSubmit = debounce(() => submit(), 100);
const { filters, buildRequest, toRouteQuery, applyRouteQuery } = useSearchFilters({ onChange: () => void submitNow() });
const { entryTypeOptions, mediaTypeOptions, dateOptions, currentDatePreset, setDatePreset } = useSearchFilterOptions(filters);
const { isRunning, run: runSearchRequest, abort: abortSearch } = useSearchRequest();
// Most searches finish in an instant: showing the spinner for those would only flicker.
const showSpinner = ref(false);
watch(isRunning, (running, _, onCleanup) => {
  if (!running) {
    showSpinner.value = false;
    return;
  }
  const timer = setTimeout(() => { showSpinner.value = true; }, 200);
  onCleanup(() => clearTimeout(timer));
});

const formRefs: Record<string, Ref<unknown>> = {
  value, results, noneMessage, selectedSource, ...toRefs(filters), showPreviewImages, customDates,
};

const eventTheme = computed(() => getters.eventTheme());
const disableSearchOptions = computed(() => state.user?.disableSearchOptions);
const active = computed(() => state.isSearchActive);
const isMobile = computed(() => getters.isMobile());
const canSearch = computed(() => {
  const term = value.value.trim();
  return term !== "" && term.length >= globalVars.minSearchLength;
});
const isEmpty = computed(() => results.value.length === 0);
const recentSearches = ref<string[]>([]);
/** In place of the hint to type something */
const showRecent = computed(() => value.value.trim() === "" && isEmpty.value && recentSearches.value.length > 0);
const searchHelpText = computed(() =>
  [
    t("search.helpText1", { minSearchLength: globalVars.minSearchLength }),
    t("search.helpText2"),
  ].join("\n\n"),
);
const activeStates = computed(() => {
  const selectedItems = state.selected ? ([] as (number | FileListItem)[]).concat(state.selected) : [];
  if (selectedItems.length === 0) {
    // Return an array of all false if nothing is selected
    return new Array<boolean>(results.value.length).fill(false);
  }

  const selectedPaths = new Set(selectedItems.map((item) => (item as FileListItem).path));
  return results.value.map((result) => {
    return selectedPaths.has(resultToItem(result).path);
  });
});
const hasPrompts = computed(() => state.prompts.length > 0);
const promptOpen = computed(() =>
  state.prompts.some((prompt) => prompt.name !== "ContextMenu" && prompt.name !== "OverflowMenu"),
);
const itemState = computed(() => (hasPrompts.value ? activeStates.value : results.value.map(() => false)));
const sourceInfo = computed(() => state.sources.info);
const multipleSources = computed(() => Object.keys(state.sources.info).length > 1);
/** Home stands above all sources, so a search there covers them all */
function startSource() {
  return getters.isHome() ? "__all__" : state.sources.current;
}

const getContext = computed(() => {
  // If searching all sources (explicitly or by default), always use root context
  if (selectedSource.value === "__all__" || (selectedSource.value === "" && multipleSources.value)) {
    return "/";
  }
  const result = url.extractSourceFromPath(decodeURIComponent(state.route.path ?? ""), Object.keys(state.sources.info));
  if (selectedSource.value === "" || result.source === selectedSource.value) {
    return result.path;
  } else {
    return "/"; // if searching on non-current source, search the whole thing
  }
});

/** Without a source of its own the search covers all of them */
const locationId = computed(() =>
  selectedSource.value || (multipleSources.value ? "__all__" : state.sources.current),
);
/** In the source that is open only the open folder is searched, so its path is part of the name */
function locationLabel(source: string) {
  const open = url.extractSourceFromPath(decodeURIComponent(state.route.path ?? ""), Object.keys(sourceInfo.value));
  return open.source === source && open.path ? `${source}${url.removeTrailingSlash(open.path)}` : source;
}
const locationOptions = computed(() => {
  const sources = Object.keys(sourceInfo.value).map((name) => ({ value: name, label: locationLabel(name) }));
  return multipleSources.value ? [{ value: "__all__", label: t("general.allSources") }, ...sources] : sources;
});

interface Option { value: string; label: string }
interface Chip {
  id: string;
  title: string;
  label: string;
  isSet: boolean;
  groups: PickItem[][];
  pick: (id: string) => void;
}

const toItems = (options: Option[], isChecked: (value: string) => boolean): PickItem[] =>
  options.map(({ value: id, label }) => ({ id, label, checked: isChecked(id) }));

const typeChip = computed<Chip>(() => {
  const media = filters.selectedMediaTypes;
  const entryType = filters.entryTypeFilter;
  const isAny = entryType === "all" && media.length === 0;
  const chosen = [
    ...entryTypeOptions.value.filter(({ value: id }) => id !== "all" && id === entryType),
    ...mediaTypeOptions.value.filter(({ value: id }) => media.includes(id)),
  ];
  const title = t("general.type", { suffix: "" });
  return {
    id: "type",
    title,
    label: isAny ? title : chosen.map(({ label }) => label).join(", "),
    isSet: !isAny,
    groups: [
      toItems(entryTypeOptions.value, (id) => (id === "all" ? isAny : id === entryType)),
      toItems(mediaTypeOptions.value, (id) => media.includes(id)),
    ],
    pick: (id) => {
      const isMedia = mediaTypeOptions.value.some((option) => option.value === id);
      filters.entryTypeFilter = isMedia ? "all" : id;
      filters.selectedMediaTypes = isMedia ? [id] : [];
    },
  };
});

const dateChip = computed<Chip>(() => {
  const current = currentDatePreset.value;
  const title = t("files.lastModified");
  const { modifiedNewerThan: newer, modifiedOlderThan: older } = filters;
  const label = current === "custom"
    ? `${newer} – ${older}`.trim()
    : dateOptions.value.find((option) => option.value === current)?.label ?? title;
  return {
    id: "modified",
    title,
    label: current === "any" ? title : label,
    isSet: current !== "any",
    groups: [toItems(dateOptions.value, (id) => id === current)],
    pick: (id) => {
      customDates.value = id === "custom";
      setDatePreset(id);
      if (id === "custom") openOptions();
    },
  };
});

const locationChip = computed<Chip>(() => ({
  id: "location",
  title: t("search.location"),
  label: locationOptions.value.find((option) => option.value === locationId.value)?.label ?? "",
  isSet: false,
  groups: [toItems(locationOptions.value, (id) => id === locationId.value)],
  pick: updateSource,
}));

const chips = computed(() =>
  disableSearchOptions.value ? [locationChip.value] : [locationChip.value, typeChip.value, dateChip.value],
);
/** Options that no chip shows */
const hasHiddenOptions = computed(() =>
  filters.largerThan !== "" || filters.smallerThan !== "" || filters.useWildcardSearch || filters.caseExactSearch,
);

/** The search opens on top of the search bar; phones have none and use the whole screen */
const barPosition = ref<Record<string, string>>({});
function measureBar() {
  const bar = document.querySelector(".search-bar-container")?.getBoundingClientRect();
  barPosition.value = bar && !isMobile.value
    ? { top: `${bar.top}px`, left: `${bar.left}px`, width: `${bar.width}px` }
    : {};
}
watch(active, (isNowActive, _, onCleanup) => {
  if (!isNowActive) return;
  measureBar();
  window.addEventListener("resize", measureBar);
  onCleanup(() => window.removeEventListener("resize", measureBar));
}, { immediate: true, flush: "post" });

useListingContextMenu(resultListEl, {
  getProps: () => ({ showLimitedOptions: true }),
  beforeOpen: selectResultAt,
});

watch(
  startSource,
  (source) => {
    selectedSource.value = source;
  },
);
watch(active, (isNowActive) => {
  if (isNowActive) {
    optionsOpen.value = false;
    recentSearches.value = loadRecentSearches(state.user?.username);
    if (state.searchResults?.focus) {
      void restoreSearchResults();
    } else {
      resetSearchOnOpen();
    }
  }
});
watch(hasPrompts, (now, before) => {
  if (before && !now && state.isSearchActive) {
    mutations.resetSelected();
  }
});

function handleKeydown(event: KeyboardEvent) {
  if (
    (event.key === "/" || event.key === " ") &&
    isTypeAheadSessionActive() &&
    getters.currentView() === "listingView"
  ) {
    event.preventDefault();
    return;
  }
  if ((event.key === "/" || event.key === " ") && !state.isSearchActive && !getters.currentPrompt()) {
    event.preventDefault();
    void open();
  }
}

onMounted(() => {
  selectedSource.value = startSource();
  if (state.searchResults?.focus && state.previousHistoryItem?.returnTo === state.route.fullPath) {
    mutations.setPreviousHistoryItem(null);
    void nextTick().then(() => mutations.setSearch(true));
  }
  document.addEventListener("keydown", handleKeydown);
});

onBeforeUnmount(() => {
  document.removeEventListener("keydown", handleKeydown);
  debouncedSubmit.cancel();
});

function updateSource(newSource: string) {
  selectedSource.value = newSource;
  results.value = []; // their paths are relative to the previous source
  void submitNow();
}

function getItemUrl(s: SearchResult) {
  const { source, path } = resultToItem(s);
  return url.buildItemUrl(source, path, true);
}

function humanSize(size?: number) {
  return getHumanReadableFilesize(size);
}

/** A source itself is found too; it has no name in its path */
function resultName(s: SearchResult) {
  return baseName(s.path) || resultToItem(s).source;
}

/** The folder a result is in, below its name */
function folderOf(s: SearchResult) {
  const { source, path } = resultToItem(s);
  const folder = url.removeTrailingSlash(url.removeLastDir(path));
  if (!baseName(s.path)) return "";
  return multipleSources.value ? `${source}${folder}` : folder || "/";
}

function baseName(str: string) {
  const parts = url.removeTrailingSlash(str).split("/");
  return parts.pop() ?? "";
}

/** Clear query state whenever the overlay opens (open paths do not always call close()). */
function resetSearchOnOpen() {
  value.value = "";
  results.value = [];
  highlightedIndex.value = -1;
  debouncedSubmit.cancel();
  abortSearch();
  noneMessage.value = t("search.typeToSearch", {
    minSearchLength: globalVars.minSearchLength,
  });
}

function close(event: Event) {
  value.value = "";
  debouncedSubmit.cancel();
  abortSearch();
  event.stopPropagation();
  mutations.setSearch(false);
}

/** Menus and dropdowns handle the key themselves */
function onEscape(event: KeyboardEvent) {
  if (event.defaultPrevented) return;
  if (optionsOpen.value) {
    event.stopPropagation();
    optionsOpen.value = false;
    void nextTick(() => input.value?.focus());
    return;
  }
  close(event);
}

function onEnter(event: KeyboardEvent) {
  // This Enter confirms the text of an input method (Safari only tells by the key code)
  if (event.isComposing || event.keyCode === 229) return;
  event.preventDefault();
  showAllResults();
}

function openOptions() {
  optionsOpen.value = true;
}

function resetOptions() {
  applyRouteQuery({});
  customDates.value = false;
  showPreviewImages.value = false;
  selectedSource.value = startSource();
  value.value = "";
  void submitNow();
}

/** Only searches that led somewhere are kept, not every text that was typed on the way */
function rememberSearch() {
  recentSearches.value = addRecentSearch(value.value, state.user?.username);
}

function useRecent(term: string, focus: boolean) {
  value.value = term;
  void submitNow();
  if (focus) input.value?.focus();
}

function removeRecent(term: string) {
  recentSearches.value = removeRecentSearch(term, state.user?.username);
  input.value?.focus();
}

function clearRecent() {
  recentSearches.value = clearRecentSearches(state.user?.username);
  input.value?.focus();
}

/**
 * Debounced entry point for the search input. Reads the input directly because v-model
 * ignores text that an input method (Japanese, but also most phone keyboards) is still
 * composing, which would hold back the search until the text is confirmed.
 */
function onInput(event: Event) {
  value.value = (event.target as HTMLInputElement).value;
  abortSearch();
  debouncedSubmit();
}

/** Immediate search, used by filter/source changes; cancels any pending debounced call. */
function submitNow(event?: Event) {
  debouncedSubmit.cancel();
  return submit(event);
}

async function submit(event?: Event) {
  if (restoring) return;
  if (event !== undefined) {
    event.preventDefault();
  }
  const term = value.value.trim();
  if (term === "" || term.length < globalVars.minSearchLength) {
    abortSearch();
    showResults([]);
    const { minSearchLength } = globalVars;
    noneMessage.value =
      term === "" ?
        t("search.typeToSearch", { minSearchLength }) :
        t("search.notEnoughCharacters", { minSearchLength });
    return;
  }
  const { queryPrefix, dateParams } = buildRequest();
  const searchQuery = queryPrefix + term;

  // Determine which sources to search
  let sourcesToSearch: string[];
  if (selectedSource.value === "__all__" || selectedSource.value === "") {
    // Search all sources
    sourcesToSearch = Object.keys(sourceInfo.value);
  } else {
    // Search single source
    sourcesToSearch = [selectedSource.value || state.sources.current];
  }

  // Only pass scope if searching a single source
  const scope = sourcesToSearch.length === 1 ? getContext.value : null;

  await runSearchRequest(
    (signal, report: (found: SearchResult[]) => void) =>
      toolsApi.search(scope, sourcesToSearch, searchQuery, false, {
        ...dateParams, signal, onProgress: report,
      }) as Promise<SearchResult[]>,
    (found, done) => {
      if (!done && found.length === 0) return;
      if (done) noneMessage.value = t("search.noResults");
      showResults(sortResults(found));
      setSearchResults();
    },
    () => showResults([]),
  );
}

function showResults(found: SearchResult[]) {
  results.value = found;
  highlightedIndex.value = -1;
}

function resultToItem(s: SearchResult): FileListItem {
  const context = url.removeTrailingSlash(getContext.value);
  return {
    name: baseName(s.path),
    path: `${context}/${url.removeLeadingSlash(url.removeTrailingSlash(s.path))}`,
    type: s.type,
    size: s.size,
    modified: s.modified,
    created: s.created,
    hasPreview: s.hasPreview,
    source: s.source || selectedSource.value || state.sources.current,
  };
}

function sortResults(found: SearchResult[]) {
  const fold = (text: string) => text.normalize("NFKC").toLowerCase();
  const term = fold(value.value.trim());
  const rank = ({ name }: { name: string }) => {
    const folded = fold(name);
    return folded === term ? 0 : folded.startsWith(term) ? 1 : 2;
  };
  const entries = found.map((s) => ({ s, name: baseName(s.path) }));
  return sortedItems(entries, "name").sort((a, b) => rank(a) - rank(b)).map((e) => e.s);
}

function setSearchResults() {
  state.searchResults = {
    kind: "quick",
    sorting: { by: "none", asc: true },
    items: results.value.map((s) => resultToItem(s)),
    form: getSearchForm(),
  };
}

function getSearchForm() {
  return Object.fromEntries(Object.entries(formRefs).map(([key, field]) => [key, field.value]));
}

async function restoreSearchResults() {
  const search = state.searchResults;
  if (!search?.form) return;
  const { results: savedResults, ...fields } = search.form as { results: SearchResult[] };
  const focus = search.focus;
  search.focus = undefined;
  restoring = true;
  for (const [key, field] of Object.entries(fields)) {
    const target = formRefs[key];
    if (target) target.value = field;
  }
  await nextTick();
  restoring = false;
  results.value = savedResults.filter((s) => search.items.some((i) => url.isSameItem(i, resultToItem(s))));
  highlightedIndex.value = results.value.findIndex((s) => url.isSameItem(resultToItem(s), focus));
  await nextTick();
  resultListEl.value?.querySelectorAll(".search-entry")[highlightedIndex.value]?.scrollIntoView({ block: "center" });
}

function openResult(event: MouseEvent, index: number) {
  rememberSearch();
  if (event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) {
    return;
  }
  const result = results.value[index];
  if (!result) return;
  event.preventDefault();
  const item = resultToItem(result);
  if (state.searchResults) {
    state.searchResults.form = getSearchForm();
    state.searchResults.focus = { source: item.source, path: item.path };
  }
  mutations.setPreviousHistoryItem({
    name: item.name,
    source: item.source as string,
    path: item.path,
    returnTo: state.route.fullPath,
  });
  url.goToItem(item.source, item.path, null, false, getters.isShare());
}

function clearContext(event?: Event) {
  const target = event?.target;
  if (target instanceof Element && target.closest(".tooltip-info-icon, .floating-tooltip")) {
    return;
  }
  if (shouldIgnoreOutsideTap()) {
    return;
  }
  mutations.closeHovers();
}

function getThumbnailUrl(s: SearchResult) {
  if (!s.hasPreview) {
    return "";
  }
  try {
    const { source, path } = resultToItem(s);
    return resourcesApi.getPreviewURL(source, path, s.modified || "");
  } catch (_err) {
    return "";
  }
}

async function open() {
  if (state.isSearchActive) return;
  if (getters.currentPromptName()) return;

  mutations.closeHovers();
  mutations.closeSidebar();
  mutations.resetSelected();
  mutations.setSearch(true);

  await nextTick();
  if (input.value) {
    input.value.focus();
  }
}

/** Opens the page of the advanced search with this search */
function showAllResults() {
  if (!canSearch.value) return;
  rememberSearch();
  let sourcesToSearch: string[];
  if (selectedSource.value === "__all__" || selectedSource.value === "") {
    sourcesToSearch = Object.keys(sourceInfo.value || {});
  } else {
    sourcesToSearch = [selectedSource.value || state.sources.current];
  }

  const picked = [...sourcesToSearch].sort();

  const query: Record<string, string | string[]> = {};
  query.term = value.value.trim();
  Object.assign(query, toRouteQuery());

  const scopeClauses: string[] = [];
  for (const sourceName of picked) {
    let scopedFolderPath = "/";
    if (picked.length === 1) {
      const raw = String(getContext.value || "").trim();
      if (raw !== "" && raw !== "/") {
        const withSlash = raw.startsWith("/") ? raw : `/${raw}`;
        scopedFolderPath = url.removeTrailingSlash(withSlash);
      }
    }
    if (scopedFolderPath === "") {
      scopedFolderPath = "/";
    }
    if (!scopedFolderPath.startsWith("/")) {
      scopedFolderPath = `/${scopedFolderPath}`;
    }
    scopeClauses.push(`${sourceName}:${scopedFolderPath}`);
  }
  if (scopeClauses.length === 1) {
    query.scope = scopeClauses[0] as string;
  } else {
    query.scope = scopeClauses;
  }

  mutations.setSearch(false);
  router
    .push({ path: "/tools/advancedSearch", query })
    .catch(() => {});
}

function selectResultAt(target: EventTarget | null): boolean {
  const entry = (target as Element | null)?.closest<HTMLElement>("[data-result-index]");
  const result = entry ? results.value[Number(entry.dataset.resultIndex)] : undefined;
  if (!result) return false;
  mutations.resetSelected();
  mutations.addSelected(resultToItem(result));
  return true;
}
</script>

<style scoped>
/* On top of the search bar (measureBar) */
#search {
  position: fixed;
  z-index: 5;
  top: calc(0.5em + var(--safe-area-top));
  left: 2.5%;
  width: 95%;
  box-sizing: border-box;
  overflow: hidden;
  border: var(--borderWidth) solid var(--divider);
  border-radius: var(--radius-lg);
  background: var(--background);
  color: var(--textPrimary);
  box-shadow: var(--shadow-lg);
  animation: search-appear 0.12s ease;
}

@keyframes search-appear {
  from {
    opacity: 0;
  }
}

.search-panel,
.search-options {
  display: flex;
  flex-direction: column;
  max-height: min(80dvh, calc(100dvh - 2rem));
}

.search-input-container {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  gap: var(--space-2);
  box-sizing: border-box;
  height: 3em;
  padding: 0 var(--space-3);
}

.search-input-container .material-symbols {
  font-size: var(--symbol-md);
}

#search-input {
  flex: 1;
  min-width: 0;
  padding: 0;
  border: 0;
  background: transparent;
  color: var(--textPrimary);
  font-size: var(--text-base);
}

#search-input::placeholder {
  color: var(--textSecondary);
}

/* A dot: options are set that no chip shows */
.search-options-button {
  position: relative;
}

.search-options-button.has-options::after {
  content: "";
  position: absolute;
  top: var(--space-1);
  right: var(--space-1);
  width: var(--space-2);
  height: var(--space-2);
  border-radius: 50%;
  background: var(--primaryColor);
}

.search-chips {
  display: flex;
  flex-shrink: 0;
  gap: var(--space-2);
  padding: var(--space-1) var(--space-3) var(--space-3);
  overflow-x: auto;
  border-bottom: 1px solid var(--divider);
  scrollbar-width: none;
}

.search-chip {
  flex-shrink: 0;
  max-width: 16rem;
}

.search-chip :deep(.pick-trigger) {
  max-width: 100%;
  height: var(--control-height);
  padding: 0 var(--space-2) 0 var(--space-4);
  border: var(--borderWidth) solid var(--inputBorder);
  border-radius: var(--radius-control);
  font-size: var(--text-sm);
}

.search-chip--set :deep(.pick-trigger) {
  border-color: transparent;
  background: var(--selectedBackground);
}

.search-chip span {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.search-chip i {
  font-size: var(--symbol-md);
}

@media (hover: hover) {
  .search-chip:not(.search-chip--set) :deep(.pick-trigger:hover) {
    background: var(--hoverOverlay);
  }
}

#results {
  display: flex;
  flex: 1 1 auto;
  flex-direction: column;
  min-height: 0;
}

#result-list {
  flex: 1 1 auto;
  min-height: 0;
  overflow-y: auto;
  overscroll-behavior: contain;
}

#result-list ul {
  margin: 0;
  padding: var(--space-2);
  list-style: none;
}

.recent-searches__title {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: var(--space-2) var(--space-3) 0 var(--space-4);
  color: var(--textSecondary);
  font-size: var(--text-sm);
}

.recent-search {
  display: flex;
  align-items: center;
  padding-right: var(--space-2);
  border-radius: var(--radius-lg);
}

.recent-search__term {
  /* The whole row has the background */
  --hover-shadow: none;

  display: flex;
  flex: 1;
  align-items: center;
  gap: var(--space-3);
  min-width: 0;
  min-height: 2.75rem;
  padding: 0 var(--space-3);
  justify-content: flex-start;
}

.recent-search__term span {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.recent-search i {
  color: var(--textSecondary);
  font-size: var(--symbol-md);
}

@media (hover: hover) {
  .recent-search:hover {
    background-color: var(--hoverOverlay);
  }

  .recent-search__remove {
    opacity: 0;
  }

  .recent-search:hover .recent-search__remove,
  .recent-search__remove:focus-visible {
    opacity: 1;
  }
}

.searchPrompt {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: var(--space-2);
  padding: var(--space-4);
  color: var(--textSecondary);
}

.searchPrompt p {
  margin: 0;
}

.searchPrompt .tooltip-info-icon {
  font-size: var(--symbol-lg);
  cursor: pointer;
}

.search-entry {
  position: relative;
  border-radius: var(--radius-lg);
}

/* The background is enough, like in the main list */
.search-entry.search-entry.search-entry::before {
  display: none;
}

.search-entry > a {
  display: flex;
  align-items: center;
  gap: var(--space-3);
  min-height: 2.75rem;
  padding: var(--space-1) var(--space-3);
}

.search-entry.current-item {
  background-color: var(--selectedBackground);
}

@media (hover: hover) {
  .search-entry:hover:not(.current-item) {
    background-color: var(--hoverOverlay);
  }
}

.search-entry__text {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-width: 0;
}

.search-entry__name,
.search-entry__detail {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.search-entry__detail,
.search-entry__end {
  color: var(--textSecondary);
  font-size: var(--text-xs);
}

.search-entry__end {
  display: flex;
  flex-shrink: 0;
  flex-direction: column;
  align-items: flex-end;
}

.search-footer {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-2);
  padding: var(--space-2) var(--space-3);
  border-top: 1px solid var(--divider);
}

.search-link {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  min-height: var(--control-height);
  padding: 0 var(--space-3);
  border-radius: var(--radius-control);
  color: var(--primaryText);
  font-size: var(--text-sm);
}

.search-link i {
  font-size: var(--symbol-md);
}

.search-link--end {
  margin-left: auto;
}

.search-link:disabled {
  color: var(--textSecondary);
  cursor: default;
  opacity: 0.6;
}

.search-options__title {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: space-between;
  padding: var(--space-3) var(--space-3) var(--space-2) var(--space-4);
}

.search-options__title h3 {
  margin: 0;
  font-size: var(--text-lg);
}

.search-options__fields {
  flex: 1 1 auto;
  min-height: 0;
  padding: var(--space-2) var(--space-4) var(--space-4);
  overflow-y: auto;
  overscroll-behavior: contain;
}

.search-options__fields .input {
  width: 100%;
}

/* The bar of a dialog, with the text of the switches in line with the labels */
.search-options :deep(.card-actions) {
  display: flex;
  flex-shrink: 0;
  justify-content: flex-end;
  gap: var(--space-2);
  padding: var(--space-3) var(--space-4);
  border-top: 1px solid var(--divider);
}

.search-options :deep(.settings-items > .item) {
  width: auto;
  margin-inline: calc(-1 * var(--space-2));
  padding: var(--space-3) var(--space-2);
}

#search.prompt-open::after {
  content: "";
  position: absolute;
  inset: 0;
  z-index: 10;
  background-color: var(--overlay);
}

@media (width <= 768px) {
  #search {
    inset: 0;
    width: auto;
    padding: var(--safe-area-top) var(--safe-area-right) var(--safe-area-bottom) var(--safe-area-left);
    border: none;
    border-radius: 0;
    box-shadow: none;
  }

  .search-panel,
  .search-options {
    height: 100%;
    max-height: none;
  }

  .search-input-container {
    height: 4em;
  }

  .search-input-container .material-symbols {
    font-size: var(--symbol-lg);
  }

  .search-entry > a {
    min-height: 3.25rem;
  }
}
</style>
