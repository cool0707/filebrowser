<template>
  <SettingsAccordion v-model="expandedSection" class="user-profile-preferences">
    <SettingsItem
      v-if="sectionVisible('themeLanguage')"
      aria-label="themeLanguage"
      name="themeLanguage"
      :accordion="!sectionKey"
      :title="t('profileSettings.themeAndLanguage')"
      :collapsable="!sectionKey"
      :hidden="!!sectionKey"
      :start-collapsed="sectionStartsCollapsed('themeLanguage')"
    >
      <div class="settings-items">
        <ProfileEnforceableField :enforceable="enforceable">
          <h4>{{ t('profileSettings.darkMode') }}</h4>
          <div
            class="form-flex-group"
            @mouseenter="showEnforcedTooltipIfLocked($event, 'ui', 'darkMode')"
            @mouseleave="hideTooltip"
          >
            <ExpandDropdown
              v-model="darkMode"
              :options="darkModeChoices"
              :aria-label="t('profileSettings.darkMode')"
              :disabled="fieldDisabled('ui', 'darkMode')"
            />
          </div>
          <template #enforce>
            <ProfileEnforceSwitch
              :visible="enforceable"
              :enforced="enforcedFlag('ui', 'darkMode')"
              :disabled="disabled"
              @update:enforced="(v) => emitEnforced('ui', 'darkMode', v)"
            />
          </template>
        </ProfileEnforceableField>
        <ProfileEnforceableField :enforceable="enforceable">
          <h4>{{ t("settings.themeColor") }}</h4>
          <div
            class="theme-color-group"
            @mouseenter="showEnforcedTooltipIfLocked($event, 'ui', 'themeColor')"
            @mouseleave="hideTooltip"
          >
            <button
              v-for="choice in colorChoices"
              :key="choice.value"
              type="button"
              class="color-swatch"
              :class="{ active: themeColorValue === choice.value }"
              :style="{ '--swatch': choice.value }"
              :title="choice.label"
              :aria-label="choice.label"
              :aria-pressed="themeColorValue === choice.value"
              :disabled="themeColorDisabled"
              @click="setColor(choice.value)"
            >
              <i v-if="themeColorValue === choice.value" class="material-symbols" aria-hidden="true">check</i>
            </button>
            <label
              class="color-swatch color-swatch--custom"
              :class="{ active: customColorActive, disabled: themeColorDisabled }"
              :style="customColorActive ? { '--swatch': customColorValue } : null"
              :title="t('colors.custom')"
            >
              <i class="material-symbols" aria-hidden="true">palette</i>
              <input
                type="color"
                :value="customColorValue"
                :aria-label="t('colors.custom')"
                :disabled="themeColorDisabled"
                @change="setColor($event.target.value)"
              />
            </label>
          </div>
          <template #enforce>
            <ProfileEnforceSwitch
              :visible="enforceable"
              :enforced="enforcedFlag('ui', 'themeColor')"
              :disabled="disabled"
              @update:enforced="(v) => emitEnforced('ui', 'themeColor', v)"
            />
          </template>
        </ProfileEnforceableField>
        <ProfileEnforceableField
          v-if="themeOptions.length > 0 && !browserOnly"
          :enforceable="enforceable"
        >
          <h4>{{ t("profileSettings.customTheme") }}</h4>
          <div
            class="form-flex-group"
            @mouseenter="showEnforcedTooltipIfLocked($event, 'ui', 'customTheme')"
            @mouseleave="hideTooltip"
          >
            <ExpandDropdown
              v-model="selectedTheme"
              :options="themeOptions"
              :aria-label="t('general.theme')"
              :disabled="fieldDisabled('ui', 'customTheme')"
              @update:model-value="onThemeChange"
            />
          </div>
          <template #enforce>
            <ProfileEnforceSwitch
              :visible="enforceable"
              :enforced="enforcedFlag('ui', 'customTheme')"
              :disabled="disabled"
              @update:enforced="(v) => emitEnforced('ui', 'customTheme', v)"
            />
          </template>
        </ProfileEnforceableField>
        <ProfileEnforceableField :enforceable="enforceable">
          <h4>{{ t("general.language") }}</h4>
          <div
            class="form-flex-group"
            @mouseenter="showEnforcedTooltipIfLocked($event, 'ui', 'locale')"
            @mouseleave="hideTooltip"
          >
            <Languages
              :locale="localeValue"
              :disabled="fieldDisabled('ui', 'locale')"
              @update:locale="onLocaleChange"
            />
          </div>
          <template #enforce>
            <ProfileEnforceSwitch
              :visible="enforceable"
              :enforced="enforcedFlag('ui', 'locale')"
              :disabled="disabled"
              @update:enforced="(v) => emitEnforced('ui', 'locale', v)"
            />
          </template>
        </ProfileEnforceableField>
        <ProfilePreferenceToggle
          field="dateFormat"
          section="listing"
          :name="t('profileSettings.setDateFormat')"
        />
        <ProfilePreferenceToggle
          field="promptRightCloseButton"
          section="listing"
          :name="t('profileSettings.promptRightCloseButton')"
        />
      </div>
    </SettingsItem>

    <SettingsItem
      v-if="sectionVisible('listingOptions')"
      aria-label="listingOptions"
      name="listingOptions"
      :accordion="!sectionKey"
      :title="t('settings.listingOptions')"
      :collapsable="!sectionKey"
      :hidden="!!sectionKey"
      :start-collapsed="sectionStartsCollapsed('listingOptions')"
    >
      <div class="settings-items">
        <h3 class="settings-subtitle">{{ t("settings.groupDisplay") }}</h3>
        <ProfileEnforceableField
          :enforceable="enforceable"
          :stacked="false"
        >
          <div class="settings-items">
            <SettingsButton
              value-row
              :name="t('profileSettings.defaultViewMode')"
              :disabled="fieldDisabled('listing', 'viewMode') && fieldDisabled('listing', 'gallerySize')"
              @activate="openDefaultViewPref"
              @mouseenter="showEnforcedTooltipIfLocked($event, 'listing', 'viewMode')"
              @mouseleave="hideTooltip"
            />
          </div>
          <template #enforce>
            <ProfileEnforceSwitch
              :visible="enforceable"
              :enforced="enforcedFlag('listing', 'viewMode')"
              :disabled="disabled"
              @update:enforced="(v) => emitEnforced('listing', 'viewMode', v)"
            />
          </template>
        </ProfileEnforceableField>
        <ProfilePreferenceToggle
          v-if="!browserOnly"
          field="showHidden"
          section="listing"
          :name="t('profileSettings.showHiddenFiles')"
        />
        <ProfilePreferenceToggle
          field="showTypeColumn"
          section="listing"
          :name="t('profileSettings.showTypeColumn')"
        />
        <ProfilePreferenceToggle
          field="showCreationDateColumn"
          section="listing"
          :name="t('profileSettings.showCreationDateColumn')"
        />
        <ProfileEnforceableField v-if="!browserOnly" :enforceable="enforceable">
          <h4>{{ t("profileSettings.hideFileExt") }}</h4>
          <div
            class="form-flex-group"
            @mouseenter="showEnforcedTooltipIfLocked($event, 'listing', 'hideFileExt')"
            @mouseleave="hideTooltip"
          >
            <input
              class="input form-form flat-right disable-viewing"
              :class="{ 'form-invalid': !validateExtensions(formHideExt) }"
              type="text"
              :placeholder="t('profileSettings.disableFileExtensions')"
              v-model="formHideExt"
              :disabled="fieldDisabled('listing', 'hideFileExt')"
            />
            <button
              type="button"
              class="button button--outline form-button flat-left"
              :disabled="fieldDisabled('listing', 'hideFileExt')"
              @click="submitHideExtChange"
            >
              {{ t("general.save") }}
            </button>
          </div>
          <template #enforce>
            <ProfileEnforceSwitch
              :visible="enforceable"
              :enforced="enforcedFlag('listing', 'hideFileExt')"
              :disabled="disabled"
              @update:enforced="(v) => emitEnforced('listing', 'hideFileExt', v)"
            />
          </template>
        </ProfileEnforceableField>
        <h3 class="settings-subtitle">{{ t("settings.groupActions") }}</h3>
        <ProfilePreferenceToggle
          field="singleClick"
          section="listing"
          :name="t('profileSettings.singleClick')"
        />
        <ProfilePreferenceToggle
          field="quickDownload"
          section="listing"
          :name="t('profileSettings.showQuickDownload')"
        />
        <ProfilePreferenceToggle
          field="showCopyPath"
          section="listing"
          :name="t('profileSettings.showCopyPath')"
        />
        <ProfilePreferenceToggle
          field="showSelectMultiple"
          section="listing"
          :name="t('profileSettings.showSelectMultiple')"
        />
        <ProfilePreferenceToggle
          field="deleteWithoutConfirming"
          section="listing"
          :name="t('profileSettings.deleteWithoutConfirming')"
        />
        <ProfilePreferenceToggle
          field="deleteAfterArchive"
          section="listing"
          :name="t('profileSettings.deleteAfterArchive')"
        />
        <ProfileEnforceableField
          :enforceable="enforceable"
          :stacked="false"
        >
          <div class="settings-items">
            <SettingsButton
              value-row
              :name="t('prompts.newFileTemplate')"
              :disabled="fieldDisabled('listing', 'newFileTemplate')"
              @activate="openNewFileTemplateEditor"
              @mouseenter="showEnforcedTooltipIfLocked($event, 'listing', 'newFileTemplate')"
              @mouseleave="hideTooltip"
            />
          </div>
          <template #enforce>
            <ProfileEnforceSwitch
              :visible="enforceable"
              :enforced="enforcedFlag('listing', 'newFileTemplate')"
              :disabled="disabled"
              @update:enforced="(v) => emitEnforced('listing', 'newFileTemplate', v)"
            />
          </template>
        </ProfileEnforceableField>
      </div>
    </SettingsItem>

    <SettingsItem
      v-if="sectionVisible('thumbnailOptions')"
      aria-label="thumbnailOptions"
      name="thumbnailOptions"
      :accordion="!sectionKey"
      :title="t('profileSettings.thumbnailOptions')"
      :collapsable="!sectionKey"
      :hidden="!!sectionKey"
      :start-collapsed="sectionStartsCollapsed('thumbnailOptions')"
    >
      <div class="settings-items">
        <ToggleSwitch
          v-if="showThumbnailMaster"
          class="item"
          :enforceable="enforceable"
          :enforced="enforcedFlag('preview', 'image')"
          v-model="showThumbnailsForPreviews"
          @change="onThumbnailMasterChange"
          @update:enforced="(v) => emitEnforced('preview', 'image', v)"
          :disabled="valueDisabled('preview', 'image')"
          :enforcement-disabled="enforcementDisabled('preview', 'image')"
          :enforcement-locked="isEnforcementLocked('preview', 'image')"
          :value-tooltip="configLockTooltip('preview', 'image')"
          :name="t('profileSettings.showThumbnails')"
        />
        <template v-if="!showThumbnailMaster || showThumbnailsForPreviews">
          <ProfilePreferenceToggle
            field="image"
            section="preview"
            :name="t('general.images')"
          />
          <ProfilePreferenceToggle
            field="video"
            section="preview"
            :name="t('general.videos')"
          />
          <ProfilePreferenceToggle
            field="audio"
            section="preview"
            :name="t('general.audio')"
          />
          <ProfilePreferenceToggle
            field="office"
            section="preview"
            :name="t('general.office')"
          />
          <ProfilePreferenceToggle
            field="folder"
            section="preview"
            :name="t('general.folders')"
          />
          <ProfilePreferenceToggle
            field="models"
            section="preview"
            :name="t('general.models')"
          />
          <ProfilePreferenceToggle
            field="popup"
            section="preview"
            :name="t('profileSettings.popupPreview')"
          />
          <ProfilePreferenceToggle
            v-if="motionPreviewVisible"
            field="motionVideoPreview"
            section="preview"
            :name="t('profileSettings.previewMotion')"
          />
        </template>
        <template v-if="(!showThumbnailMaster || showThumbnailsForPreviews)">
          <ProfileEnforceableField :enforceable="enforceable">
            <h4>{{ t("profileSettings.disableThumbnailPreviews") }}</h4>
            <div
              class="form-flex-group"
              @mouseenter="showEnforcedTooltipIfLocked($event, 'preview', 'disablePreviewExt')"
              @mouseleave="hideTooltip"
            >
              <input
                class="input form-form flat-right disable-viewing"
                :class="{ 'form-invalid': !validateExtensions(formDisablePreviews) }"
                type="text"
                :placeholder="t('profileSettings.disableFileExtensions')"
                v-model="formDisablePreviews"
                :disabled="fieldDisabled('preview', 'disablePreviewExt')"
              />
              <button
                type="button"
                class="button button--outline form-button flat-left"
                :disabled="fieldDisabled('preview', 'disablePreviewExt')"
                @click="submitDisablePreviewsChange"
              >
                {{ t("general.save") }}
              </button>
            </div>
            <template #enforce>
              <ProfileEnforceSwitch
                :visible="enforceable"
                :enforced="enforcedFlag('preview', 'disablePreviewExt')"
                :disabled="disabled"
                @update:enforced="(v) => emitEnforced('preview', 'disablePreviewExt', v)"
              />
            </template>
          </ProfileEnforceableField>
        </template>
      </div>
    </SettingsItem>

    <SettingsItem
      v-if="sectionVisible('sidebarOptions')"
      aria-label="sidebarOptions"
      name="sidebarOptions"
      :accordion="!sectionKey"
      :title="t('profileSettings.sidebarOptions')"
      :collapsable="!sectionKey"
      :hidden="!!sectionKey"
      :start-collapsed="sectionStartsCollapsed('sidebarOptions')"
    >
      <div class="settings-items">
        <ProfilePreferenceToggle
          field="disableHideOnPreview"
          section="sidebar"
          :name="t('profileSettings.disableHideSidebar')"
        />
        <ProfilePreferenceToggle
          field="hideFileActions"
          section="sidebar"
          :name="t('profileSettings.hideSidebarFileActions')"
        />
        <ProfilePreferenceToggle
          field="hideStorage"
          section="sidebar"
          :name="t('profileSettings.hideSidebarStorage')"
        />
        <ProfilePreferenceToggle
          field="sticky"
          section="sidebar"
          :name="t('profileSettings.stickySidebar')"
        />
        <ProfilePreferenceToggle
          field="hideFiles"
          section="sidebar"
          :name="t('profileSettings.hideFilesInTree')"
        />
        <ToggleSwitch
          class="item"
          :enforceable="enforceable"
          :enforced="enforcedFlag('sidebar', 'showTools')"
          v-model="showToolsInSidebar"
          @change="() => emitSectionChange('sidebar', 'showTools')"
          @update:enforced="(v) => emitEnforced('sidebar', 'showTools', v)"
          :disabled="fieldDisabled('sidebar', 'showTools')"
          :enforcement-locked="isEnforcementLocked('sidebar', 'showTools')"
          :name="t('profileSettings.showToolsInSidebar')"
        />
        <ProfilePreferenceToggle
          field="disableOptions"
          section="search"
          :name="t('profileSettings.disableSearchOptions')"
        />
      </div>
    </SettingsItem>

    <SettingsItem
      v-if="sectionVisible('fileViewerOptions')"
      aria-label="fileViewerOptions"
      name="fileViewerOptions"
      :accordion="!sectionKey"
      :title="t('profileSettings.fileViewerOptions')"
      :collapsable="!sectionKey"
      :hidden="!!sectionKey"
      :start-collapsed="sectionStartsCollapsed('fileViewerOptions')"
    >
      <div class="settings-items">
        <ToggleSwitch
          class="item"
          :enforceable="enforceable"
          :enforced="enforcedFlag('fileViewer', 'autoplayMedia')"
          v-model="autoplayMedia"
          @change="() => emitSectionChange('fileViewer', 'autoplayMedia')"
          @update:enforced="(v) => emitEnforced('fileViewer', 'autoplayMedia', v)"
          :disabled="fieldDisabled('fileViewer', 'autoplayMedia')"
          :enforcement-locked="isEnforcementLocked('fileViewer', 'autoplayMedia')"
          :name="t('profileSettings.autoplayMedia')"
        />
        <ProfilePreferenceToggle
          v-for="viewer in preferEditorViewers"
          :key="viewer.field"
          :field="viewer.field"
          section="fileViewer"
          :name="t('profileSettings.preferEditor', { filetype: viewer.filetype })"
        />
        <ProfileEnforceableField :enforceable="enforceable">
          <h4>{{ t("profileSettings.disableViewingFiles") }}</h4>
          <div
            class="form-flex-group"
            @mouseenter="showEnforcedTooltipIfLocked($event, 'fileViewer', 'disableViewingExt')"
            @mouseleave="hideTooltip"
          >
            <input
              class="input form-form flat-right disable-viewing"
              :class="{ 'form-invalid': !validateExtensions(formDisabledViewing) }"
              type="text"
              :placeholder="t('profileSettings.disableFileExtensions')"
              v-model="formDisabledViewing"
              :disabled="fieldDisabled('fileViewer', 'disableViewingExt')"
            />
            <button
              type="button"
              class="button button--outline form-button flat-left"
              :disabled="fieldDisabled('fileViewer', 'disableViewingExt')"
              @click="submitDisabledViewingChange"
            >
              {{ t("general.save") }}
            </button>
          </div>
          <template #enforce>
            <ProfileEnforceSwitch
              :visible="enforceable"
              :enforced="enforcedFlag('fileViewer', 'disableViewingExt')"
              :disabled="disabled"
              @update:enforced="(v) => emitEnforced('fileViewer', 'disableViewingExt', v)"
            />
          </template>
        </ProfileEnforceableField>
        <template v-if="onlyOfficeAvailable">
          <ProfileEnforceableField :enforceable="enforceable">
            <h4>{{ t("profileSettings.disableOfficeEditor") }}</h4>
            <div
              class="form-flex-group"
              @mouseenter="showEnforcedTooltipIfLocked($event, 'fileViewer', 'disableOnlyOfficeExt')"
              @mouseleave="hideTooltip"
            >
              <input
                class="input form-form flat-right"
                :class="{ 'form-invalid': !validateExtensions(formDisableOfficeViewing) }"
                type="text"
                :placeholder="t('profileSettings.disableFileExtensions')"
                v-model="formDisableOfficeViewing"
                :disabled="fieldDisabled('fileViewer', 'disableOnlyOfficeExt')"
              />
              <button
                type="button"
                class="button button--outline form-button flat-left"
                :disabled="fieldDisabled('fileViewer', 'disableOnlyOfficeExt')"
                @click="submitDisableOfficeViewingChange"
              >
                {{ t("general.save") }}
              </button>
            </div>
            <template #enforce>
              <ProfileEnforceSwitch
                :visible="enforceable"
                :enforced="enforcedFlag('fileViewer', 'disableOnlyOfficeExt')"
                :disabled="disabled"
                @update:enforced="(v) => emitEnforced('fileViewer', 'disableOnlyOfficeExt', v)"
              />
            </template>
          </ProfileEnforceableField>
          <ProfilePreferenceToggle
            field="debugOffice"
            section="fileViewer"
            :name="t('profileSettings.debugOfficeEditor')"
          />
        </template>
      </div>
    </SettingsItem>
  </SettingsAccordion>
</template>

<script setup vapor>
import { computed, onMounted, provide, ref, watch } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { notify } from "@/notify/index.ts";
import { isCustomThemeColor, toHexColor } from "@/utils/themeColor.ts";
import { globalVars } from "@/utils/constants.ts";
import {
  hideInteractiveTooltip,
  showHoverTooltip,
} from "@/utils/tooltipHelp.js";
import { getters, mutations } from "@/store/index.ts";
import { getObjectProperty, setObjectProperty } from "@/utils/object.js";
import { normalizeDarkMode } from "@/utils/theme.js";
import ProfilePreferenceToggle from "@/components/settings/ProfilePreferenceToggle.vue";
import ProfileEnforceSwitch from "@/components/settings/ProfileEnforceSwitch.vue";
import ProfileEnforceableField from "@/components/settings/ProfileEnforceableField.vue";
import ToggleSwitch from "@/components/settings/ToggleSwitch.vue";
import SettingsItem from "@/components/settings/SettingsItem.vue";
import SettingsAccordion from "@/components/settings/SettingsAccordion.vue";
import Languages from "@/components/settings/Languages.vue";
import ExpandDropdown from "@/components/settings/ExpandDropdown.vue";
import SettingsButton from "@/components/settings/SettingsButton.vue";

const props = defineProps({
  modelValue: {
    type: Object,
    required: true,
  },
  enforced: {
    type: Object,
    default: () => ({}),
  },
  enforceable: {
    type: Boolean,
    default: false,
  },
  disabled: {
    type: Boolean,
    default: false,
  },
  configLockedPaths: {
    type: Array,
    default: () => [],
  },
  showThumbnailMaster: {
    type: Boolean,
    default: false,
  },
  /** When true, enforced policy disables fields even for admin actors (e.g. admin user edit). */
  respectEnforcedPolicy: {
    type: Boolean,
    default: false,
  },
  /** Which settings group is expanded initially; null collapses all. */
  defaultExpandedSection: {
    type: String,
    default: "listingOptions",
  },
  sectionKey: {
    type: String,
    default: null,
  },
  /** The settings are kept in the browser (guests): leaves out the ones the server applies. */
  browserOnly: {
    type: Boolean,
    default: false,
  },
});

const emit = defineEmits({
  "update:modelValue": (sections) => typeof sections === "object" && sections !== null,
  changed: (change) => typeof change?.section === "string",
  "enforced-change": (change) => typeof change?.section === "string",
  "theme-color": (color) => typeof color === "string",
  "locale-change": (locale) => typeof locale === "string",
});

const { t } = useI18n();

const expandedSection = ref(null);
const formDisablePreviews = ref("");
const formDisabledViewing = ref("");
const formDisableOfficeViewing = ref("");
const formHideExt = ref("");
// one toggle per rich-text viewer; to cover another viewer add its field here
const preferEditorViewers = ref([
  { field: "preferEditorForMarkdown", filetype: "Markdown" },
  { field: "preferEditorForHtml", filetype: "HTML" },
]);

const sections = computed({
  get: () => {
    return props.modelValue;
  },
  set: (val) => {
    emit("update:modelValue", val);
  },
});

const halloweenSeason = computed(() => getters.eventThemeAvailable() === "halloween");
const halloweenActive = computed(() => getters.eventTheme() === "halloween");
const onlyOfficeAvailable = computed(() => globalVars.onlyOfficeUrl !== "");
const availableThemes = computed(() => globalVars.userSelectableThemes || {});

const colorChoices = computed(() => [
  { label: t("colors.blue"), value: "var(--blue)" },
  { label: t("colors.red"), value: "var(--red)" },
  { label: t("colors.green"), value: "var(--icon-green)" },
  { label: t("colors.violet"), value: "var(--icon-violet)" },
  { label: t("colors.yellow"), value: "var(--icon-yellow)" },
  { label: t("colors.orange"), value: "var(--icon-orange)" },
]);

const themeOptions = computed(() => {
  const options = Object.entries(availableThemes.value).map(([key, theme]) => ({
    value: key,
    label: String(key) === "default"
      ? t("profileSettings.defaultThemeDescription")
      : `${key} - ${theme.description}`,
  }));
  // Halloween is only offered while it is in season and stored locally (not as a customTheme)
  if (halloweenSeason.value) {
    options.push({
      value: "halloween",
      label: `halloween - ${t("prompts.halloweenTitle")}`,
    });
  }
  return options;
});

const motionPreviewVisible = computed(() => {
  const p = sections.value.preview || {};
  return !!p.popup && (p.video || p.folder);
});

const showThumbnailsForPreviews = computed({
  get: () => {
    const p = sections.value.preview || {};
    return !!(p.image || p.audio || p.video || p.motionVideoPreview || p.office || p.popup || p.folder || p.models);
  },
  set: (enabled) => {
    const next = { ...sections.value, preview: { ...(sections.value.preview || {}) } };
    if (enabled) {
      next.preview.image = true;
    } else {
      next.preview.image = false;
      next.preview.audio = false;
      next.preview.video = false;
      next.preview.motionVideoPreview = false;
      next.preview.office = false;
      next.preview.popup = false;
      next.preview.folder = false;
      next.preview.models = false;
    }
    sections.value = next;
  },
});

const showToolsInSidebar = computed({
  get: () => {
    const v = sections.value.sidebar?.showTools;
    return v === undefined || v === null ? true : !!v;
  },
  set: (val) => {
    const next = { ...sections.value, sidebar: { ...(sections.value.sidebar || {}), showTools: val } };
    sections.value = next;
  },
});

const darkMode = computed({
  get: () => {
    return normalizeDarkMode(sections.value.ui?.darkMode);
  },
  set: (val) => {
    const next = { ...sections.value, ui: { ...(sections.value.ui || {}), darkMode: val } };
    sections.value = next;
    emitSectionChange("ui", "darkMode");
  },
});

const darkModeChoices = computed(() => [
  { value: "auto", label: t("profileSettings.darkModeSystem") },
  { value: "light", label: t("profileSettings.darkModeLight") },
  { value: "dark", label: t("profileSettings.darkModeDark") },
]);

const autoplayMedia = computed({
  get: () => {
    const v = sections.value.fileViewer?.autoplayMedia;
    return v === undefined || v === null ? true : !!v;
  },
  set: (val) => {
    const next = { ...sections.value, fileViewer: { ...(sections.value.fileViewer || {}), autoplayMedia: val } };
    sections.value = next;
  },
});

const themeColorValue = computed(() => {
  // halloween forces orange and we also block the theme buttons to prevent misleading indicator
  if (halloweenActive.value) {
    return "var(--icon-orange)";
  }
  return sections.value.ui?.themeColor || "";
});

const themeColorDisabled = computed(() => fieldDisabled("ui", "themeColor") || halloweenActive.value);

// The presets are variables, everything else was picked freely
const customColorActive = computed(() => isCustomThemeColor(themeColorValue.value));

const customColorValue = computed(() => toHexColor(themeColorValue.value || "var(--blue)"));

const localeValue = computed(() => sections.value.ui?.locale || "");

const selectedTheme = computed({
  get: () => {
    if (halloweenSeason.value && getters.eventTheme() === "halloween") {
      return "halloween";
    }
    return sections.value.ui?.customTheme || "default";
  },
  set: (value) => {
    if (value === "halloween") {
      mutations.enableEventThemes();
      return;
    }
    if (getters.eventTheme() === "halloween") {
      mutations.disableEventThemes();
    }
    const next = { ...sections.value, ui: { ...(sections.value.ui || {}), customTheme: value } };
    sections.value = next;
  },
});

const listingViewMode = computed(() => sections.value.listing?.viewMode || "normal");

const listingGallerySize = computed(() => {
  const size = sections.value.listing?.gallerySize;
  return typeof size === "number" ? size : 3;
});

function syncExtensionFormsFromSections() {
  formHideExt.value = sections.value.listing?.hideFileExt || "";
  formDisablePreviews.value = sections.value.preview?.disablePreviewExt || "";
  formDisabledViewing.value = sections.value.fileViewer?.disableViewingExt || "";
  formDisableOfficeViewing.value = sections.value.fileViewer?.disableOnlyOfficeExt || "";
}

function sectionStartsCollapsed(key) {
  if (props.sectionKey) {
    return props.sectionKey !== key;
  }
  return true;
}

function sectionVisible(key) {
  if (!props.sectionKey) {
    return true;
  }
  return props.sectionKey === key;
}

function enforcedFlag(section, field) {
  if (section === "account" && field.includes(".")) {
    const [head, ...rest] = field.split(".");
    if (head === "permissions") {
      const key = rest.join(".");
      const perms = getObjectProperty(getObjectProperty(props.enforced, "account"), "permissions");
      return !!getObjectProperty(perms, key);
    }
  }
  const sectionEnforced = getObjectProperty(props.enforced, section);
  return !!getObjectProperty(sectionEnforced, field);
}

function configLockedPath(section, field) {
  return `${section}.${field}`;
}

function isConfigLocked(section, field) {
  if (!props.configLockedPaths?.length) {
    return false;
  }
  return props.configLockedPaths.includes(configLockedPath(section, field));
}

function fieldLocked(section, field) {
  if (getters.isAdmin() && !props.respectEnforcedPolicy) {
    return false;
  }
  if (isConfigLocked(section, field)) {
    return true;
  }
  return !props.enforceable && enforcedFlag(section, field);
}

function valueDisabled(section, field) {
  if (props.disabled) {
    return true;
  }
  if (isConfigLocked(section, field)) {
    return true;
  }
  return fieldLocked(section, field);
}

function enforcementDisabled(section, field) {
  if (props.disabled) {
    return true;
  }
  return isEnforcementLocked(section, field);
}

function fieldDisabled(section, field) {
  return valueDisabled(section, field);
}

function configLockTooltip(section, field) {
  if (isConfigLocked(section, field)) {
    return t("settings.lockedFromConfig");
  }
  return "";
}

function isEnforcementLocked(section, field) {
  if (props.enforceable) {
    return false;
  }
  if (isConfigLocked(section, field)) {
    return false;
  }
  if (props.respectEnforcedPolicy && enforcedFlag(section, field)) {
    return true;
  }
  if (getters.isAdmin()) {
    return false;
  }
  return enforcedFlag(section, field);
}

function showEnforcedTooltipIfLocked(event, section, field) {
  if (!fieldDisabled(section, field) || !isEnforcementLocked(section, field)) {
    return;
  }
  showHoverTooltip(t("profileSettings.enforcedByAdmin"), event);
}

function sectionBool(section, field) {
  if (section === "account" && field.includes(".")) {
    const [head, ...rest] = field.split(".");
    if (head === "permissions") {
      const key = rest.join(".");
      const perms = getObjectProperty(getObjectProperty(sections.value, "account"), "permissions");
      const val = getObjectProperty(perms, key);
      if (val === undefined || val === null) {
        return key === "download";
      }
      return !!val;
    }
  }
  const sectionData = getObjectProperty(sections.value, section);
  const val = getObjectProperty(sectionData, field);
  if (val === undefined || val === null) {
    return section === "preview";
  }
  return !!val;
}

function setSectionBool(section, field, value) {
  if (section === "account" && field.includes(".")) {
    const [head, ...rest] = field.split(".");
    if (head === "permissions") {
      const key = rest.join(".");
      const next = {
        ...sections.value,
        account: {
          ...(sections.value.account || {}),
          permissions: {
            ...(sections.value.account?.permissions || {}),
            [key]: value,
          },
        },
      };
      sections.value = next;
      return;
    }
  }
  const sectionSnapshot = getObjectProperty(sections.value, section) || {};
  const updatedSection = setObjectProperty(sectionSnapshot, field, value);
  sections.value = setObjectProperty(sections.value, section, updatedSection);
}

function emitSectionChange(section, field) {
  emit("changed", { section, field });
}

function emitEnforced(section, field, value) {
  emit("enforced-change", { section, field, value });
}

function onThumbnailMasterChange() {
  const previewFields = [
    "image",
    "audio",
    "video",
    "motionVideoPreview",
    "office",
    "popup",
    "folder",
    "models",
  ];
  if (showThumbnailsForPreviews.value) {
    emitSectionChange("preview", "image");
    return;
  }
  for (const field of previewFields) {
    emitSectionChange("preview", field);
  }
}

function setColor(color) {
  const next = { ...sections.value, ui: { ...(sections.value.ui || {}), themeColor: color } };
  sections.value = next;
  emit("theme-color", color);
  emitSectionChange("ui", "themeColor");
}

function onThemeChange(value) {
  if (value === "halloween") {
    return;
  }
  emitSectionChange("ui", "customTheme");
}

function onLocaleChange(locale) {
  const next = { ...sections.value, ui: { ...(sections.value.ui || {}), locale } };
  sections.value = next;
  emit("locale-change", locale);
  emitSectionChange("ui", "locale");
}

function openDefaultViewPref() {
  const viewModeDisabled = fieldDisabled('listing', 'viewMode');
  const gallerySizeDisabled = fieldDisabled('listing', 'gallerySize');
  if (viewModeDisabled && gallerySizeDisabled) return;
  mutations.showPrompt({
    name: "default-view-prefs",
    props: {
      viewMode: listingViewMode.value,
      gallerySize: listingGallerySize.value,
      viewModeDisabled,
      gallerySizeDisabled,
    },
    confirm: ({ viewMode, gallerySize }) => {
      const nextListing = { ...(sections.value.listing || {}) };
      if (!viewModeDisabled) {
        nextListing.viewMode = viewMode;
      }
      if (!gallerySizeDisabled) {
        nextListing.gallerySize = gallerySize;
      }
      sections.value = { ...sections.value, listing: nextListing };
      if (!viewModeDisabled) {
        emitSectionChange("listing", "viewMode");
      }
      if (!gallerySizeDisabled) {
        emitSectionChange("listing", "gallerySize");
      }
    },
  });
}

function hideTooltip() {
  hideInteractiveTooltip();
}

function validateExtensions(value) {
  const normalized = String(value ?? "").trim();
  if (normalized === "" || normalized === "*") {
    return true;
  }
  const parts = normalized.split(/\s+/);
  const extensionRegex = /^\.\w+$/;
  return parts.every((part) => extensionRegex.test(part));
}

function submitDisablePreviewsChange() {
  if (!validateExtensions(formDisablePreviews.value)) {
    notify.showError("Invalid input, does not match requirement.");
    return;
  }
  const next = {
    ...sections.value,
    preview: { ...(sections.value.preview || {}), disablePreviewExt: formDisablePreviews.value },
  };
  sections.value = next;
  emitSectionChange("preview", "disablePreviewExt");
}

function submitDisabledViewingChange() {
  if (!validateExtensions(formDisabledViewing.value)) {
    notify.showError("Invalid input, does not match requirement.");
    return;
  }
  const next = {
    ...sections.value,
    fileViewer: { ...(sections.value.fileViewer || {}), disableViewingExt: formDisabledViewing.value },
  };
  sections.value = next;
  emitSectionChange("fileViewer", "disableViewingExt");
}

function openNewFileTemplateEditor() {
  if (fieldDisabled('listing', 'newFileTemplate')) return;
  const current = getObjectProperty(getObjectProperty(sections.value, 'listing'), 'newFileTemplate') || [];
  mutations.showPrompt({
    name: "new-file-template",
    props: {
      items: [...current],
    },
    confirm: (updated) => {
      const next = {
        ...sections.value,
        listing: { ...(sections.value.listing || {}), newFileTemplate: updated },
      };
      sections.value = next;
      emitSectionChange("listing", "newFileTemplate");
    },
  });
}

function submitHideExtChange() {
  if (!validateExtensions(formHideExt.value)) {
    notify.showError("Invalid input, does not match requirement.");
    return;
  }
  const next = {
    ...sections.value,
    listing: { ...(sections.value.listing || {}), hideFileExt: formHideExt.value },
  };
  sections.value = next;
  emitSectionChange("listing", "hideFileExt");
}

function submitDisableOfficeViewingChange() {
  if (!validateExtensions(formDisableOfficeViewing.value)) {
    notify.showError("Invalid input, does not match requirement.");
    return;
  }
  const next = {
    ...sections.value,
    fileViewer: {
      ...(sections.value.fileViewer || {}),
      disableOnlyOfficeExt: formDisableOfficeViewing.value,
    },
  };
  sections.value = next;
  emitSectionChange("fileViewer", "disableOnlyOfficeExt");
}

watch(() => props.modelValue, () => {
  syncExtensionFormsFromSections();
}, { deep: true });

provide("profilePrefs", {
  get enforceable() {
    return props.enforceable;
  },
  emitEnforced,
  emitSectionChange,
  enforcedFlag,
  enforcementDisabled,
  isConfigLocked,
  isEnforcementLocked,
  sectionBool,
  setSectionBool,
  valueDisabled,
});
expandedSection.value = props.defaultExpandedSection || null;

onMounted(() => {
  syncExtensionFormsFromSections();
});
</script>

<style scoped>
.disable-viewing {
  width: 100%;
}

/* One row in every language: the swatches carry no text and shrink on narrow screens */
.theme-color-group {
  display: flex;
  align-items: center;
  gap: var(--space-3);
  margin: var(--space-4) 0;
}

.color-swatch {
  position: relative;
  box-sizing: border-box;
  display: flex;
  flex: 0 1 var(--control-height);
  align-items: center;
  justify-content: center;
  min-width: 0;
  min-height: 0;
  aspect-ratio: 1;
  padding: 0;
  border: none;
  border-radius: 50%;
  background: var(--swatch);
  /* Same rule as --onPrimary, for the color of this swatch */
  color: oklch(from var(--swatch) clamp(0.2, (0.65 - l) * 1000, 1) 0 0);
  cursor: pointer;
}

.color-swatch i {
  font-size: var(--text-xl);
}

.color-swatch--custom:not(.active) {
  border: var(--borderWidth) solid var(--inputBorder);
  background: var(--background);
  color: var(--textPrimary);
}

.color-swatch.active {
  outline: 2px solid var(--textPrimary);
  outline-offset: 2px;
}

.color-swatch:focus-visible,
.color-swatch:has(input:focus-visible) {
  box-shadow: var(--ring);
}

.color-swatch:disabled,
.color-swatch.disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

/* Covers the swatch, so the picker opens next to it */
.color-swatch input {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  margin: 0;
  padding: 0;
  opacity: 0;
  cursor: pointer;
}

.color-swatch input:disabled {
  cursor: not-allowed;
}
</style>
