import { computed } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { state } from "@/store/index.ts";
import type { SearchFilters } from "@/composables/useSearchFilters.ts";
import { datePresetOf, datePresetOptions, datePresets } from "@/utils/searchDates.ts";

/** The choices of the search filters, for the menus of the quick search and the form with all options */
export function useSearchFilterOptions(filters: SearchFilters) {
  const { t } = useI18n();

  const entryTypeOptions = computed(() => [
    { value: "all", label: t("search.filesAndFolders") },
    { value: "type:file", label: t("search.onlyFiles") },
    { value: "type:folder", label: t("search.onlyFolders") },
  ]);
  const mediaTypeOptions = computed(() => [
    { value: "type:image", label: t("general.photos") },
    { value: "type:audio", label: t("general.audio") },
    { value: "type:video", label: t("general.videos") },
    { value: "type:doc", label: t("general.documents") },
    { value: "type:archive", label: t("general.archives") },
  ]);
  const dateOptions = computed(() => datePresetOptions({
    any: t("search.anyTime"),
    lastDays: (days) => t("search.lastDays", { days }),
    custom: t("search.customDates"),
  }, state.user?.locale));
  const currentDatePreset = computed(() =>
    datePresetOf({ newer: filters.modifiedNewerThan, older: filters.modifiedOlderThan }),
  );

  /** "custom" keeps the dates as a start for the date fields */
  function setDatePreset(id: string) {
    const range = datePresets().find((preset) => preset.id === id)?.range;
    if (!range) return;
    filters.modifiedNewerThan = range.newer;
    filters.modifiedOlderThan = range.older;
  }

  return { entryTypeOptions, mediaTypeOptions, dateOptions, currentDatePreset, setDatePreset };
}
