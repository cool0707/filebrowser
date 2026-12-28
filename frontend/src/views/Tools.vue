<template>
  <div class="tools-wrapper" :class="{ 'tools-wrapper--advanced-search': isAdvancedSearchTool }">
    <button
      v-if="isAdvancedSearchTool"
      type="button"
      class="tools-close-button"
      :aria-label="t('general.close')"
      :title="t('general.close')"
      @click="closeAdvancedSearch"
    >
      <i class="material-symbols">close</i>
    </button>
    <!-- Show tools list when no tool is selected -->
    <div v-if="showToolsList" class="tools-list-container">
      <div class="card-title">
        <h1>{{ t('tools.title') }}</h1>
        <p class="description">{{ t('tools.description') }}</p>
      </div>

      <div class="normal listing-view">
        <router-link
          v-for="tool in tools"
          :key="tool.path"
          :to="tool.path"
          class="listing-item clickable"
        >
          <div class="tool-icon">
            <i class="material-symbols">{{ tool.icon }}</i>
          </div>
          <div class="tool-content">
            <h3 style="margin:0; padding:0;">{{ tool.name }}</h3>
            <p>{{ tool.description }}</p>
          </div>
        </router-link>
      </div>
    </div>

    <!-- Dynamically render the selected tool component -->
    <component v-else-if="currentTool" :is="toolComponents[currentTool.component]" :key="route.params.toolName" />

    <!-- Show error if tool access denied -->
    <div v-else-if="toolAccessDenied" class="tool-access-denied">
      <Errors :errorCode="403" />
      <p class="access-denied-message">{{ t('tools.accessDenied') }}</p>
      <router-link to="/tools" class="button button--outline">{{ t('general.back') }}</router-link>
    </div>

    <!-- Show error if tool not found -->
    <div v-else class="tool-not-found">
      <i class="material-symbols-outlined">error</i>
      <h2>{{ t('tools.toolNotFound') }}</h2>
      <router-link to="/tools" class="button button--outline">{{ t('general.back') }}</router-link>
    </div>
  </div>
</template>

<script setup vapor>
import { computed } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useI18n } from "@/i18n/index.ts";
import { createAsyncComponent } from "@/utils/asyncComponent.js";
import { tools as allTools } from "@/utils/constants.ts";
import { getters, mutations } from "@/store/index.ts";
import { availableTools, hasToolAccess, toolIdFromPath } from "@/utils/toolAccess.js";
import Errors from "@/views/Errors.vue";

const toolComponents = {
  SizeViewer: createAsyncComponent(() => import('@/views/tools/SizeViewer.vue')),
  DuplicateFinder: createAsyncComponent(() => import('@/views/tools/DuplicateFinder.vue')),
  MaterialIconPicker: createAsyncComponent(() => import('@/views/tools/MaterialIconPicker.vue')),
  FileWatcher: createAsyncComponent(() => import('@/views/tools/FileWatcher.vue')),
  AdvancedSearch: createAsyncComponent(() => import('@/views/tools/AdvancedSearch.vue')),
  ActivityViewer: createAsyncComponent(() => import('@/views/tools/ActivityViewer.vue')),
};

const { t } = useI18n();
const route = useRoute();
const router = useRouter();

const tools = computed(() => availableTools());
const toolName = computed(() => route.params.toolName);
const showToolsList = computed(() => !toolName.value);
const currentTool = computed(() => getters.currentTool());

const knownToolPath = computed(() => {
  const path = route.path;
  return allTools().some((tool) => tool.path === path);
});

const toolAccessDenied = computed(() => {
  if (!toolName.value || !knownToolPath.value) {
    return false;
  }
  const toolId = toolIdFromPath(route.path);
  return toolId ? !hasToolAccess(toolId) : false;
});

const isAdvancedSearchTool = computed(() => route.path === "/tools/advancedSearch");

/** Leave the advanced search and go back to where it was opened from (or to the files if there is no previous page). */
function closeAdvancedSearch() {
  mutations.resetSelected();
  if (window.history.state?.back) {
    router.go(-1);
    return;
  }
  void router.push({ path: "/files" }).catch(() => {});
}
</script>

<style scoped>
.tools-list-container .card-title {
  box-sizing: border-box;
  width: 100%;
  padding: var(--space-4) var(--space-4) 0;
}
.card-title h1 {
  margin: 0 0 var(--space-2);
  font-size: var(--text-2xl);
}

.listing-item {
  padding: var(--space-4) !important;
  margin-top: var(--space-4);
  max-width: 90vw;
}

.tools-wrapper {
  margin: auto;
  width: 100%;
}

.tools-wrapper .tool {
  padding: var(--space-4);
  width: 100%;
}

.tools-list-container {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: unset !important;
  padding-bottom: var(--space-8);
}

.tool-content {
  padding: var(--space-2);
}

.tool-not-found,
.tool-access-denied {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 4em var(--space-8);
  color: var(--textSecondary);
  text-align: center;
}

.tool-not-found i {
  font-size: var(--symbol-2xl);
  opacity: 0.5;
  margin-bottom: var(--space-2);
}

.tool-not-found h2 {
  margin: var(--space-2) 0;
  color: var(--textPrimary);
}

.access-denied-message {
  margin: var(--space-2) 0 var(--space-4);
}

.tools-close-button {
  align-self: flex-start;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 2.25em;
  height: 2.25em;
  margin: var(--space-2) 0 0 var(--space-3);
  padding: 0;
  border: none;
  border-radius: 50%;
  background: transparent;
  color: var(--textPrimary);
  cursor: pointer;
}

.tools-close-button:hover,
.tools-close-button:focus-visible {
  color: var(--textPrimary);
  background: color-mix(in srgb, var(--surfaceSecondary) 75%, transparent);
}

.tools-wrapper--advanced-search {
  max-width: none;
  width: 100%;
  margin: 0;
  align-self: stretch;
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
}
</style>
