<template>
  <div class="card-content">
    <!-- Warning banner for missing path when editing a share -->
    <div v-if="!pathExists && isEditMode && !isEditingPath" class="warning-banner">
      <i class="material-symbols">warning</i>
      <span>{{ t("messages.pathNotFoundMessage") }}</span>
      <button
        type="button"
        class="button button--outline"
        @click="startPathReassignment"
      >
        {{ t("messages.reassignPath") }}
      </button>
    </div>

    <div v-if="isEditingPath">
      <FileList @update:selected="updateTempPath" :browse-source="displaySource"></FileList>
      <DialogActions @cancel="cancelPathChange" :confirm-label="t('general.ok')" @confirm="confirmPathChange" />
    </div>

    <div v-else>
      <div v-if="isFiles" aria-label="share-path" class="path-text"> {{ t('general.path', { suffix: ':' }) }} {{
        displayPath }}</div>
      <div v-else>
        <a :href="link.sourceURL" class="button button--outline button--block">
          {{ t('buttons.goToSource') }}
        </a>
      </div>
      <p> {{ t('share.notice') }} </p>
      <p v-if="sourceReadOnly" class="read-only-notice">{{ t('share.readOnlySourceNotice') }}</p>

      <div class="settings-items">
        <ActivityViewerButton
          v-if="!isEditingPath"
          :href="activityViewerHref"
        />
      </div>
      <div v-if="listing">
        <SettingsTable
          :columns="sharePromptTableColumns"
          :items="links"
          item-key="hash"
          :aria-label="shareManagementLabel()"
          :loading="linksLoading"
        >
          <template #cell-expire="{ row }">
            <template v-if="row.expire !== 0">{{ humanTime(row.expire) }}</template>
            <template v-else>{{ t("general.permanent") }}</template>
          </template>
          <template #cell-editShare="{ row }">
            <button
              type="button"
              class="action"
              @click="editLink(row)"
              :aria-label="t('general.edit')"
              :title="t('general.edit')"
            >
              <i class="material-symbols">edit</i>
            </button>
          </template>
          <template #cell-copyShare="{ row }">
            <button
              type="button"
              class="action"
              @click.stop="copyToClipboard(row.shareURL)"
              :aria-label="t('buttons.copyToClipboard')"
              :title="t('buttons.copyToClipboard')"
            >
              <i class="material-symbols">content_paste</i>
            </button>
          </template>
          <template #cell-downloadShare="{ row }">
            <button
              type="button"
              :disabled="row.shareType === 'upload'"
              class="action"
              v-if="row.downloadURL"
              @click.stop="copyToClipboard(row.downloadURL)"
              :aria-label="t('buttons.copyDownloadLinkToClipboard')"
              :title="t('buttons.copyDownloadLinkToClipboard')"
            >
              <i class="material-symbols">content_paste_go</i>
            </button>
          </template>
          <template #cell-deleteShare="{ row }">
            <button
              type="button"
              class="action"
              @click="deleteLink($event, row)"
              :aria-label="t('general.delete')"
              :title="t('general.delete')"
            >
              <i class="material-symbols">delete</i>
            </button>
          </template>
        </SettingsTable>
      </div>
      <div v-else>
        <p>
          {{ t("files.duration") }}
          <HelpTooltipIcon :text="t('share.shareDurationDescription')" />
        </p>
        <div class="form-flex-group">
          <input class="form-grow input flat-right" v-focus type="number" max="2147483647" min="0"
            @keyup.enter="submit" v-model.trim="time" />
          <ExpandDropdown
            v-model="unit"
            class="flat-left form-compact form-dropdown"
            :options="timeUnitOptions"
            :aria-label="timeUnitLabel()"
          />
        </div>
        <p>
          {{ t("prompts.optionalPassword") }}
          <HelpTooltipIcon :text="t('share.passwordDescription')" />
        </p>
        <div v-if="hasExistingPassword && !isChangingPassword" class="password-change-section">
          <button
            type="button"
            class="button button--outline"
            @click="isChangingPassword = true; showPassword = false" style="width: 100%;"
          >
            <i class="material-symbols">lock_reset</i>
            {{ t("general.change") }}
          </button>
        </div>
        <div v-else class="form-flex-group">
          <input
            class="input form-grow flat-right"
            :type="showPassword ? 'text' : 'password'"
            autocomplete="new-password"
            v-model.trim="password"
          />
          <button
            type="button"
            class="button button--outline form-button flat-left"
            @click="showPassword = !showPassword"
            :aria-label="showPassword ? t('general.hide') : t('general.show')"
            :title="showPassword ? t('general.hide') : t('general.show')"
            :aria-pressed="showPassword"
          >
            <i class="material-symbols">{{ showPassword ? 'visibility_off' : 'visibility' }}</i>
          </button>
        </div>
        <ShareOptionsForm
          v-model="shareForm"
          :advanced-expanded="!!(link?.customHash || editingLink?.customHash)"
          :enforced="shareEnforced"
          :read-only-source="sourceReadOnly"
          :show-quota-usage="showShareQuotaUsage"
          :quota-used-bytes="quotaUsedBytes"
          :quota-reserved-bytes="quotaReservedBytes"
          @customize-sidebar-links="openSidebarLinksCustomization"
          @pick-banner="openBannerPicker"
          @pick-favicon="openFaviconPicker"
        >
          <template #advanced-start>
            <div class="custom-hash-field">
              <p>
                {{ t("share.customHash") }}
                <HelpTooltipIcon :text="t('share.customHashDescription')" />
              </p>
              <div v-if="customHash && canSetCustomHash" class="warning-banner custom-hash-warning">
                <i class="material-symbols">warning</i>
                <span>{{ t('share.customHashWarning') }}</span>
              </div>
              <input class="input" :class="{ 'form-invalid': canSetCustomHash && customHash && !customHashValid }" type="text"
                autocomplete="off" maxlength="512" aria-label="Custom-Share-URL" :disabled="!canSetCustomHash"
                :placeholder="t('share.customHashPlaceholder')" v-model.trim="customHash" />
              <p v-if="canSetCustomHash && customHash && !customHashValid" class="read-only-notice">{{ t('share.customHashInvalid') }}</p>
            </div>
          </template>
        </ShareOptionsForm>
      </div>
    </div>
  </div>

  <DialogActions
    v-if="!isEditingPath"
    no-cancel
    :confirm-label="listing ? t('general.new') : t('general.share')"
    :confirm-aria-label="listing ? t('general.new') : 'Share-Confirm'"
    @confirm="listing ? switchListing() : submit()"
  />
</template>
<script setup vapor>
import { computed, nextTick, onBeforeMount, onBeforeUnmount, onMounted, ref, watch } from "vue";
import { useRoute } from "vue-router";
import { useI18n } from "@/i18n/index.ts";
import { notify } from "@/notify/index.ts";
import { state, getters, mutations } from "@/store/index.ts";
import { shareApi } from "@/api/index.js";
import { copyToClipboard as copyToClipboardUtil } from "@/utils/clipboard.js";
import { fromNowSeconds } from "@/utils/moment.ts";
import HelpTooltipIcon from "@/components/HelpTooltipIcon.vue";
import SettingsTable from "@/components/settings/Table.vue";
import ActivityViewerButton from "@/components/settings/ActivityViewerButton.vue";
import ShareOptionsForm from "@/components/share/ShareOptionsForm.vue";
import { activityViewerPresets } from "@/utils/activityViewerLink.js";
import FileList from "../files/FileList.vue";
import { eventBus } from "@/store/eventBus.ts";
import {
  bytesFromCustomAmount,
  customAmountFromBytes,
} from "@/utils/quotaUnits.js";
import { applyShareDefaultsToForm } from "@/utils/shareDefaultsForm.js";
import ExpandDropdown from "@/components/settings/ExpandDropdown.vue";
import DialogActions from "@/components/DialogActions.vue";

const props = defineProps({
  promptId: {
    type: [String, Number],
    default: null,
  },
  editing: {
    type: Boolean,
    default: false,
  },
  link: {
    type: Object,
    default: () => ({}),
  },
  item: {
    type: Object,
    default: () => ({
      path: "",
      source: "",
      isDir: false,
      type: "",
    }),
  },
});

const { t } = useI18n();
const route = useRoute();

const time = ref("");
const unit = ref("hours");
/** @type {Share[]} */
const links = ref([]);
const password = ref("");
const customHash = ref("");
const originalCustomHash = ref("");
const pendingRefresh = ref(false);
const listing = ref(true);
const allowModify = ref(false);
const disableDownload = ref(false);
const allowDelete = ref(false);
const allowCreate = ref(false);
const allowReplacements = ref(false);
const downloadsLimit = ref("");
const perUserDownloadLimit = ref(false);
const shareTheme = ref("default");
const disableAnonymous = ref(false);
const maxBandwidth = ref("");
const disableFileViewer = ref(false);
const disableThumbnails = ref(false);
const showHidden = ref(false);
const hideFileExt = ref("");
const enableAllowedUsernames = ref(false);
const allowedUsernames = ref("");
const keepAfterExpiration = ref(false);
const themeColor = ref("");
const banner = ref("");
const title = ref("");
const description = ref("");
const favicon = ref("");
const quickDownload = ref(false);
const disableNavButtons = ref(false);
const disableShareCard = ref(false);
const disableSidebar = ref(false);
const enforceDarkLightMode = ref("default");
const viewMode = ref("normal");
const enableOnlyOffice = ref(false);
const shareType = ref("normal");
const disableLoginOption = ref(false);
const sidebarLinks = ref([]);
const quotaEnabled = ref(false);
const quotaCustomAmount = ref(10);
const quotaCustomUnit = ref("gb");
const quotaUsedBytes = ref(0);
const quotaReservedBytes = ref(0);
/** @type {Share | null} */
const editingLink = ref(null);
const isEditingPath = ref(false);
const isReassigningPath = ref(false);
const tempPath = ref("");
const tempSource = ref("");
const savedPath = ref(null);
const pathExists = ref(true);
const isChangingPassword = ref(false);
const showPassword = ref(false);
/** Set while a pathPicker for banner/favicon is open; cleared on select/cancel. */
const pendingBannerFaviconContextId = ref(null);
const filePickerField = ref(null); // 'banner' or 'favicon'
/** True while fetching existing shares for the path (create flow); table uses its placeholder spinner. */
const linksLoading = ref(true);

const quotaLimitBytes = computed(() => {
  if (!quotaEnabled.value) return 0;
  return bytesFromCustomAmount(quotaCustomAmount.value, quotaCustomUnit.value);
});

const shareEnforced = computed(() => state.shareDefaultsPolicy?.enforced || {});
const showShareQuotaUsage = computed(() => (isEditMode.value || !!editingLink.value) && quotaLimitBytes.value > 0);

const shareForm = computed({
  get: () => {
    return {
      shareType: shareType.value,
      allowModify: allowModify.value,
      allowCreate: allowCreate.value,
      allowDelete: allowDelete.value,
      allowReplacements: allowReplacements.value,
      shareTheme: shareTheme.value,
      viewMode: viewMode.value,
      disableDownload: disableDownload.value,
      disableFileViewer: disableFileViewer.value,
      quickDownload: quickDownload.value,
      disableAnonymous: disableAnonymous.value,
      enableAllowedUsernames: enableAllowedUsernames.value,
      allowedUsernames: allowedUsernames.value,
      enableOnlyOffice: enableOnlyOffice.value,
      enforceDarkLightMode: enforceDarkLightMode.value,
      keepAfterExpiration: keepAfterExpiration.value,
      disableThumbnails: disableThumbnails.value,
      showHidden: showHidden.value,
      hideFileExt: hideFileExt.value,
      hideNavButtons: disableNavButtons.value,
      disableShareCard: disableShareCard.value,
      disableSidebar: disableSidebar.value,
      perUserDownloadLimit: perUserDownloadLimit.value,
      disableLoginOption: disableLoginOption.value,
      downloadsLimit: downloadsLimit.value,
      maxBandwidth: maxBandwidth.value,
      quotaEnabled: quotaEnabled.value,
      quotaCustomAmount: quotaCustomAmount.value,
      quotaCustomUnit: quotaCustomUnit.value,
      themeColor: themeColor.value,
      title: title.value,
      description: description.value,
      banner: banner.value,
      favicon: favicon.value,
      sidebarLinks: sidebarLinks.value,
    };
  },
  set: (form) => {
    shareType.value = form.shareType;
    allowModify.value = form.allowModify;
    allowCreate.value = form.allowCreate;
    allowDelete.value = form.allowDelete;
    allowReplacements.value = form.allowReplacements;
    shareTheme.value = form.shareTheme;
    viewMode.value = form.viewMode;
    disableDownload.value = form.disableDownload;
    disableFileViewer.value = form.disableFileViewer;
    quickDownload.value = form.quickDownload;
    disableAnonymous.value = form.disableAnonymous;
    enableAllowedUsernames.value = form.enableAllowedUsernames;
    allowedUsernames.value = form.allowedUsernames;
    enableOnlyOffice.value = form.enableOnlyOffice;
    enforceDarkLightMode.value = form.enforceDarkLightMode;
    keepAfterExpiration.value = form.keepAfterExpiration;
    disableThumbnails.value = form.disableThumbnails;
    showHidden.value = form.showHidden;
    hideFileExt.value = form.hideFileExt;
    disableNavButtons.value = form.hideNavButtons;
    disableShareCard.value = form.disableShareCard;
    disableSidebar.value = form.disableSidebar;
    perUserDownloadLimit.value = form.perUserDownloadLimit;
    disableLoginOption.value = form.disableLoginOption;
    downloadsLimit.value = form.downloadsLimit;
    maxBandwidth.value = form.maxBandwidth;
    quotaEnabled.value = form.quotaEnabled;
    quotaCustomAmount.value = form.quotaCustomAmount;
    quotaCustomUnit.value = form.quotaCustomUnit;
    themeColor.value = form.themeColor;
    title.value = form.title;
    description.value = form.description;
    banner.value = form.banner;
    favicon.value = form.favicon;
    sidebarLinks.value = form.sidebarLinks;
  },
});

const displayPath = computed(() => {
  // When editing, use the link's path; otherwise use the item's path
  if (savedPath.value !== null) return savedPath.value;
  return isEditMode.value ? props.link.path : props.item.path;
});

const displaySource = computed(() => {
  // When editing, use the link's source; otherwise use the item's source
  return isEditMode.value ? props.link.source : props.item.source;
});

const activityViewerHref = computed(() => {
  if (isEditMode.value && props.link?.hash) {
    return activityViewerPresets.shareHash(props.link.hash);
  }
  if (editingLink.value?.hash) {
    return activityViewerPresets.shareHash(editingLink.value.hash);
  }
  if (displaySource.value) {
    return activityViewerPresets.sharePath(displaySource.value, displayPath.value);
  }
  return activityViewerPresets.shares();
});

const sourceReadOnly = computed(() => {
  const info = state.sources.info?.[displaySource.value];
  return info?.readOnly === true;
});

const timeUnitOptions = computed(() => [
  { value: "minutes", label: t("time.minutes") },
  { value: "hours", label: t("time.hours") },
  { value: "days", label: t("time.days") },
]);
const isFiles = computed(() => getters.isFiles());

const sharePromptTableColumns = computed(() => [
  {
    key: "hash",
    label: t("general.hash"),
    sortable: true,
  },
  {
    key: "expire",
    label: t("general.expiration"),
    sortable: true,
    sortFn: (a, b) => (a.expire ?? 0) - (b.expire ?? 0),
  },
  { key: "editShare", label: "", narrow: true, align: "center" },
  { key: "copyShare", label: "", narrow: true, align: "center" },
  { key: "downloadShare", label: "", narrow: true, align: "center" },
  { key: "deleteShare", label: "", narrow: true, align: "center" },
]);

const isEditMode = computed(() => props.editing && props.link && Object.keys(props.link).length > 0);

const hasExistingPassword = computed(() => {
  // Check if we're editing a link and it has a password
  const currentLink = isEditMode.value ? props.link : editingLink.value;
  return currentLink?.hasPassword;
});

const canSetCustomHash = computed(() => !!state.user?.allowCustomShareURL);
const customHashValid = computed(() => /^[A-Za-z0-9_-]{16,512}$/.test(customHash.value));

function applyQuotaFromLink(link) {
  const limit = link?.quotaLimitBytes || 0;
  quotaEnabled.value = limit > 0;
  quotaUsedBytes.value = link?.quotaUsedBytes || 0;
  quotaReservedBytes.value = link?.quotaReservedBytes || 0;
  if (limit > 0) {
    const { amount, unit } = customAmountFromBytes(limit);
    quotaCustomAmount.value = amount;
    quotaCustomUnit.value = unit;
  }
}

function resetQuotaForm() {
  quotaEnabled.value = false;
  quotaCustomAmount.value = 1;
  quotaCustomUnit.value = "gb";
  quotaUsedBytes.value = 0;
  quotaReservedBytes.value = 0;
}

function shareManagementLabel() {
  return t("general.shareManagement");
}

function timeUnitLabel() {
  return t("time.timeUnit");
}

function applyReadOnlyConstraints() {
  if (shareType.value === 'upload') {
    shareType.value = 'normal';
  }
  allowModify.value = false;
  allowDelete.value = false;
  allowCreate.value = false;
  allowReplacements.value = false;
  enableOnlyOffice.value = false;
}

async function copyToClipboard(text) {
  await copyToClipboardUtil(text);
}

async function submit() {
  if (pendingRefresh.value) {
    if (await completeCreate()) {
      resetAfterCreate();
    }
    return;
  }
  if (hideFileExt.value !== "" && !validateExtensions(hideFileExt.value)) {
    notify.showError("Invalid input, does not match requirement.");
    return;
  }
  try {
    if (!description.value) {
      if (shareType.value === 'upload') {
        description.value = t("share.descriptionUploadDefault");
      } else {
        description.value = t("share.descriptionDefault");
      }
    }
    if (!title.value) {
      title.value = t("share.titleDefault", { title: props.item.name || "share" });
    }
    const isPermanent = !time.value || time.value === "0";
    const payload = {
      path: displayPath.value,
      source: displaySource.value,
      expires: isPermanent ? "" : time.value.toString(),
      unit: unit.value,
      disableAnonymous: disableAnonymous.value,
      disableDownload: disableDownload.value,
      allowModify: allowModify.value,
      allowDelete: allowDelete.value,
      allowCreate: allowCreate.value,
      allowReplacements: allowReplacements.value,
      maxBandwidth: maxBandwidth.value ? Number.parseInt(maxBandwidth.value, 10) : 0,
      downloadsLimit: downloadsLimit.value ? Number.parseInt(downloadsLimit.value, 10) : 0,
      quotaLimitBytes: quotaLimitBytes.value,
      perUserDownloadLimit: perUserDownloadLimit.value,
      shareTheme: shareTheme.value,
      disableFileViewer: disableFileViewer.value,
      disableThumbnails: disableThumbnails.value,
      showHidden: showHidden.value,
      hideFileExt: hideFileExt.value,
      allowedUsernames: enableAllowedUsernames.value ? allowedUsernames.value.split(',').map(u => u.trim()) : [],
      keepAfterExpiration: keepAfterExpiration.value,
      hash: '',
      themeColor: themeColor.value,
      banner: banner.value,
      title: title.value,
      description: description.value,
      favicon: favicon.value,
      quickDownload: quickDownload.value,
      hideNavButtons: disableNavButtons.value,
      disableShareCard: disableShareCard.value,
      disableSidebar: disableSidebar.value,
      enforceDarkLightMode: enforceDarkLightMode.value,
      viewMode: viewMode.value,
      enableOnlyOffice: enableOnlyOffice.value,
      shareType: shareType.value,
      disableLoginOption: disableLoginOption.value,
      sidebarLinks: sidebarLinks.value,
    };

    // Handle password inclusion logic:
    // - Always include for new shares
    // - For editing: only include if no existing password OR explicitly changing it
    const isEditing = isEditMode.value || editingLink.value;
    if (!isEditing || !hasExistingPassword.value || isChangingPassword.value) {
      payload.password = password.value;
    }

    if (isEditMode.value) {
      payload.hash = props.link.hash;
    } else if (editingLink.value) {
      payload.hash = editingLink.value.hash;
    }

    // Sent only when changed: on create the original is empty, on edit "" clears the alias.
    if (canSetCustomHash.value && customHash.value !== originalCustomHash.value) {
      if (customHash.value && !customHashValid.value) {
        notify.showError(t("share.customHashInvalid"));
        return;
      }
      payload.customHash = customHash.value;
    }

    if (sourceReadOnly.value) {
      payload.shareType = 'normal';
      payload.allowModify = false;
      payload.allowDelete = false;
      payload.allowCreate = false;
      payload.allowReplacements = false;
      payload.enableOnlyOffice = false;
    }

    await shareApi.create(payload);

    if (isEditMode.value) {
      eventBus.emit('sharesChanged');
      mutations.closeTopPrompt();
    } else {
      // The share is committed: never resend the create request or the custom hash.
      customHash.value = "";
      originalCustomHash.value = "";
      pendingRefresh.value = true;
      if (!(await completeCreate())) return;
    }

    resetAfterCreate();
  } catch (err) {
    if (!err.message) {
      // didn't come from api, show error to user
      notify.showError(err);
    }
  }
}

async function completeCreate() {
  const refreshed = await refreshShares();
  if (!refreshed) return false;
  pendingRefresh.value = false;
  editingLink.value = null;
  eventBus.emit('sharesChanged');
  return true;
}

function resetAfterCreate() {
  time.value = "";
  unit.value = "hours";
  password.value = "";
  customHash.value = "";
      originalCustomHash.value = "";
  isChangingPassword.value = false;
  showPassword.value = false;

  listing.value = true;
}

async function refreshShares() {
  if (isEditMode.value) return true;
  linksLoading.value = true;
  try {
    const localLinks = await shareApi.get(props.item.path, props.item.source);
    links.value = localLinks;
    sort();
    return true;
  } catch (err) {
    console.error(err);
    return false;
  } finally {
    linksLoading.value = false;
  }
}

/**
 * @param {Share} link
 */
function editLink(link) {
  listing.value = false;
  time.value = link.expire
    ? String(Math.round((new Date(link.expire * 1000).getTime() - Date.now()) / 3600000))
    : "0";
  unit.value = "hours";
  password.value = "";
  isChangingPassword.value = false;
  showPassword.value = false;
  disableDownload.value = link.disableDownload || false;
  allowModify.value = link.allowModify || false;
  allowDelete.value = link.allowDelete || false;
  allowCreate.value = link.allowCreate || false;
  allowReplacements.value = link.allowReplacements || false;
  downloadsLimit.value = link.downloadsLimit ? String(link.downloadsLimit) : "";
  perUserDownloadLimit.value = link.perUserDownloadLimit || false;
  maxBandwidth.value = link.maxBandwidth ? String(link.maxBandwidth) : "";
  shareTheme.value = link.shareTheme || "default";
  disableAnonymous.value = link.disableAnonymous || false;
  disableThumbnails.value = link.disableThumbnails || false;
  disableFileViewer.value = link.disableFileViewer || false;
  showHidden.value = link.showHidden || false;
  hideFileExt.value = link.hideFileExt || "";
  enableAllowedUsernames.value = Array.isArray(link.allowedUsernames) && link.allowedUsernames.length > 0;
  allowedUsernames.value = enableAllowedUsernames.value ? link.allowedUsernames.join(", ") : "";
  keepAfterExpiration.value = link.keepAfterExpiration || false;
  themeColor.value = link.themeColor || "";
  banner.value = link.banner || "";
  title.value = link.title || "";
  description.value = link.description || "";
  favicon.value = link.favicon || "";
  quickDownload.value = link.quickDownload || false;
  disableNavButtons.value = link.hideNavButtons || false;
  disableShareCard.value = link.disableShareCard || false;
  disableSidebar.value = link.disableSidebar || false;
  enforceDarkLightMode.value = link.enforceDarkLightMode || "default";
  viewMode.value = link.viewMode || "normal";
  enableOnlyOffice.value = link.enableOnlyOffice || false;
  shareType.value = link.shareType || "normal";
  disableLoginOption.value = link.disableLoginOption || false;
  applyQuotaFromLink(link);
  customHash.value = link.customHash || "";
  originalCustomHash.value = customHash.value;
  sidebarLinks.value = Array.isArray(link.sidebarLinks) ? [...link.sidebarLinks] : [];
  // Store the link being edited
  editingLink.value = link;
  if (sourceReadOnly.value) {
    applyReadOnlyConstraints();
  }
}

/**
 * @param {Event} event
 * @param {Share} link
 */
async function deleteLink(event, link) {
  event.preventDefault();
  try {
    await shareApi.remove(link.hash);
    links.value = links.value.filter((item) => item.hash !== link.hash);
    // emit event to reload shares in settings view
    eventBus.emit('sharesChanged');
    if (links.value.length === 0) {
      listing.value = false;
    }
  } catch (err) {
    console.error(err);
  }
}

/**
 * @param {number} time
 */
function humanTime(time) {
  return fromNowSeconds(time, state.user?.locale)
}

function sort() {
  links.value = links.value.sort((a, b) => {
    if (a.expire === 0) return -1;
    if (b.expire === 0) return 1;
    return a.expire - b.expire;
  });
}

function switchListing() {
  if (links.value.length === 0 && !listing.value) {
    // Access the store directly if needed
    mutations.closeTopPrompt();
  }

  listing.value = !listing.value;

  // Clear editing link when switching back to listing
  if (listing.value) {
    editingLink.value = null;
  } else {
    // Clear editing link when switching to create new share
    editingLink.value = null;
    isChangingPassword.value = false;
    showPassword.value = false;
    customHash.value = "";
      originalCustomHash.value = "";
    resetQuotaForm();
    // Set default sidebar links for new shares
    setDefaultSidebarLinks();
    populateDefaults();
  }
}

function setDefaultSidebarLinks() {
  applyShareDefaultsFromPolicy();
}

function populateDefaults() {
  applyShareDefaultsFromPolicy();
}

async function applyShareDefaultsFromPolicy() {
  if (isEditMode.value || editingLink.value) {
    return;
  }
  const values = state.shareDefaultsPolicy?.values;
  const titleDefault = t("share.titleDefault", { title: props.item.name || "share" });
  const descriptionDefault = t("share.descriptionDefault");
  if (!values || Object.keys(values).length === 0) {
    title.value = titleDefault;
    description.value = descriptionDefault;
    if (sidebarLinks.value.length === 0) {
      const form = {};
      applyShareDefaultsToForm(form, {}, { titleDefault, descriptionDefault });
      sidebarLinks.value = form.sidebarLinks;
    }
    return;
  }
  const form = {};
  applyShareDefaultsToForm(form, values, { titleDefault, descriptionDefault });
  shareTheme.value = form.shareTheme;
  disableAnonymous.value = form.disableAnonymous;
  disableDownload.value = form.disableDownload;
  allowModify.value = form.allowModify;
  allowDelete.value = form.allowDelete;
  allowCreate.value = form.allowCreate;
  allowReplacements.value = form.allowReplacements;
  downloadsLimit.value = form.downloadsLimit;
  perUserDownloadLimit.value = form.perUserDownloadLimit;
  maxBandwidth.value = form.maxBandwidth;
  shareType.value = form.shareType;
  disableFileViewer.value = form.disableFileViewer;
  disableThumbnails.value = form.disableThumbnails;
  showHidden.value = form.showHidden;
  hideFileExt.value = form.hideFileExt;
  enableAllowedUsernames.value = form.enableAllowedUsernames;
  allowedUsernames.value = form.allowedUsernames;
  keepAfterExpiration.value = form.keepAfterExpiration;
  themeColor.value = form.themeColor;
  banner.value = form.banner;
  favicon.value = form.favicon;
  quickDownload.value = form.quickDownload;
  disableNavButtons.value = form.hideNavButtons;
  disableShareCard.value = form.disableShareCard;
  disableSidebar.value = form.disableSidebar;
  enforceDarkLightMode.value = form.enforceDarkLightMode;
  viewMode.value = form.viewMode;
  enableOnlyOffice.value = form.enableOnlyOffice;
  disableLoginOption.value = form.disableLoginOption;
  quotaEnabled.value = form.quotaEnabled;
  quotaCustomAmount.value = form.quotaCustomAmount;
  quotaCustomUnit.value = form.quotaCustomUnit;
  title.value = form.title;
  description.value = form.description;
  sidebarLinks.value = form.sidebarLinks;
  const policyDescription = form.description;
  if (policyDescription) {
    await nextTick();
    description.value = policyDescription;
  }
}

/**
 * @param {{path: string, source: string}} pathOrData
 */
function updateTempPath(pathOrData) {
  if (pathOrData?.path) {
    tempPath.value = pathOrData.path;
    tempSource.value = pathOrData.source;
  }
}

async function confirmPathChange() {
  if (isReassigningPath.value && props.link) {
    // Reassigning path - call API to update
    try {
      await shareApi.updatePath(props.link.hash, tempPath.value);
      notify.showSuccessToast(t("messages.pathReassigned"));
      savedPath.value = tempPath.value;
      pathExists.value = true;
      isEditingPath.value = false;
      isReassigningPath.value = false;
      // Emit event to reload shares in settings view
      eventBus.emit('sharesChanged');
    } catch (e) {
      notify.showError(t("messages.pathReassignFailed"));
      console.error(e);
    }
  }
}

function cancelPathChange() {
  isEditingPath.value = false;
  isReassigningPath.value = false;
}

function startPathReassignment() {
  isReassigningPath.value = true;
  tempPath.value = displayPath.value;
  tempSource.value = displaySource.value;
  isEditingPath.value = true;
}

function handleSidebarLinksUpdate(data) {
  // Update local sidebarLinks when the SidebarLinks prompt saves
  if (data?.sidebarLinks) {
    sidebarLinks.value = [...data.sidebarLinks];
  }
}

function openSidebarLinksCustomization() {
  // Prepare share data for the SidebarLinks component
  const shareData = isEditMode.value ? props.link : editingLink.value || {
    hash: route.params.hash || 'new',
    sidebarLinks: sidebarLinks.value,
  };

  mutations.showPrompt({
    name: 'sidebarLinks',
    props: {
      context: 'share',
      shareData: {
        ...shareData,
        sidebarLinks: sidebarLinks.value,
      },
    },
  });
}

function openBannerPicker() {
  const selectionContextId = `share-banner-favicon-${Date.now()}-${Math.random().toString(36).slice(2, 11)}`;
  pendingBannerFaviconContextId.value = selectionContextId;
  filePickerField.value = 'banner';
  mutations.showPrompt({
    name: 'pathPicker',
    props: {
      currentPath: displayPath.value || '/',
      currentSource: displaySource.value,
      hideDestinationSource: true,
      showFiles: true,
      showFolders: true,
      requireFileSelection: true,
      allowedFileTypes: ['image/'],
      selectionContextId,
      listTitle: t('share.selectBannerImage'),
    },
  });
}

function openFaviconPicker() {
  const selectionContextId = `share-banner-favicon-${Date.now()}-${Math.random().toString(36).slice(2, 11)}`;
  pendingBannerFaviconContextId.value = selectionContextId;
  filePickerField.value = 'favicon';
  mutations.showPrompt({
    name: 'pathPicker',
    pinned: true,
    props: {
      currentPath: displayPath.value || '/',
      currentSource: displaySource.value,
      hideDestinationSource: true,
      showFiles: true,
      showFolders: true,
      requireFileSelection: true,
      allowedFileTypes: ['image/'],
      selectionContextId,
      listTitle: t('share.selectFaviconImage'),
    },
  });
}

/**
 * @param {{ path: string, source: string, selectionContextId?: string }} data
 */
function onBannerFaviconPathSelected(data) {
  if (!pendingBannerFaviconContextId.value || !data || data.selectionContextId !== pendingBannerFaviconContextId.value) {
    return;
  }
  const queryParams = `source=${encodeURIComponent(data.source)}&path=${encodeURIComponent(data.path)}`;
  if (filePickerField.value === 'banner') {
    banner.value = queryParams;
  } else if (filePickerField.value === 'favicon') {
    favicon.value = queryParams;
  }
  pendingBannerFaviconContextId.value = null;
  filePickerField.value = null;
}

/**
 * @param {{ selectionContextId?: string }} data
 */
function onBannerFaviconPathPickerCancelled(data) {
  if (!pendingBannerFaviconContextId.value || !data || data.selectionContextId !== pendingBannerFaviconContextId.value) {
    return;
  }
  pendingBannerFaviconContextId.value = null;
  filePickerField.value = null;
}

function validateExtensions(value) {
  const normalized = value.trim();
  if (normalized === "" || normalized === "*") {
    return true;
  }
  const parts = normalized.split(/\s+/);
  const extensionRegex = /^\.\w+$/;
  return parts.every(part => extensionRegex.test(part));
}

watch(() => props.link, () => {
  savedPath.value = null;
  showPassword.value = false;
});

watch(listing, (isListing) => {
  showPassword.value = false;
  if (!isListing) {
    password.value = "";
    isChangingPassword.value = false;
  }
});

watch(shareType, (newType) => {
  if (sourceReadOnly.value && newType === 'upload') {
    shareType.value = 'normal';
    return;
  }
  if (newType === 'upload') {
    description.value = t("share.descriptionUploadDefault");
  } else {
    description.value = t("share.descriptionDefault");
  }
});

watch(sourceReadOnly, (readOnly) => {
  if (readOnly) {
    applyReadOnlyConstraints();
  }
}, { immediate: true });

watch(isEditMode, (isEditMode) => {
  if (isEditMode) {
    listing.value = false;
    // Check if path exists
    pathExists.value = props.link.pathExists !== false;
    time.value = props.link.expire
      ? String(Math.round((new Date(props.link.expire * 1000).getTime() - Date.now()) / 3600000))
      : "0";
    unit.value = "hours";
    password.value = "";
    isChangingPassword.value = false;
    showPassword.value = false;
    disableDownload.value = props.link.disableDownload || false;
    allowModify.value = props.link.allowModify || false;
    allowDelete.value = props.link.allowDelete || false;
    allowCreate.value = props.link.allowCreate || false;
    allowReplacements.value = props.link.allowReplacements || false;
    downloadsLimit.value = props.link.downloadsLimit ? String(props.link.downloadsLimit) : "";
    perUserDownloadLimit.value = props.link.perUserDownloadLimit || false;
    maxBandwidth.value = props.link.maxBandwidth ? String(props.link.maxBandwidth) : "";
    shareTheme.value = props.link.shareTheme || "default";
    disableAnonymous.value = props.link.disableAnonymous || false;
    disableThumbnails.value = props.link.disableThumbnails || false;
    disableFileViewer.value = props.link.disableFileViewer || false;
    showHidden.value = props.link.showHidden || false;
    hideFileExt.value = props.link.hideFileExt || "";
    enableAllowedUsernames.value = Array.isArray(props.link.allowedUsernames) && props.link.allowedUsernames.length > 0;
    allowedUsernames.value = enableAllowedUsernames.value ? props.link.allowedUsernames.join(", ") : "";
    keepAfterExpiration.value = props.link.keepAfterExpiration || false;
    themeColor.value = props.link.themeColor || "";
    banner.value = props.link.banner || "";
    title.value = props.link.title || "";
    description.value = props.link.description || "";
    favicon.value = props.link.favicon || "";
    quickDownload.value = props.link.quickDownload || false;
    disableNavButtons.value = props.link.hideNavButtons || false;
    disableShareCard.value = props.link.disableShareCard || false;
    disableSidebar.value = props.link.disableSidebar || false;
    enforceDarkLightMode.value = props.link.enforceDarkLightMode || "default";
    viewMode.value = props.link.viewMode || "normal";
    enableOnlyOffice.value = props.link.enableOnlyOffice || false;
    shareType.value = props.link.shareType || "normal";
    disableLoginOption.value = props.link.disableLoginOption || false;
    applyQuotaFromLink(props.link);
    customHash.value = props.link.customHash || "";
    originalCustomHash.value = props.link.customHash || "";
    sidebarLinks.value = Array.isArray(props.link.sidebarLinks) ? [...props.link.sidebarLinks] : [];
    //this.viewMode = this.link.viewMode || "normal";
    if (sourceReadOnly.value) {
      applyReadOnlyConstraints();
    }
  }
}, { immediate: true });

onBeforeMount(async () => {
  if (isEditMode.value) {
    linksLoading.value = false;
    return;
  }
  linksLoading.value = true;
  try {
    const localLinks = await shareApi.get(props.item.path, props.item.source);
    links.value = localLinks;
  } catch (err) {
    console.error(err);
    return;
  } finally {
    linksLoading.value = false;
  }
  sort();

  if (links.value.length === 0) {
    listing.value = false;
    // Set default sidebar links for new shares
    setDefaultSidebarLinks();
    populateDefaults();
  }
});

onMounted(() => {
  // Listen for sidebar links updates from the SidebarLinks prompt
  eventBus.on('shareSidebarLinksUpdated', handleSidebarLinksUpdate);
  eventBus.on('pathSelected', onBannerFaviconPathSelected);
  eventBus.on('pathPickerCancelled', onBannerFaviconPathPickerCancelled);
});

onBeforeUnmount(() => {
  // Clean up event listeners
  eventBus.off('shareSidebarLinksUpdated', handleSidebarLinksUpdate);
  eventBus.off('pathSelected', onBannerFaviconPathSelected);
  eventBus.off('pathPickerCancelled', onBannerFaviconPathPickerCancelled);
});
</script>

<style scoped>
.customize-sidebar-links-button {
  width: 100%;
  margin-top: var(--space-2);
  display: flex;
  align-items: center;
  justify-content: center;
}

.description {
  font-size: var(--text-sm);
  color: var(--textSecondary);
  margin-top: var(--space-1);
  margin-bottom: var(--space-2);
}

/* Prevent inputs from expanding to container height during expand transition */
.input {
  height: auto;
}

.password-change-section {
  margin-bottom: var(--space-4);
}

.password-change-section button {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: var(--space-2);
}

.file-picker-button {
  display: flex;
  align-items: center;
  justify-content: center;
  width: var(--control-height);
  height: var(--control-height);
  background: var(--surfaceSecondary);
  border: 1px solid var(--divider);
  border-left: none;
  border-radius: 0 var(--radius-control) var(--radius-control) 0;
  cursor: pointer;
  transition: background 0.2s ease;
}

.file-picker-button:hover {
  background: var(--hoverOverlay);
}

.file-picker-button .material-symbols {
  color: var(--primaryColor);
  font-size: var(--symbol-md);
}

.read-only-notice {
  font-size: var(--text-sm);
  color: var(--textSecondary);
  margin-top: var(--space-1);
}

.custom-hash-field {
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
}

.custom-hash-field > p {
  margin: 0;
}

.custom-hash-warning {
  margin: 0;
}

.quota-share-fields {
  margin: var(--space-2) 0 var(--space-4);
}

.quota-custom-row {
  margin-top: var(--space-2);
}

select.input option:disabled {
  color: var(--textSecondary)
}
</style>
