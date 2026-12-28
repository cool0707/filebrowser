<template>
  <SettingsAccordion v-model="expandedSection" class="user-profile-preferences">
    <SettingsItem
      v-if="sectionVisible('themeLanguage')"
      aria-label="themeLanguage"
      name="themeLanguage"
      :accordion="!sectionKey"
      :title="$t('profileSettings.themeAndLanguage')"
      :collapsable="!sectionKey"
      :hidden="!!sectionKey"
      :start-collapsed="sectionStartsCollapsed('themeLanguage')"
    >
      <div class="settings-items">
        <ProfileEnforceableField :enforceable="enforceable">
          <h4>{{ $t('profileSettings.darkMode') }}</h4>
          <div
            class="form-flex-group"
            @mouseenter="showEnforcedTooltipIfLocked($event, 'ui', 'darkMode')"
            @mouseleave="hideTooltip"
          >
            <ExpandDropdown
              v-model="darkMode"
              :options="darkModeChoices"
              :aria-label="$t('profileSettings.darkMode')"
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
          <h4>{{ $t("settings.themeColor") }}</h4>
          <div
            class="theme-color-group"
            @mouseenter="showEnforcedTooltipIfLocked($event, 'ui', 'themeColor')"
            @mouseleave="hideTooltip"
          >
            <ButtonGroup
              :buttons="colorChoices"
              @button-clicked="setColor"
              :initialActive="themeColorValue"
              :is-disabled="fieldDisabled('ui', 'themeColor') || halloweenActive"
            />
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
          v-if="themeOptions.length > 0"
          :enforceable="enforceable"
        >
          <h4>{{ $t("profileSettings.customTheme") }}</h4>
          <div
            class="form-flex-group"
            @mouseenter="showEnforcedTooltipIfLocked($event, 'ui', 'customTheme')"
            @mouseleave="hideTooltip"
          >
            <ExpandDropdown
              v-model="selectedTheme"
              :options="themeOptions"
              :aria-label="$t('general.theme')"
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
          <h4>{{ $t("general.language") }}</h4>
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
          :name="$t('profileSettings.setDateFormat')"
        />
        <ProfilePreferenceToggle
          field="promptRightCloseButton"
          section="listing"
          :name="$t('profileSettings.promptRightCloseButton')"
        />
      </div>
    </SettingsItem>

    <SettingsItem
      v-if="sectionVisible('listingOptions')"
      aria-label="listingOptions"
      name="listingOptions"
      :accordion="!sectionKey"
      :title="$t('settings.listingOptions')"
      :collapsable="!sectionKey"
      :hidden="!!sectionKey"
      :start-collapsed="sectionStartsCollapsed('listingOptions')"
    >
      <div class="settings-items">
        <h3 class="settings-subtitle">{{ $t("settings.groupDisplay") }}</h3>
        <ProfileEnforceableField
          :enforceable="enforceable"
          :stacked="false"
        >
          <div class="settings-items">
            <SettingsButton
              value-row
              :name="$t('profileSettings.defaultViewMode')"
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
          field="showHidden"
          section="listing"
          :name="$t('profileSettings.showHiddenFiles')"
        />
        <ProfilePreferenceToggle
          field="showTypeColumn"
          section="listing"
          :name="$t('profileSettings.showTypeColumn')"
        />
        <ProfilePreferenceToggle
          field="showCreationDateColumn"
          section="listing"
          :name="$t('profileSettings.showCreationDateColumn')"
        />
        <ProfileEnforceableField :enforceable="enforceable">
          <h4>{{ $t("profileSettings.hideFileExt") }}</h4>
          <div
            class="form-flex-group"
            @mouseenter="showEnforcedTooltipIfLocked($event, 'listing', 'hideFileExt')"
            @mouseleave="hideTooltip"
          >
            <input
              class="input form-form flat-right disable-viewing"
              :class="{ 'form-invalid': !validateExtensions(formHideExt) }"
              type="text"
              :placeholder="$t('profileSettings.disableFileExtensions')"
              v-model="formHideExt"
              :disabled="fieldDisabled('listing', 'hideFileExt')"
            />
            <button
              type="button"
              class="button form-button flat-left"
              :disabled="fieldDisabled('listing', 'hideFileExt')"
              @click="submitHideExtChange"
            >
              {{ $t("general.save") }}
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
        <h3 class="settings-subtitle">{{ $t("settings.groupActions") }}</h3>
        <ProfilePreferenceToggle
          field="singleClick"
          section="listing"
          :name="$t('profileSettings.singleClick')"
        />
        <ProfilePreferenceToggle
          field="quickDownload"
          section="listing"
          :name="$t('profileSettings.showQuickDownload')"
        />
        <ProfilePreferenceToggle
          field="showCopyPath"
          section="listing"
          :name="$t('profileSettings.showCopyPath')"
        />
        <ProfilePreferenceToggle
          field="showSelectMultiple"
          section="listing"
          :name="$t('profileSettings.showSelectMultiple')"
        />
        <ProfilePreferenceToggle
          field="deleteWithoutConfirming"
          section="listing"
          :name="$t('profileSettings.deleteWithoutConfirming')"
        />
        <ProfilePreferenceToggle
          field="deleteAfterArchive"
          section="listing"
          :name="$t('profileSettings.deleteAfterArchive')"
        />
        <ProfileEnforceableField
          :enforceable="enforceable"
          :stacked="false"
        >
          <div class="settings-items">
            <SettingsButton
              value-row
              :name="$t('prompts.newFileTemplate')"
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
      :title="$t('profileSettings.thumbnailOptions')"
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
          :name="$t('profileSettings.showThumbnails')"
        />
        <template v-if="!showThumbnailMaster || showThumbnailsForPreviews">
          <ProfilePreferenceToggle
            field="image"
            section="preview"
            :name="$t('general.images')"
          />
          <ProfilePreferenceToggle
            field="video"
            section="preview"
            :name="$t('general.videos')"
          />
          <ProfilePreferenceToggle
            field="audio"
            section="preview"
            :name="$t('general.audio')"
          />
          <ProfilePreferenceToggle
            field="office"
            section="preview"
            :name="$t('general.office')"
          />
          <ProfilePreferenceToggle
            field="folder"
            section="preview"
            :name="$t('general.folders')"
          />
          <ProfilePreferenceToggle
            field="models"
            section="preview"
            :name="$t('general.models')"
          />
          <ProfilePreferenceToggle
            field="popup"
            section="preview"
            :name="$t('profileSettings.popupPreview')"
          />
          <ProfilePreferenceToggle
            v-if="motionPreviewVisible"
            field="motionVideoPreview"
            section="preview"
            :name="$t('profileSettings.previewMotion')"
          />
        </template>
        <template v-if="(!showThumbnailMaster || showThumbnailsForPreviews)">
          <ProfileEnforceableField :enforceable="enforceable">
            <h4>{{ $t("profileSettings.disableThumbnailPreviews") }}</h4>
            <div
              class="form-flex-group"
              @mouseenter="showEnforcedTooltipIfLocked($event, 'preview', 'disablePreviewExt')"
              @mouseleave="hideTooltip"
            >
              <input
                class="input form-form flat-right disable-viewing"
                :class="{ 'form-invalid': !validateExtensions(formDisablePreviews) }"
                type="text"
                :placeholder="$t('profileSettings.disableFileExtensions')"
                v-model="formDisablePreviews"
                :disabled="fieldDisabled('preview', 'disablePreviewExt')"
              />
              <button
                type="button"
                class="button form-button flat-left"
                :disabled="fieldDisabled('preview', 'disablePreviewExt')"
                @click="submitDisablePreviewsChange"
              >
                {{ $t("general.save") }}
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
      :title="$t('profileSettings.sidebarOptions')"
      :collapsable="!sectionKey"
      :hidden="!!sectionKey"
      :start-collapsed="sectionStartsCollapsed('sidebarOptions')"
    >
      <div class="settings-items">
        <ProfilePreferenceToggle
          field="disableQuickToggles"
          section="sidebar"
          :name="$t('profileSettings.disableQuickToggles')"
        />
        <ProfilePreferenceToggle
          field="disableHideOnPreview"
          section="sidebar"
          :name="$t('profileSettings.disableHideSidebar')"
        />
        <ProfilePreferenceToggle
          field="hideFileActions"
          section="sidebar"
          :name="$t('profileSettings.hideSidebarFileActions')"
        />
        <ProfilePreferenceToggle
          field="sticky"
          section="sidebar"
          :name="$t('profileSettings.stickySidebar')"
        />
        <ProfilePreferenceToggle
          field="hideFiles"
          section="sidebar"
          :name="$t('profileSettings.hideFilesInTree')"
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
          :name="$t('profileSettings.showToolsInSidebar')"
        />
        <ProfilePreferenceToggle
          field="disableOptions"
          section="search"
          :name="$t('profileSettings.disableSearchOptions')"
        />
      </div>
    </SettingsItem>

    <SettingsItem
      v-if="sectionVisible('fileViewerOptions')"
      aria-label="fileViewerOptions"
      name="fileViewerOptions"
      :accordion="!sectionKey"
      :title="$t('profileSettings.fileViewerOptions')"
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
          :name="$t('profileSettings.autoplayMedia')"
        />
        <ProfilePreferenceToggle
          v-for="viewer in preferEditorViewers"
          :key="viewer.field"
          :field="viewer.field"
          section="fileViewer"
          :name="$t('profileSettings.preferEditor', { filetype: viewer.filetype })"
        />
        <ProfileEnforceableField :enforceable="enforceable">
          <h4>{{ $t("profileSettings.disableViewingFiles") }}</h4>
          <div
            class="form-flex-group"
            @mouseenter="showEnforcedTooltipIfLocked($event, 'fileViewer', 'disableViewingExt')"
            @mouseleave="hideTooltip"
          >
            <input
              class="input form-form flat-right disable-viewing"
              :class="{ 'form-invalid': !validateExtensions(formDisabledViewing) }"
              type="text"
              :placeholder="$t('profileSettings.disableFileExtensions')"
              v-model="formDisabledViewing"
              :disabled="fieldDisabled('fileViewer', 'disableViewingExt')"
            />
            <button
              type="button"
              class="button form-button flat-left"
              :disabled="fieldDisabled('fileViewer', 'disableViewingExt')"
              @click="submitDisabledViewingChange"
            >
              {{ $t("general.save") }}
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
            <h4>{{ $t("profileSettings.disableOfficeEditor") }}</h4>
            <div
              class="form-flex-group"
              @mouseenter="showEnforcedTooltipIfLocked($event, 'fileViewer', 'disableOnlyOfficeExt')"
              @mouseleave="hideTooltip"
            >
              <input
                class="input form-form flat-right"
                :class="{ 'form-invalid': !validateExtensions(formDisableOfficeViewing) }"
                type="text"
                :placeholder="$t('profileSettings.disableFileExtensions')"
                v-model="formDisableOfficeViewing"
                :disabled="fieldDisabled('fileViewer', 'disableOnlyOfficeExt')"
              />
              <button
                type="button"
                class="button form-button flat-left"
                :disabled="fieldDisabled('fileViewer', 'disableOnlyOfficeExt')"
                @click="submitDisableOfficeViewingChange"
              >
                {{ $t("general.save") }}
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
            :name="$t('profileSettings.debugOfficeEditor')"
          />
        </template>
      </div>
    </SettingsItem>
  </SettingsAccordion>
</template>

<script>
import { notify } from "@/notify/index.ts";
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
import ButtonGroup from "@/components/ButtonGroup.vue";
import SettingsButton from "@/components/settings/SettingsButton.vue";

export default {
  name: "UserProfilePreferences",
  components: {
    ToggleSwitch,
    SettingsItem,
    SettingsAccordion,
    Languages,
    ExpandDropdown,
    ButtonGroup,
    ProfilePreferenceToggle,
    ProfileEnforceSwitch,
    ProfileEnforceableField,
    SettingsButton,
  },
  provide() {
    return { profilePrefs: this };
  },
  props: {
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
  },
  emits: {
    "update:modelValue": (sections) => typeof sections === "object" && sections !== null,
    changed: (change) => typeof change?.section === "string",
    "enforced-change": (change) => typeof change?.section === "string",
    "theme-color": (color) => typeof color === "string",
    "locale-change": (locale) => typeof locale === "string",
  },
  data() {
    return {
      expandedSection: null,
      formDisablePreviews: "",
      formDisabledViewing: "",
      formDisableOfficeViewing: "",
      formHideExt: "",
      // one toggle per rich-text viewer; to cover another viewer add its field here
      preferEditorViewers: [
        { field: "preferEditorForMarkdown", filetype: "Markdown" },
        { field: "preferEditorForHtml", filetype: "HTML" },
      ],
    };
  },
  computed: {
    sections: {
      get() {
        return this.modelValue;
      },
      set(val) {
        this.$emit("update:modelValue", val);
      },
    },
    halloweenSeason() {
      return getters.eventThemeAvailable() === "halloween";
    },
    halloweenActive() {
      return getters.eventTheme() === "halloween";
    },
    onlyOfficeAvailable() {
      return globalVars.onlyOfficeUrl !== "";
    },
    availableThemes() {
      return globalVars.userSelectableThemes || {};
    },
    colorChoices() {
      return [
        { label: this.$t("colors.blue"), value: "var(--blue)" },
        { label: this.$t("colors.red"), value: "var(--red)" },
        { label: this.$t("colors.green"), value: "var(--icon-green)" },
        { label: this.$t("colors.violet"), value: "var(--icon-violet)" },
        { label: this.$t("colors.yellow"), value: "var(--icon-yellow)" },
        { label: this.$t("colors.orange"), value: "var(--icon-orange)" },
      ];
    },
    themeOptions() {
      const options = Object.entries(this.availableThemes).map(([key, theme]) => ({
        value: key,
        label: String(key) === "default"
          ? this.$t("profileSettings.defaultThemeDescription")
          : `${key} - ${theme.description}`,
      }));
      // Halloween is only offered while it is in season and stored locally (not as a customTheme)
      if (this.halloweenSeason) {
        options.push({
          value: "halloween",
          label: `halloween - ${this.$t("prompts.halloweenTitle")}`,
        });
      }
      return options;
    },
    motionPreviewVisible() {
      const p = this.sections.preview || {};
      return !!p.popup && (p.video || p.folder);
    },
    showThumbnailsForPreviews: {
      get() {
        const p = this.sections.preview || {};
        return !!(p.image || p.audio || p.video || p.motionVideoPreview || p.office || p.popup || p.folder || p.models);
      },
      set(enabled) {
        const next = { ...this.sections, preview: { ...(this.sections.preview || {}) } };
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
        this.sections = next;
      },
    },
    showToolsInSidebar: {
      get() {
        const v = this.sections.sidebar?.showTools;
        return v === undefined || v === null ? true : !!v;
      },
      set(val) {
        const next = { ...this.sections, sidebar: { ...(this.sections.sidebar || {}), showTools: val } };
        this.sections = next;
      },
    },
    darkMode: {
      get() {
        return normalizeDarkMode(this.sections.ui?.darkMode);
      },
      set(val) {
        const next = { ...this.sections, ui: { ...(this.sections.ui || {}), darkMode: val } };
        this.sections = next;
        this.emitSectionChange("ui", "darkMode");
      },
    },
    darkModeChoices() {
      return [
        { value: "auto", label: this.$t("profileSettings.darkModeSystem") },
        { value: "light", label: this.$t("profileSettings.darkModeLight") },
        { value: "dark", label: this.$t("profileSettings.darkModeDark") },
      ];
    },
    autoplayMedia: {
      get() {
        const v = this.sections.fileViewer?.autoplayMedia;
        return v === undefined || v === null ? true : !!v;
      },
      set(val) {
        const next = { ...this.sections, fileViewer: { ...(this.sections.fileViewer || {}), autoplayMedia: val } };
        this.sections = next;
      },
    },
    themeColorValue() {
      // halloween forces orange and we also block the theme buttons to prevent misleading indicator
      if (this.halloweenActive) {
        return "var(--icon-orange)";
      }
      return this.sections.ui?.themeColor || "";
    },
    localeValue() {
      return this.sections.ui?.locale || "";
    },
    selectedTheme: {
      get() {
        if (this.halloweenSeason && getters.eventTheme() === "halloween") {
          return "halloween";
        }
        return this.sections.ui?.customTheme || "default";
      },
      set(value) {
        if (value === "halloween") {
          mutations.enableEventThemes();
          return;
        }
        if (getters.eventTheme() === "halloween") {
          mutations.disableEventThemes();
        }
        const next = { ...this.sections, ui: { ...(this.sections.ui || {}), customTheme: value } };
        this.sections = next;
      },
    },
    listingViewMode() {
      return this.sections.listing?.viewMode || "normal";
    },
    listingGallerySize() {
      const size = this.sections.listing?.gallerySize;
      return typeof size === "number" ? size : 3;
    },
  },
  watch: {
    modelValue: {
      deep: true,
      handler() {
        this.syncExtensionFormsFromSections();
      },
    },
  },
  created() {
    this.expandedSection = this.defaultExpandedSection || null;
  },
  mounted() {
    this.syncExtensionFormsFromSections();
  },
  methods: {
    syncExtensionFormsFromSections() {
      this.formHideExt = this.sections.listing?.hideFileExt || "";
      this.formDisablePreviews = this.sections.preview?.disablePreviewExt || "";
      this.formDisabledViewing = this.sections.fileViewer?.disableViewingExt || "";
      this.formDisableOfficeViewing = this.sections.fileViewer?.disableOnlyOfficeExt || "";
    },
    sectionStartsCollapsed(key) {
      if (this.sectionKey) {
        return this.sectionKey !== key;
      }
      return true;
    },
    sectionVisible(key) {
      if (!this.sectionKey) {
        return true;
      }
      return this.sectionKey === key;
    },
    enforcedFlag(section, field) {
      if (section === "account" && field.includes(".")) {
        const [head, ...rest] = field.split(".");
        if (head === "permissions") {
          const key = rest.join(".");
          const perms = getObjectProperty(getObjectProperty(this.enforced, "account"), "permissions");
          return !!getObjectProperty(perms, key);
        }
      }
      const sectionEnforced = getObjectProperty(this.enforced, section);
      return !!getObjectProperty(sectionEnforced, field);
    },
    configLockedPath(section, field) {
      return `${section}.${field}`;
    },
    isConfigLocked(section, field) {
      if (!this.configLockedPaths?.length) {
        return false;
      }
      return this.configLockedPaths.includes(this.configLockedPath(section, field));
    },
    fieldLocked(section, field) {
      if (getters.isAdmin() && !this.respectEnforcedPolicy) {
        return false;
      }
      if (this.isConfigLocked(section, field)) {
        return true;
      }
      return !this.enforceable && this.enforcedFlag(section, field);
    },
    valueDisabled(section, field) {
      if (this.disabled) {
        return true;
      }
      if (this.isConfigLocked(section, field)) {
        return true;
      }
      return this.fieldLocked(section, field);
    },
    enforcementDisabled(section, field) {
      if (this.disabled) {
        return true;
      }
      return this.isEnforcementLocked(section, field);
    },
    fieldDisabled(section, field) {
      return this.valueDisabled(section, field);
    },
    configLockTooltip(section, field) {
      if (this.isConfigLocked(section, field)) {
        return this.$t("settings.lockedFromConfig");
      }
      return "";
    },
    isEnforcementLocked(section, field) {
      if (this.enforceable) {
        return false;
      }
      if (this.isConfigLocked(section, field)) {
        return false;
      }
      if (this.respectEnforcedPolicy && this.enforcedFlag(section, field)) {
        return true;
      }
      if (getters.isAdmin()) {
        return false;
      }
      return this.enforcedFlag(section, field);
    },
    showEnforcedTooltipIfLocked(event, section, field) {
      if (!this.fieldDisabled(section, field) || !this.isEnforcementLocked(section, field)) {
        return;
      }
      showHoverTooltip(this.$t("profileSettings.enforcedByAdmin"), event);
    },
    sectionBool(section, field) {
      if (section === "account" && field.includes(".")) {
        const [head, ...rest] = field.split(".");
        if (head === "permissions") {
          const key = rest.join(".");
          const perms = getObjectProperty(getObjectProperty(this.sections, "account"), "permissions");
          const val = getObjectProperty(perms, key);
          if (val === undefined || val === null) {
            return key === "download";
          }
          return !!val;
        }
      }
      const sectionData = getObjectProperty(this.sections, section);
      const val = getObjectProperty(sectionData, field);
      if (val === undefined || val === null) {
        return section === "preview";
      }
      return !!val;
    },
    setSectionBool(section, field, value) {
      if (section === "account" && field.includes(".")) {
        const [head, ...rest] = field.split(".");
        if (head === "permissions") {
          const key = rest.join(".");
          const next = {
            ...this.sections,
            account: {
              ...(this.sections.account || {}),
              permissions: {
                ...(this.sections.account?.permissions || {}),
                [key]: value,
              },
            },
          };
          this.sections = next;
          return;
        }
      }
      const sectionSnapshot = getObjectProperty(this.sections, section) || {};
      const updatedSection = setObjectProperty(sectionSnapshot, field, value);
      this.sections = setObjectProperty(this.sections, section, updatedSection);
    },
    emitSectionChange(section, field) {
      this.$emit("changed", { section, field });
    },
    emitEnforced(section, field, value) {
      this.$emit("enforced-change", { section, field, value });
    },
    onThumbnailMasterChange() {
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
      if (this.showThumbnailsForPreviews) {
        this.emitSectionChange("preview", "image");
        return;
      }
      for (const field of previewFields) {
        this.emitSectionChange("preview", field);
      }
    },
    setColor(color) {
      const next = { ...this.sections, ui: { ...(this.sections.ui || {}), themeColor: color } };
      this.sections = next;
      this.$emit("theme-color", color);
      this.emitSectionChange("ui", "themeColor");
    },
    onThemeChange(value) {
      if (value === "halloween") {
        return;
      }
      this.emitSectionChange("ui", "customTheme");
    },
    onLocaleChange(locale) {
      const next = { ...this.sections, ui: { ...(this.sections.ui || {}), locale } };
      this.sections = next;
      this.$emit("locale-change", locale);
      this.emitSectionChange("ui", "locale");
    },
    openDefaultViewPref() {
      const viewModeDisabled = this.fieldDisabled('listing', 'viewMode');
      const gallerySizeDisabled = this.fieldDisabled('listing', 'gallerySize');
      if (viewModeDisabled && gallerySizeDisabled) return;
      mutations.showPrompt({
        name: "default-view-prefs",
        props: {
          viewMode: this.listingViewMode,
          gallerySize: this.listingGallerySize,
          viewModeDisabled,
          gallerySizeDisabled,
        },
        confirm: ({ viewMode, gallerySize }) => {
          const nextListing = { ...(this.sections.listing || {}) };
          if (!viewModeDisabled) {
            nextListing.viewMode = viewMode;
          }
          if (!gallerySizeDisabled) {
            nextListing.gallerySize = gallerySize;
          }
          this.sections = { ...this.sections, listing: nextListing };
          if (!viewModeDisabled) {
            this.emitSectionChange("listing", "viewMode");
          }
          if (!gallerySizeDisabled) {
            this.emitSectionChange("listing", "gallerySize");
          }
        },
      });
    },
    hideTooltip() {
      hideInteractiveTooltip();
    },
    validateExtensions(value) {
      const normalized = String(value ?? "").trim();
      if (normalized === "" || normalized === "*") {
        return true;
      }
      const parts = normalized.split(/\s+/);
      const extensionRegex = /^\.\w+$/;
      return parts.every((part) => extensionRegex.test(part));
    },
    submitDisablePreviewsChange() {
      if (!this.validateExtensions(this.formDisablePreviews)) {
        notify.showError("Invalid input, does not match requirement.");
        return;
      }
      const next = {
        ...this.sections,
        preview: { ...(this.sections.preview || {}), disablePreviewExt: this.formDisablePreviews },
      };
      this.sections = next;
      this.emitSectionChange("preview", "disablePreviewExt");
    },
    submitDisabledViewingChange() {
      if (!this.validateExtensions(this.formDisabledViewing)) {
        notify.showError("Invalid input, does not match requirement.");
        return;
      }
      const next = {
        ...this.sections,
        fileViewer: { ...(this.sections.fileViewer || {}), disableViewingExt: this.formDisabledViewing },
      };
      this.sections = next;
      this.emitSectionChange("fileViewer", "disableViewingExt");
    },
    openNewFileTemplateEditor() {
      if (this.fieldDisabled('listing', 'newFileTemplate')) return;
      const current = getObjectProperty(getObjectProperty(this.sections, 'listing'), 'newFileTemplate') || [];
      mutations.showPrompt({
        name: "new-file-template",
        props: {
          items: [...current],
        },
        confirm: (updated) => {
          const next = {
            ...this.sections,
            listing: { ...(this.sections.listing || {}), newFileTemplate: updated },
          };
          this.sections = next;
          this.emitSectionChange("listing", "newFileTemplate");
        },
      });
    },
    submitHideExtChange() {
      if (!this.validateExtensions(this.formHideExt)) {
        notify.showError("Invalid input, does not match requirement.");
        return;
      }
      const next = {
        ...this.sections,
        listing: { ...(this.sections.listing || {}), hideFileExt: this.formHideExt },
      };
      this.sections = next;
      this.emitSectionChange("listing", "hideFileExt");
    },
    submitDisableOfficeViewingChange() {
      if (!this.validateExtensions(this.formDisableOfficeViewing)) {
        notify.showError("Invalid input, does not match requirement.");
        return;
      }
      const next = {
        ...this.sections,
        fileViewer: {
          ...(this.sections.fileViewer || {}),
          disableOnlyOfficeExt: this.formDisableOfficeViewing,
        },
      };
      this.sections = next;
      this.emitSectionChange("fileViewer", "disableOnlyOfficeExt");
    },
  },
};
</script>

<style scoped>
.disable-viewing {
  width: 100%;
}

.theme-color-group :deep(.button-group) {
  margin-left: 0;
  margin-right: 0;
}
</style>
