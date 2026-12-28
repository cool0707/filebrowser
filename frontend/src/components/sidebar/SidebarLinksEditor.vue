<template>
  <div :class="rootClass">
    <p v-if="!showAddForm && !yamlMode && !isSelectingPath">{{ contextDescription }}</p>

    <div v-if="!showAddForm && !isSelectingPath" class="settings-items sidebar-links-editor-header">
      <ToggleSwitch
        class="item"
        :model-value="yamlMode"
        :name="t('settings.editAsYaml')"
        :disabled="disabled"
        @update:model-value="onYamlModeChange"
      />
    </div>

    <div v-if="yamlMode" class="yaml-editor-container">
      <YamlEditorPanel
        ref="yamlEditor"
        v-model="yamlText"
        fill
        @apply="applyYamlLinks"
        @cancel="onYamlModeChange(false)"
      />
    </div>

    <div v-else :class="bodyScrollClass">
    <!-- Existing Links List - only show when not in edit/add mode -->
    <div v-if="!showAddForm && !isSelectingPath" class="links-list">
      <h3>{{ t('sidebar.currentLinks') }}</h3>
      <EmptyState v-if="displayEntries.length === 0" :text="t('files.lonely')" />
      <div class="links-container">
        <div v-for="(entry, index) in displayEntries" :key="index" :ref="el => dragReorder.itemRefs[index] = el"
          class="link-item input no-select" :class="{ 'dragging': dragReorder.draggingIndex === index }">
          <div
            class="link-drag-handle"
            @pointerdown="!disabled && dragReorder.onPointerDown(index, $event)"
            @pointermove="dragReorder.onPointerMove($event)"
            @pointerup="dragReorder.onPointerUp($event)"
            @pointercancel="dragReorder.onPointerCancel($event)"
            @lostpointercapture="dragReorder.onPointerCancel($event)"
          >
            <i class="material-symbols">drag_indicator</i>
          </div>
          <div v-if="entry.link.category === 'divider'" class="link-icon">
            <i class="material-symbols">horizontal_rule</i>
          </div>
          <div v-else class="link-icon">
            <i :class="getIconClass(entry.link.icon)">{{ entry.link.icon }}</i>
          </div>
          <div class="link-details">
            <span class="link-name">{{ getLinkDisplayName(entry.link) }}</span>
            <span class="link-category">{{ getCategoryLabel(entry.link.category) }}</span>
          </div>
          <button
            type="button"
            class="action"
            @click="editLink(entry, index)"
            :disabled="disabled || isLinkEnforced(entry.link)"
            :aria-label="t('general.edit')"
            :title="isLinkEnforced(entry.link) ? t('profileSettings.enforcedByAdmin') : t('general.edit')"
          >
            <i class="material-symbols">edit</i>
          </button>
          <button
            v-if="isItemDeletable(entry)"
            type="button"
            class="action"
            @click="removeLink(index)"
            :disabled="disabled || isLinkEnforced(entry.link)"
            :aria-label="t('general.delete')"
            :title="isLinkEnforced(entry.link) ? t('profileSettings.enforcedByAdmin') : t('general.delete')"
          >
            <i class="material-symbols">delete</i>
          </button>
        </div>
      </div>
    </div>

    <div v-if="!showAddForm && context === 'user' && !isDefaultsMode" class="settings-items">
      <ToggleSwitch class="item" :modelValue="showToolsInSidebar"
        @update:model-value="onShowToolsInSidebarChange"
        :name="t('profileSettings.showToolsInSidebar')"
        :description="t('profileSettings.showToolsInSidebarDescription')" />
    </div>

    <!-- Add New Link Section -->
    <div v-if="!showAddForm" class="add-link-section">
      <button
        type="button"
        @click="openAddLink"
        class="button button--flat button--blue add-link-button"
        :disabled="disabled"
      >
        <i class="material-symbols">add</i>
        {{ t('sidebar.addNewLink') }}
      </button>
    </div>

    <!-- Add/Edit Link Form - replaces the list when active -->
    <div v-if="showAddForm" class="add-link-form">
      <!-- Path Browser for Source/Share Links - shown when selecting path -->
      <div v-if="isSelectingPath">
        <FileList :browse-source="isSourceCategory(newLink.category) ? newLink.sourceName : null"
          :browse-share="newLink.category === 'share' ? getShareHash(newLink.target) : null"
          @update:selected="updateSelectedPath"></FileList>
      </div>

      <!-- Form fields - hidden when selecting path -->
      <div v-else>
        <h3>{{ editingIndex !== null ? t('sidebar.editLink') : t('sidebar.addNewLink') }}</h3>

        <div v-if="isDefaultsMode" class="sidebar-link-default-edit-row">
          <div v-if="newLink.category === 'divider'" class="link-icon">
            <i class="material-symbols">horizontal_rule</i>
          </div>
          <div v-else class="link-icon">
            <i :class="getIconClass(newLink.icon)">{{ newLink.icon || "link" }}</i>
          </div>
          <ToggleSwitch
            class="item sidebar-link-default-toggle"
            enforceable
            v-model="editMeta.enabled"
            v-model:enforced="editMeta.enforced"
            :name="editMetaLinkName"
            :description="editMetaDescription"
            :disabled="disabled"
            :enforcement-disabled="disabled"
          />
        </div>

        <!-- Link Type Selection -->
        <template v-if="!isDefaultsMode">
        <p>{{ t('sidebar.linkType') }}</p>
        <ExpandDropdown
          :model-value="linkTypeSelectValue"
          :options="linkTypeOptions"
          :default-placeholder-if-empty="t('sidebar.selectLinkType')"
          :aria-label="t('sidebar.linkType')"
          :disabled="disabled"
          @update:model-value="onLinkTypeChange"
        />
        </template>

        <!-- Source Selection (category is "source" or "source-minimal") -->
        <div v-if="isSourceCategory(newLink.category)" class="form-group">
          <template v-if="!isDefaultsMode">
          <p>{{ t('sidebar.selectSource') }}</p>
          <ExpandDropdown
            v-model="newLink.sourceName"
            :options="sidebarSourceOptions"
            :default-placeholder-if-empty="t('sidebar.chooseSource')"
            :aria-label="t('sidebar.selectSource')"
            :disabled="disabled"
            @update:model-value="handleSourceChange"
          />
          </template>

          <!-- Custom Name for Source -->
          <div class="form-group" v-if="showSourceNameField">
            <p>{{ t('sidebar.linkName') }}</p>
            <input aria-label="Link Name" v-model="newLink.name" type="text" class="input"
              :placeholder="t('sidebar.linkNamePlaceholder')" :disabled="disabled" />
          </div>

          <!-- Path Selection for Source - clickable path display -->
          <div v-if="!isDefaultsMode && newLink.sourceName" class="padding-top">
            <div class="searchContext clickable input" @click="openPathBrowser('source')" aria-label="source-path">
              {{ t('general.path', { suffix: ':' }) }} {{ newLink.sourcePath || '/' }}
            </div>
          </div>

          <!-- Source link options: Two toggles to control usage display type -->
          <div v-if="showSourceNameField" class="settings-items" style="margin-top: var(--space-2)">
            <!-- Show usage from indexed files toggle -->
            <ToggleSwitch class="item"
              :modelValue="showIndexedUsage"
              @update:model-value="updateUsageToggles('indexed', $event)"
              :name="t('sidebar.showIndexedUsage')"
              :description="t('sidebar.showIndexedUsageDescription')" />
            <!-- Show disk/partition usage toggle -->
            <ToggleSwitch class="item"
              :modelValue="showDiskUsage"
              @update:model-value="updateUsageToggles('disk', $event)"
              :name="t('sidebar.showDiskUsage')"
              :description="t('sidebar.showDiskUsageDescription')" />

            <!-- Dropdown to choose which usage text to display (only shown in hybrid mode) -->
            <div v-if="showIndexedUsage && showDiskUsage" class="form-group" style="margin-top: var(--space-2)">
              <p>{{ t('sidebar.usageTextDisplay') }}</p>
              <ExpandDropdown
                :model-value="usageTextMode"
                :options="usageTextModeOptions"
                :aria-label="t('sidebar.usageTextDisplay')"
                @update:model-value="updateUsageTextMode"
              />
            </div>

            <ToggleSwitch class="item"
              v-if="showIndexedUsage || showDiskUsage"
              :modelValue="rootFilesystemOnly"
              @update:model-value="updateRootFilesystemOnly"
              :name="t('sidebar.rootFilesystemOnly')"
              :description="t('sidebar.rootFilesystemOnlyDescription')" />
          </div>
        </div>

        <!-- Share Selection -->
        <div v-if="newLink.category === 'share'" class="form-group">
          <p>{{ t('sidebar.selectShare') }}</p>
          <ExpandDropdown
            v-model="newLink.target"
            :options="shareTargetOptions"
            :default-placeholder-if-empty="t('sidebar.chooseShare')"
            :aria-label="t('sidebar.selectShare')"
            @update:model-value="handleShareChange"
          />

          <!-- Custom Name for Share -->
          <div class="form-group" v-if="newLink.target">
            <p>{{ t('sidebar.linkName') }}</p>
            <input aria-label="Link Name" v-model="newLink.name" type="text" class="input"
              :placeholder="t('sidebar.linkNamePlaceholder')" />
          </div>

          <!-- Path Selection for Share (subpath within the share) - clickable path display -->
          <div v-if="newLink.target">
            <div class="searchContext clickable input" @click="openPathBrowser('share')" aria-label="share-path">
              {{ t('general.path', { suffix: ':' }) }} {{ getShareSubpath(newLink.target) }}
            </div>
          </div>
        </div>

        <!-- Tool Selection - only available for user context, not shares -->
        <div v-if="newLink.category === 'tool' && context === 'user'" class="form-group">
          <p>{{ t('sidebar.selectTool') }}</p>
          <ExpandDropdown
            v-model="newLink.target"
            :options="toolTargetOptions"
            :default-placeholder-if-empty="t('sidebar.chooseTool')"
            :aria-label="t('sidebar.selectTool')"
            @update:model-value="handleToolChange"
          />

          <!-- Custom Name for Tool -->
          <div class="form-group" v-if="newLink.target">
            <p>{{ t('sidebar.linkName') }}</p>
            <input aria-label="Link Name" v-model="newLink.name" type="text" class="input"
              :placeholder="t('sidebar.linkNamePlaceholder')" />
          </div>
        </div>

        <!-- Share Info Link - special type for shares -->
        <div v-if="newLink.category === 'shareInfo'" class="form-group">
          <p>{{ t('share.shareInfoDescription') }}</p>
        </div>

        <!-- Download Link - special type for shares -->
        <div v-if="newLink.category === 'download'" class="form-group">
          <p>{{ t('share.downloadDescription') }}</p>
        </div>

        <!-- Divider - special visual separator -->
        <div v-if="newLink.category === 'divider'" class="form-group">
          <p>{{ t('sidebar.linkName') }}</p>
          <input aria-label="Link Name" v-model="newLink.name" type="text" class="input"
            :placeholder="t('sidebar.dividerNamePlaceholder')" />
        </div>

        <!-- Custom Link Input -->
        <div v-if="newLink.category === 'custom'" class="form-group">
          <p>{{ t('sidebar.linkName') }}</p>
          <input aria-label="Link Name" v-model="newLink.name" type="text" class="input"
            :placeholder="t('sidebar.linkNamePlaceholder')" />

          <p>{{ t('sidebar.linkUrl') }}</p>
          <input aria-label="Link Target" v-model="newLink.target" type="text" class="input"
            :placeholder="t('sidebar.linkUrlPlaceholder')" />
        </div>

        <!-- Icon Selection - Available for ALL link types except divider -->
        <div v-if="newLink.category && newLink.category !== 'divider'" class="form-group">
          <p>{{ t('sidebar.linkIcon') }}</p>
          <div class="icon-input-group">
            <input v-model="newLink.icon" type="text" class="input icon-input"
              :placeholder="t('sidebar.linkIconPlaceholder')" />
            <div class="icon-preview clickable border-radius" @click="openIconPicker" :title="t('sidebar.browseIcons')">
              <i v-if="newLink.icon" :class="getIconClass(newLink.icon)">{{ newLink.icon }}</i>
              <i v-else class="material-symbols icon-preview-placeholder">interests</i>
            </div>
          </div>
        </div>
      </div>
    </div>
    </div>
  </div>

  <div v-if="showCardActions" class="card-actions">
    <template v-if="yamlMode">
      <button
        type="button"
        class="button button--flat button--red"
        @click="exportYaml"
        :aria-label="t('general.export')"
        :title="t('general.export')"
      >
        <i class="material-symbols">upload</i>
        {{ t('general.export') }}
      </button>
      <button
        type="button"
        class="button button--flat button--red"
        :disabled="disabled"
        @click="triggerYamlImport"
        :aria-label="t('general.import')"
        :title="t('general.import')"
      >
        <i class="material-symbols">download</i>
        {{ t('general.import') }}
      </button>
      <input
        ref="yamlFileInput"
        type="file"
        accept=".yaml,.yml,text/yaml"
        class="hidden"
        @change="importYaml"
      />
      <span class="card-actions-spacer"></span>
      <button
        type="button"
        class="button button--flat button--grey"
        :aria-label="t('general.cancel')"
        :title="t('general.cancel')"
        @click="onYamlModeChange(false)"
      >
        {{ t("general.cancel") }}
      </button>
      <button
        type="button"
        class="button button--flat button--blue"
        :disabled="disabled"
        :aria-label="t('general.save')"
        :title="t('general.save')"
        @click="applyYamlFromEditor"
      >
        {{ t("general.save") }}
      </button>
    </template>

    <!-- When selecting a path -->
    <template v-else-if="isSelectingPath">
      <button
        type="button"
        @click="cancelPathSelection"
        class="button button--flat button--grey"
        :aria-label="t('general.cancel')"
        :title="t('general.cancel')"
      >
        {{ t("general.cancel") }}
      </button>
      <button
        type="button"
        @click="confirmPathSelection"
        class="button button--flat button--blue"
        :aria-label="t('general.ok')"
        :title="t('general.ok')"
      >
        {{ t("general.ok") }}
      </button>
    </template>

    <!-- When in add/edit form mode -->
    <template v-else-if="showAddForm">
      <button
        type="button"
        @click="cancelAddLink"
        class="button button--flat button--grey"
        :aria-label="isDefaultsMode ? t('general.back') : t('general.cancel')"
        :title="isDefaultsMode ? t('general.back') : t('general.cancel')"
      >
        {{ isDefaultsMode ? t("general.back") : t("general.cancel") }}
      </button>
      <button
        type="button"
        aria-label="Add Link"
        @click="addLink"
        class="button button--flat button--blue"
        :disabled="!isNewLinkValid || disabled"
        :title="editingIndex !== null ? t('general.save') : t('general.add')"
      >
        {{ editingIndex !== null ? t('general.save') : t('general.add') }}
      </button>
    </template>

    <!-- When viewing the list -->
    <template v-else-if="showPromptActions">
      <button
        type="button"
        class="button button--flat button--grey"
        :aria-label="t('general.cancel')"
        :title="t('general.cancel')"
        @click="emit('cancel')"
      >
        {{ t("general.cancel") }}
      </button>
      <button
        type="button"
        aria-label="Save Links"
        class="button button--flat button--blue"
        :disabled="disabled"
        @click="saveLinks"
        :title="t('general.save')"
      >
        {{ t("general.save") }}
      </button>
    </template>
  </div>
</template>

<script setup vapor>
import { computed, onBeforeUnmount, onMounted, ref, useTemplateRef, watch } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { state, getters, mutations } from "@/store/index.ts";
import { notify } from "@/notify/index.ts";
import { shareApi } from "@/api/index.js";
import { availableTools as availableToolsUtil } from "@/utils/toolAccess.js";
import { getIconClass } from "@/utils/material-symbols.js";
import FileList from "../files/FileList.vue";
import ToggleSwitch from "@/components/settings/ToggleSwitch.vue";
import ExpandDropdown from "@/components/settings/ExpandDropdown.vue";
import YamlEditorPanel from "@/components/prompts/YamlEditorPanel.vue";
import { sidebarLinkKey } from "@/utils/sidebarLinkKeys.js";
import { createDragReorder } from "@/utils/dragAndDropReorder.js";
import { CORE_SCHEMA, dump, load, mergeTag } from "js-yaml";
import {
  baseSidebarCategory,
  isRootOnlySidebarCategory,
  isSourceSidebarCategory,
  withRootOnlySuffix,
} from "@/utils/sidebarCategory.ts";
import EmptyState from "@/components/EmptyState.vue";

const props = defineProps({
  mode: {
    type: String,
    default: "user", // 'user', 'share', or 'defaults'
  },
  modelValue: {
    type: Array,
    default: () => [],
  },
  shareData: {
    type: Object,
    default: null,
  },
  initialSidebarLinks: {
    type: Array,
    default: null,
  },
  initialShowToolsInSidebar: {
    type: Boolean,
    default: null,
  },
  description: {
    type: String,
    default: "",
  },
  yamlDescription: {
    type: String,
    default: "",
  },
  disabled: {
    type: Boolean,
    default: false,
  },
  showPromptActions: {
    type: Boolean,
    default: true,
  },
  embedded: {
    type: Boolean,
    default: false,
  },
  promptShell: {
    type: Boolean,
    default: null,
  },
});

const emit = defineEmits({
  "update:modelValue": (_value) => true,
  save: (_payload) => true,
  cancel: () => true,
  "sub-flow-change": (_value) => true,
});

const { t } = useI18n();
const yamlEditorRef = useTemplateRef("yamlEditor");
const yamlFileInputRef = useTemplateRef("yamlFileInput");

const links = ref([]);
const showAddForm = ref(false);
const newLink = ref({
  name: "",
  category: "",
  target: "",
  icon: "",
  sourceName: "",
  sourcePath: "",
});
const availableTools = ref([
  { id: 'tools-hub', name: t('tools.title'), path: '/tools', icon: 'build' },
  ...availableToolsUtil(),
]);
const availableShares = ref([]);
const editingIndex = ref(null);
const isSelectingPath = ref(false);
const tempSelectedPath = ref("");
const tempSelectedSource = ref("");
const showToolsInSidebar = ref(true);
const yamlMode = ref(false);
const yamlText = ref("");
const editMeta = ref({ enabled: true, enforced: false });
const dragReorder = ref(createDragReorder({
  getOrder: () => getReorderSnapshot(),
  setOrder: (snapshot) => applyReorderSnapshot(snapshot),
}));

const context = computed(() => props.mode === "defaults" ? "user" : props.mode);
const isDefaultsMode = computed(() => props.mode === "defaults");

const displayEntries = computed(() => {
  if (isDefaultsMode.value) {
    return Array.isArray(props.modelValue) ? props.modelValue : [];
  }
  return links.value.map((link) => ({ link }));
});

const enforcedLinkKeys = computed(() => {
  const items = state.sidebarLinkDefaultsPolicy?.items;
  if (!Array.isArray(items)) {
    return new Set();
  }
  return new Set(
    items
      .filter((item) => item?.enforced && item?.link)
      .map((item) => sidebarLinkKey(item.link))
  );
});

const availableSources = computed(() => state.sources?.info || {});

const contextDescription = computed(() => {
  if (props.description) {
    return props.description;
  }
  return context.value === "share"
    ? t("sidebar.customizeShareLinksDescription")
    : t("sidebar.customizeLinksDescription");
});

const isNewLinkValid = computed(() => {
  if (!newLink.value.category) return false;

  // Special link types that don't need additional validation
  if (newLink.value.category === "shareInfo" ||
      newLink.value.category === "download" ||
      newLink.value.category === "divider") {
    return true;
  }

  if (newLink.value.category === "custom") {
    return newLink.value.name && newLink.value.target;
  }

  if (isSourceCategory(newLink.value.category)) {
    return newLink.value.sourceName && newLink.value.name;
  }

  if (newLink.value.category === "share") {
    return newLink.value.target && newLink.value.name;
  }

  return newLink.value.target && newLink.value.name;
});

const showIndexedUsage = computed(() => {
  const base = baseSidebarCategory(newLink.value.category);
  return base === 'source' || base === 'source-hybrid' || base === 'source-hybrid-2';
});

const showDiskUsage = computed(() => {
  const base = baseSidebarCategory(newLink.value.category);
  return base === 'source-alt' || base === 'source-hybrid' || base === 'source-hybrid-2';
});

const rootFilesystemOnly = computed(() => isRootOnlySidebarCategory(newLink.value.category));

const usageTextMode = computed(() => {
  if (baseSidebarCategory(newLink.value.category) === 'source-hybrid-2') {
    return 'disk';
  }
  return 'indexed';
});

/** Single "Source" row in the link-type dropdown; actual variant stays in newLink.category (toggles). */
const linkTypeSelectValue = computed(() => {
  if (isSourceCategory(newLink.value.category)) {
    return 'source';
  }
  return newLink.value.category;
});

/** Share link type requires manage-share permission; avoids listing shares when forbidden */
const canListShares = computed(() => context.value === "user" && getters.globalPermissions().share);

const linkTypeOptions = computed(() => {
  const options = [];
  if (context.value === "user") {
    options.push({ value: "source", label: t("general.source") });
  }
  if (canListShares.value) {
    options.push({ value: "share", label: t("general.share") });
  }
  if (context.value === "user") {
    options.push({ value: "tool", label: t("general.tool") });
  }
  options.push(
    { value: "custom", label: t("sidebar.customLink") },
    { value: "divider", label: t("general.divider") },
  );
  if (context.value === "share") {
    options.push(
      { value: "shareInfo", label: t("share.shareInfo") },
      { value: "download", label: t("general.download") },
    );
  }
  return options;
});

const sidebarSourceOptions = computed(() => Object.keys(availableSources.value).map((name) => ({
  value: name,
  label: name,
})));

const shareTargetOptions = computed(() => availableShares.value.map((share) => ({
  value: `/public/share/${share.hash}`,
  label: `${share.hash} ${t("general.of")} ${share.path}`,
})));

const toolTargetOptions = computed(() => availableTools.value.map((tool) => ({
  value: tool.path,
  label: tool.name,
})));

const usageTextModeOptions = computed(() => [
  { value: "indexed", label: t("sidebar.usageTextIndexed") },
  { value: "disk", label: t("sidebar.usageTextDisk") },
]);

const isEditingDefaultsSource = computed(() => isDefaultsMode.value
  && editingIndex.value !== null
  && isSourceCategory(newLink.value.category));

const showSourceNameField = computed(() => {
  if (isDefaultsMode.value && isSourceCategory(newLink.value.category)) {
    return isEditingDefaultsSource.value || Boolean(newLink.value.sourceName);
  }
  return Boolean(newLink.value.sourceName);
});

const editMetaLinkName = computed(() => newLink.value.name
  || newLink.value.sourceName
  || newLink.value.target
  || t("sidebar.customLink"));

const editMetaDescription = computed(() => {
  if (isSourceCategory(newLink.value.category)) {
    return t("sidebar.sidebarLinkDefaultSourceHelp");
  }
  const target = newLink.value.target || "/";
  return `${getCategoryLabel(newLink.value.category)} · ${target}`;
});

const usesPromptShell = computed(() => {
  if (props.promptShell !== null) {
    return props.promptShell;
  }
  return props.embedded;
});

const inSubFlow = computed(() => yamlMode.value || isSelectingPath.value || showAddForm.value);

const rootClass = computed(() => {
  const classes = ["sidebar-links-content"];
  if (usesPromptShell.value) {
    classes.unshift("card-content");
  }
  return classes.join(" ");
});

const bodyScrollClass = computed(() => "sidebar-links-body");

const showCardActions = computed(() => {
  if (yamlMode.value) {
    return true;
  }
  if (isSelectingPath.value || showAddForm.value) {
    return true;
  }
  return props.showPromptActions;
});

function isItemDeletable(entry) {
  if (!isDefaultsMode.value) {
    return true;
  }
  const cat = entry?.link?.category || "";
  return cat !== "source" && !cat.startsWith("source-");
}

function cloneDefaultsItems(items) {
  return (items || []).map((item) => ({
    enabled: !!item.enabled,
    enforced: !!item.enforced,
    link: { ...item.link },
  }));
}

function emitDefaultsUpdate(items) {
  const next = cloneDefaultsItems(items);
  emit("update:modelValue", next);
}

function getReorderSnapshot() {
  if (isDefaultsMode.value) {
    return cloneDefaultsItems(props.modelValue);
  }
  return [...links.value];
}

function applyReorderSnapshot(snapshot) {
  if (isDefaultsMode.value) {
    emitDefaultsUpdate(snapshot);
    return;
  }
  links.value = snapshot;
}

/** Main Tools hub uses category "tool" and target "/tools"; keep in sync when the toggle changes. */
function isMainToolsHubLink(link) {
  return link?.category === "tool" && link?.target === "/tools";
}

function syncMainToolsHubLinkRow(showHub) {
  if (context.value !== "user") return;
  if (!showHub) {
    links.value = links.value.filter((link) => !isMainToolsHubLink(link));
    return;
  }
  if (links.value.some((link) => isMainToolsHubLink(link))) {
    return;
  }
  const mainEntry = availableTools.value.find((t) => t.path === "/tools");
  const name = mainEntry ? mainEntry.name : t("tools.title");
  const icon = mainEntry ? mainEntry.icon : "build";
  links.value.push({
    name,
    category: "tool",
    target: "/tools",
    icon,
  });
}

function onShowToolsInSidebarChange(value) {
  showToolsInSidebar.value = value;
  syncMainToolsHubLinkRow(value);
}

function isLinkEnforced(link) {
  if (context.value !== "user" || getters.isAdmin()) {
    return false;
  }
  return enforcedLinkKeys.value.has(sidebarLinkKey(link));
}

function applyYamlFromEditor() {
  yamlEditorRef.value?.apply();
}

function exportYaml() {
  const text = yamlEditorRef.value?.getValue() ?? yamlText.value;
  const blob = new Blob([text], { type: "text/yaml" });
  const url = URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = url;
  link.download = isDefaultsMode.value ? "sidebar-link-defaults.yaml" : "sidebar-links.yaml";
  document.body.appendChild(link);
  link.click();
  link.remove();
  URL.revokeObjectURL(url);
}

function triggerYamlImport() {
  yamlFileInputRef.value?.click();
}

function importYaml(event) {
  const file = event.target.files?.[0];
  event.target.value = ""; // to allow selecting the same file again
  if (!file) return;
  const reader = new FileReader();
  reader.onload = () => {
    yamlText.value = typeof reader.result === "string" ? reader.result : "";
  };
  reader.readAsText(file);
}

function onYamlModeChange(enabled) {
  if (enabled) {
    const payload = isDefaultsMode.value ? defaultsYamlPayload() : links.value;
    yamlText.value = dump(payload, { lineWidth: 120, noRefs: true });
    yamlMode.value = true;
    return;
  }
  yamlMode.value = false;
}

function defaultsYamlPayload() {
  return (props.modelValue || []).map((item) => ({
    enabled: !!item.enabled,
    enforced: !!item.enforced,
    link: linkForYamlDisplay(item.link),
  }));
}

function linkForYamlDisplay(link) {
  const out = { ...link };
  if (!isSourceCategory(out.category)) {
    return out;
  }
  const sources = availableSources.value;
  if (out.sourceName && sources[out.sourceName]) {
    return out;
  }
  for (const [name, info] of Object.entries(sources)) {
    if (info?.path === out.sourceName || name === out.name) {
      out.sourceName = name;
      return out;
    }
  }
  return out;
}

function applyYamlLinks(text) {
  try {
    const parsed = load(text, { schema: CORE_SCHEMA.withTags(mergeTag) });
    if (!Array.isArray(parsed)) {
      throw new Error("expected array");
    }
    if (isDefaultsMode.value) {
      const items = parsed.map((item) => parseYamlDefaultItem(item));
      emitDefaultsUpdate(items);
      yamlMode.value = false;
      return;
    }
    links.value = parsed.map((link) => parseYamlLink(link));
    yamlMode.value = false;
    void saveLinks();
  } catch (_e) {
    notify.showError(t("sidebar.sidebarLinkDefaultsYamlInvalid"));
  }
}

function parseYamlDefaultItem(item) {
  if (!item || typeof item !== "object" || Array.isArray(item)) {
    throw new Error("invalid defaults item");
  }
  return {
    enabled: !!item.enabled,
    enforced: !!item.enforced,
    link: parseYamlLink(item.link),
  };
}

function parseYamlLink(link) {
  if (!link || typeof link !== "object" || Array.isArray(link)) {
    throw new Error("invalid link");
  }
  if (typeof link.category !== "string" || !link.category.trim()) {
    throw new Error("invalid link category");
  }
  return { ...link };
}

function getShareHash(target) {
  // Extract hash from /public/share/<hash> or /public/share/<hash>/path
  if (!target) return '';
  const parts = target.split('/');
  // parts: ['', 'public', 'share', '<hash>', ...subpath]
  if (parts.length >= 4 && parts[1] === 'public' && parts[2] === 'share') {
    return parts[3];
  }
  return '';
}

function getShareSubpath(target) {
  // Extract subpath from /public/share/<hash>/subpath
  if (!target) return '/';
  const parts = target.split('/');
  // parts: ['', 'public', 'share', '<hash>', ...subpath]
  if (parts.length >= 4 && parts[1] === 'public' && parts[2] === 'share') {
    return parts.length > 4 ? `/${parts.slice(4).join('/')}` : '/';
  }
  return '/';
}

function openIconPicker() {
  mutations.showPrompt({
    name: "IconPicker",
    props: {
      onSelect: handleIconSelect,
    },
  });
}

function handleIconSelect(iconName) {
  newLink.value.icon = iconName;
}

async function loadAvailableShares() {
  if (!canListShares.value) {
    availableShares.value = [];
    return;
  }
  try {
    availableShares.value = await shareApi.list();
  } catch (error) {
    console.error("Failed to load shares:", error);
    availableShares.value = [];
  }
}

function getDefaultLinks() {
  // Generate default links from sources
  const defaultLinks = [];

  if (availableSources.value) {
    for (const sourceName of Object.keys(availableSources.value)) {
      defaultLinks.push({
        name: sourceName,
        category: 'source',
        target: '/', // Relative path to source root
        icon: '', // No icon by default - will show animated status indicator
        sourceName: sourceName,
      });
    }
  }

  return defaultLinks;
}

function isSourceCategory(category) {
  return isSourceSidebarCategory(category);
}

function updateUsageToggles(toggleType, value) {
  const indexed = toggleType === 'indexed' ? value : showIndexedUsage.value;
  const disk = toggleType === 'disk' ? value : showDiskUsage.value;
  const base = baseSidebarCategory(newLink.value.category);

  let category;
  if (indexed && disk) {
    category = base === 'source-hybrid-2' ? 'source-hybrid-2' : 'source-hybrid';
  } else if (indexed && !disk) {
    category = 'source';
  } else if (!indexed && disk) {
    category = 'source-alt';
  } else {
    category = 'source-minimal';
  }
  newLink.value.category = withRootOnlySuffix(category, rootFilesystemOnly.value);
}

function updateUsageTextMode(mode) {
  const category = mode === "disk" ? 'source-hybrid-2' : 'source-hybrid';
  newLink.value.category = withRootOnlySuffix(category, rootFilesystemOnly.value);
}

function updateRootFilesystemOnly(value) {
  newLink.value.category = withRootOnlySuffix(newLink.value.category, value);
}

function getCategoryLabel(category) {
  switch (category) {
    case 'source':
    case 'source-minimal':
    case 'source-alt':
    case 'source-hybrid':
    case 'source-hybrid-2':
      return t('general.source');
    case 'tool':
      return t('general.tool');
    case 'custom':
      return t('sidebar.customLink');
    case 'share':
      return t('general.share');
    case 'shareInfo':
      return t('share.shareInfo');
    case 'download':
      return t('general.download');
    case 'divider':
      return t('general.divider');
    default:
      return category;
  }
}

function getLinkDisplayName(link) {
  // For dividers, show the name or a default
  if (link.category === 'divider') {
    return link.name || t('general.divider');
  }

  // Links saved with the translation key as their name
  if (link.category === 'shareInfo' && link.name === 'share.shareInfo') {
    return t('share.shareInfo');
  }
  if (link.category === 'download' && link.name === 'general.download') {
    return t('general.download');
  }
  return link.name;
}

function resetNewLinkFormForTypeSwitch() {
  newLink.value.name = "";
  newLink.value.target = "";
  newLink.value.icon = "";
  newLink.value.sourceName = "";
  newLink.value.sourcePath = "";
}

function onLinkTypeChange(value) {
  if (value === "source") {
    if (!isSourceCategory(newLink.value.category)) {
      resetNewLinkFormForTypeSwitch();
      newLink.value.category = "source";
    }
    return;
  }
  if (value !== newLink.value.category || isSourceCategory(newLink.value.category)) {
    resetNewLinkFormForTypeSwitch();
    newLink.value.category = value;
    if (value === "shareInfo") {
      newLink.value.name = t("share.shareInfo");
      newLink.value.icon = "qr_code";
    } else if (value === "download") {
      newLink.value.name = t("general.download");
      newLink.value.icon = "download";
    }
  }
  if (value === "share") {
    void loadAvailableShares();
  }
}

function handleSourceChange() {
  if (newLink.value.sourceName) {
    // Only set default name if user hasn't entered one yet
    if (!newLink.value.name) {
      newLink.value.name = newLink.value.sourceName;
    }
    // No icon by default - will show animated status indicator
    if (!newLink.value.icon) {
      newLink.value.icon = "";
    }
    newLink.value.sourcePath = "/";
  }
}

function handleShareChange() {
  if (newLink.value.target) {
    const hash = getShareHash(newLink.value.target);
    const share = availableShares.value.find(s => s.hash === hash);
    if (share) {
      // Only set default name if user hasn't entered one yet
      if (!newLink.value.name) {
        newLink.value.name = `Share: ${share.hash}`;
      }
      // Suggest default icon if not set
      if (!newLink.value.icon) {
        newLink.value.icon = "share";
      }
    }
  }
}

function handleToolChange() {
  const tool = availableTools.value.find(t => t.path === newLink.value.target);
  if (tool) {
    // Only set default name and icon if user hasn't entered them yet
    if (!newLink.value.name) {
      newLink.value.name = tool.name;
    }
    if (!newLink.value.icon) {
      newLink.value.icon = tool.icon;
    }
  }
}

function openPathBrowser(type) {
  // Show file list for path browsing
  isSelectingPath.value = true;
  if (type === 'source') {
    tempSelectedPath.value = newLink.value.sourcePath || '/';
    tempSelectedSource.value = newLink.value.sourceName;
  } else if (type === 'share') {
    tempSelectedPath.value = getShareSubpath(newLink.value.target);
    tempSelectedSource.value = '';
  }
}

function updateSelectedPath(pathOrData) {
  // Handle both old format (string) and new format (object with path and source)
  if (typeof pathOrData === 'string') {
    tempSelectedPath.value = pathOrData;
  } else if (pathOrData?.path) {
    tempSelectedPath.value = pathOrData.path;
    tempSelectedSource.value = pathOrData.source;
  }
}

function confirmPathSelection() {
  // Apply the selected path to the link based on category
  if (isSourceCategory(newLink.value.category)) {
    newLink.value.sourcePath = tempSelectedPath.value;
  } else if (newLink.value.category === 'share') {
    // Update target with new subpath
    const hash = getShareHash(newLink.value.target);
    const subpath = tempSelectedPath.value === '/' ? '' : tempSelectedPath.value;
    newLink.value.target = `/public/share/${hash}${subpath}`;
  }
  isSelectingPath.value = false;
}

function cancelPathSelection() {
  // Cancel path selection and return to form
  isSelectingPath.value = false;
  tempSelectedPath.value = "";
  tempSelectedSource.value = "";
}

function openAddLink() {
  editingIndex.value = null;
  editMeta.value = { enabled: true, enforced: false };
  newLink.value = {
    name: "",
    category: isDefaultsMode.value ? "custom" : "",
    target: "",
    icon: "",
    sourceName: "",
    sourcePath: "",
  };
  showAddForm.value = true;
}

function editLink(entry, index) {
  const link = entry?.link;
  if (!link || isLinkEnforced(link)) return;
  editingIndex.value = index;

  if (isDefaultsMode.value) {
    editMeta.value = {
      enabled: !!entry.enabled,
      enforced: !!entry.enforced,
    };
  }

  showAddForm.value = true;

  // Populate form with existing link data (category stays source or source-minimal)
  const isSource = isSourceCategory(link.category);
  newLink.value = {
    name: link.name,
    category: link.category,
    target: isSource ? "" : (link.target || ""),
    icon: link.icon || "",
    sourceName: link.sourceName || "",
    sourcePath: isSource ? (link.target || "/") : "/",
  };
  if (link.category === "share") {
    void loadAvailableShares();
  }
}

function addLink() {
  if (!isNewLinkValid.value) return;

  // Build the link object based on category
  // Always include: name, category, target, icon, and conditionally sourceName/shareHash
  const linkData = {
    name: newLink.value.name,
    category: newLink.value.category,
    icon: newLink.value.icon,
    target: "",
  };

  // Process target and additional fields based on category
  if (newLink.value.category === "shareInfo") {
    // ShareInfo is a special action link
    linkData.target = "#";
  } else if (newLink.value.category === "download") {
    // Download is a special action link
    linkData.target = "#";
  } else if (newLink.value.category === "divider") {
    // Divider is a visual separator with no action
    linkData.target = "#";
    linkData.name = newLink.value.name || ""; // Keep the custom name if provided
    linkData.icon = ""; // Dividers don't need an icon
  } else if (newLink.value.category === "custom") {
    linkData.target = processCustomUrl(newLink.value.target);
  } else if (isSourceCategory(newLink.value.category)) {
    // For sources: target is relative path, sourceName identifies the source; category is "source" or "source-minimal"
    linkData.category = newLink.value.category;
    linkData.target = newLink.value.sourcePath || '/';
    linkData.sourceName = newLink.value.sourceName;
  } else if (newLink.value.category === "share") {
    // For shares: target is already the full path /public/share/<hash>/<subpath>
    linkData.target = newLink.value.target;
  } else if (newLink.value.category === "tool") {
    linkData.target = newLink.value.target;
  }

  if (editingIndex.value !== null) {
    if (isDefaultsMode.value) {
      const items = cloneDefaultsItems(props.modelValue);
      items[editingIndex.value] = {
        enabled: editMeta.value.enabled,
        enforced: editMeta.value.enforced,
        link: linkData,
      };
      emitDefaultsUpdate(items);
    } else {
      links.value[editingIndex.value] = linkData;
    }
  } else if (isDefaultsMode.value) {
    const items = cloneDefaultsItems(props.modelValue);
    items.push({
      enabled: editMeta.value.enabled,
      enforced: editMeta.value.enforced,
      link: linkData,
    });
    emitDefaultsUpdate(items);
  } else {
    links.value.push(linkData);
  }

  // Close the form and return to list view
  cancelAddLink();
}

function processCustomUrl(url) {
  // Check if it's an external URL (case insensitive)
  const lowerUrl = url.toLowerCase();
  if (lowerUrl.startsWith('http://') || lowerUrl.startsWith('https://')) {
    // Leave external URLs as-is
    return url;
  }
  // For internal paths, normalize by adding a starting slash if missing
  if (!url.startsWith('/')) {
    return `/${url}`; // assume relative path
  }
  return url;
}

function removeLink(index) {
  if (isDefaultsMode.value) {
    const items = cloneDefaultsItems(props.modelValue);
    items.splice(index, 1);
    emitDefaultsUpdate(items);
    return;
  }
  links.value.splice(index, 1);
}

function cancelAddLink() {
  showAddForm.value = false;
  editingIndex.value = null;
  editMeta.value = { enabled: true, enforced: false };
  newLink.value = {
    name: "",
    category: "",
    target: "",
    icon: "",
    sourceName: "",
    sourcePath: "",
  };
}

async function saveLinks() {
  if (isDefaultsMode.value) {
    emit("save", cloneDefaultsItems(props.modelValue));
    return;
  }
  emit("save", {
    links: [...links.value],
    showToolsInSidebar: showToolsInSidebar.value,
  });
}

watch(inSubFlow, (value) => {
  emit("sub-flow-change", value);
}, { immediate: true });

onMounted(async () => {
  if (isDefaultsMode.value) {
    return;
  }

  // Initialize with existing sidebar links based on context
  if (context.value === 'share' && props.shareData?.sidebarLinks) {
    links.value = [...props.shareData.sidebarLinks];
  } else if (Array.isArray(props.initialSidebarLinks)) {
    links.value = [...props.initialSidebarLinks];
  } else if (context.value === 'user' && state.user?.sidebarLinks && state.user?.sidebarLinks.length > 0) {
    links.value = [...state.user.sidebarLinks];
  } else if (context.value === 'user') {
    // Generate default links from sources for user context
    links.value = getDefaultLinks();
  }

  if (context.value === 'user') {
    if (typeof props.initialShowToolsInSidebar === 'boolean') {
      showToolsInSidebar.value = props.initialShowToolsInSidebar;
    } else if (typeof state.user?.showToolsInSidebar === 'boolean') {
      showToolsInSidebar.value = state.user?.showToolsInSidebar;
    } else {
      showToolsInSidebar.value = true;
    }
    syncMainToolsHubLinkRow(showToolsInSidebar.value);
  }

  // Share list loads lazily when adding/editing a share link (requires permission).
});

onBeforeUnmount(() => {
  dragReorder.value.cancel();
});
</script>

<style scoped>

.settings-items {
  margin-top: 0;
  margin-bottom: var(--space-2);
  width: 100%;
  box-sizing: border-box;
}

.padding-top {
  margin-top: var(--space-2);
}

.links-list {
  width: 100%;
  box-sizing: border-box;
}

.links-list h3,
.add-link-form h3 {
  margin-bottom: var(--space-2);
  font-size: var(--text-base);
  font-weight: var(--weight-bold);
}

.empty-state {
  font-style: italic;
}

.add-link-form h3 {
  margin-top: 0;
  margin-bottom: var(--space-3);
  font-size: var(--text-base);
}

.links-container {
  display: flex;
  flex-direction: column;
  padding-bottom: var(--space-2);
  gap: var(--space-2);
  min-width: 0;
  max-width: 100%;
}

/* Link item styles */
.link-item {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  width: 100%;
  max-width: 100%;
  min-width: 0;
  box-sizing: border-box;
  background: var(--surfaceSecondary);
  transition: opacity 0.2s ease, background-color 0.2s ease;
}

.link-item.input:hover {
  border-color: var(--hoverOverlay);
}

.link-item.dragging {
  opacity: 0.5;
  border-color: var(--primaryColor);
  background: var(--surfacePrimary);
}

.link-drag-handle {
  color: var(--textSecondary);
  cursor: grab;
  touch-action: none;
}

.link-drag-handle:active {
  cursor: grabbing;
}

.link-icon {
  color: var(--primaryColor);
}

.link-details {
  display: flex;
  flex-direction: column;
  gap: var(--space-1);
  flex: 1 1 auto;
  min-width: 0;
  overflow: hidden;
}

.link-name,
.link-category {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.link-name {
  font-weight: var(--weight-normal);
}

.link-category {
  font-size: var(--text-sm);
  color: var(--textSecondary);
}

.add-link-section {
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
  width: 100%;
  box-sizing: border-box;
}

.add-link-button {
  width: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: var(--space-2);
}

.sidebar-links-body {
  display: flex;
  flex-direction: column;
  align-items: stretch;
  flex: 1 1 auto;
  min-width: 0;
  width: 100%;
  box-sizing: border-box;
}

.add-link-form {
  padding: 0;
  margin-top: 0;
}

.form-group p {
  margin: var(--space-2)
}

.sidebar-links-content > p {
  width: 100%;
  margin: 0 0 var(--space-2);
  box-sizing: border-box;
}

.form-group p:first-of-type,
.add-link-form>p:first-of-type {
  margin-top: 0;
}

/* Icon preview styles */
.icon-input-group {
  display: flex;
  align-items: center;
  gap: var(--space-2);
}

.icon-input {
  flex: 1;
}

.sidebar-links-content {
  min-width: 0;
  width: 100%;
  box-sizing: border-box;
}

.sidebar-links-content .settings-items :deep(.item),
.sidebar-links-content .settings-items :deep(.toggle-container) {
  width: 100%;
  max-width: 100%;
  box-sizing: border-box;
}

.sidebar-link-default-edit-row {
  display: flex;
  align-items: center;
  gap: var(--space-3);
  margin-bottom: var(--space-3);
}

.sidebar-link-default-toggle {
  flex: 1 1 auto;
  min-width: 0;
}

.sidebar-links-editor-header {
  flex: 0 0 auto;
  min-width: 0;
}

.sidebar-links-content .settings-items {
  min-width: 0;
  align-self: stretch;
}

.yaml-editor-container {
  flex: 1 1 auto;
  min-height: 50vh;
  display: flex;
  flex-direction: column;
}
</style>
