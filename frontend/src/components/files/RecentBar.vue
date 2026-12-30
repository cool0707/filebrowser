<template>
  <div class="recent-bar">
    <!-- Phones have the title in the top bar -->
    <SortBar v-if="isMobile" :has-duration="false" />
    <h1 v-else>{{ t("general.recentlyUpdated") }}</h1>
    <PickChip
      v-if="sources.length > 1"
      :title="t('search.location')"
      :label="current || t('general.allSources')"
      :groups="groups"
      :is-set="current !== ''"
      @pick="pick"
    />
    <ViewSwitch v-if="showViewSwitch" class="recent-view" />
  </div>
</template>

<script setup vapor lang="ts">
import { computed } from "vue";
import { useRouter } from "vue-router";
import SortBar from "@/components/files/SortBar.vue";
import ViewSwitch from "@/components/files/ViewSwitch.vue";
import PickChip from "@/components/PickChip.vue";
import type { PickItem } from "@/components/PickMenu.vue";
import { useI18n } from "@/i18n/index.ts";
import { getters, state } from "@/store/index.ts";

defineOptions({ name: "RecentBar" });

const { t } = useI18n();
const router = useRouter();

const isMobile = computed(() => getters.isMobile());
const showViewSwitch = computed(() => !getters.navButtonsHidden());
const sources = computed(() => Object.keys(state.sources.info ?? {}));
const current = computed(() => getters.recentSource());
const groups = computed<PickItem[][]>(() => [
  [{ id: "", label: t("general.allSources"), checked: current.value === "" }],
  sources.value.map((name) => ({ id: name, label: name, checked: name === current.value })),
]);

function pick(source: string) {
  if (source !== current.value) void router.replace({ path: "/recent", query: source ? { source } : {} });
}
</script>

<style scoped>
.recent-bar {
  display: flex;
  align-items: center;
  gap: var(--space-4);
  height: 3.5rem;
}

.recent-bar h1 {
  overflow: hidden;
  margin: 0;
  padding: 0 var(--space-2);
  color: var(--textPrimary);
  font-size: var(--text-2xl);
  font-weight: var(--weight-normal);
  text-overflow: ellipsis;
  white-space: nowrap;
}

.recent-view {
  margin-left: auto;
}

/* As high as the sort bar of a folder */
.recent-bar:has(.sort-bar) {
  gap: var(--space-2);
  height: 2.75em;
}
</style>
