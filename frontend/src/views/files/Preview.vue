<template>
  <div id="previewer">
    <!-- Loading overlay during navigation transition -->
    <div v-if="isTransitioning" class="transition-loading">
      <LoadingSpinner size="medium" />
    </div>
    <div class="preview" :class="{
      'plyr-background-light': !isDarkMode && previewType === 'audio',
      'plyr-background-dark': isDarkMode && previewType === 'audio',
      'transitioning': isTransitioning
    }" v-if="!isDeleted">
      <template v-if="showImage && !isTransitioning">
        <ExtendedImage :src="raw" @navigate-previous="navigatePrevious"
          @navigate-next="navigateNext" @close-preview="exitPreviewFromImageGesture" />

        <FloatingActionButton
          v-if="showSlideshowButton"
          icon="slideshow"
          position="top-right"
          :label="t('slideshow.start')"
          @press="openSlideshowOptions"
        />
      </template>

      <!-- Media: load full metadata + album art from media API before mounting plyr so the correct view/art is stable. -->
      <div v-else-if="previewType === 'audio' || (previewType === 'video' && showVideoPlayer)" class="av-preview-wrap">
        <div v-if="avMetadataLoading" class="av-preview-loading">
          <LoadingSpinner size="medium" />
        </div>
        <PlyrViewer v-else
          :key="plyrViewerKey"
          ref="player"
          :previewType="previewType"
          :raw="raw"
          :subtitlesList="subtitlesList"
          :lyrics="lyrics"
          :req="req"
          :listing="listing"
          :autoPlayEnabled="autoPlay"
          :startTranscode="transcodePlaybackActive"
          :sharedTranscodePlayback="transcodePlaybackController"
          @playback-start="playbackStarted = true"
          @needs-transcode="handleVideoTranscodeOffer"
          :class="{ 'plyr-background': previewType === 'audio' }"
          @navigate-previous="navigatePrevious"
          @navigate-next="navigateNext"
          @close-preview="exitPreviewFromImageGesture"
        />
      </div>

      <div v-else-if="previewType === 'video' && videoTranscodeOffer" class="info">
        <div class="title">
          <i class="material-symbols">feedback</i>
          {{ transcodeOfferTitle }}
        </div>
        <p v-if="showTranscodeOfferDetail" class="transcode-offer-message">{{ transcodeOfferMessage }}</p>
        <ul v-if="showTranscodeSessionList" class="transcode-session-list">
          <li v-for="sess in videoTranscodeOffer.sessions" :key="sess.id">
            {{ sess.fileName || sess.path }}
            <span v-if="sess.source" class="transcode-session-source">{{ `(${sess.source})` }}</span>
          </li>
        </ul>
        <div class="preview-buttons">
          <button
            v-if="videoTranscodeOffer.mode === 'offer'"
            type="button"
            class="button button--outline preview-action--icon-only"
            :aria-label="t('general.transcode', { suffix: '' })"
            :title="t('general.transcode', { suffix: '' })"
            @click="startVideoTranscode"
          >
            <i class="material-symbols">sync</i>
          </button>
          <a
            v-if="permissions.download"
            target="_blank"
            :href="downloadUrl"
            class="button button--outline preview-action--icon-only"
            :aria-label="t('general.download', { suffix: '' })"
          >
            <i class="material-symbols">file_download</i>
          </a>
        </div>
      </div>

      <div v-else-if="isPdf" class="pdf-wrapper">
        <div v-if="usePdfPreviewFallback" class="info">
          <div class="title">
            <i class="material-symbols">picture_as_pdf</i>
            {{ t("files.mobilePdfPreviewHint") }}
          </div>
          <div class="preview-buttons" v-if="permissions.download">
            <a
              target="_blank"
              :href="downloadUrl"
              class="button button--outline preview-action--icon-only"
              :aria-label="t('general.download', { suffix: '' })"
            >
              <i class="material-symbols">file_download</i>
            </a>
          </div>
        </div>
        <iframe
          v-else
          allow="web-share"
          class="pdf"
          :src="raw"
          :title="req.name || 'PDF'"
        ></iframe>
      </div>

      <div v-else class="info">
        <div class="title">
          <i class="material-symbols">feedback</i>
          {{ t("files.noPreview") }}
        </div>
        <div class="preview-buttons" v-if="permissions.download">
          <a
            target="_blank"
            :href="downloadUrl"
            class="button button--outline preview-action--icon-only"
            :aria-label="t('general.download', { suffix: '' })"
          >
            <i class="material-symbols">file_download</i>
          </a>
        </div>
        <div v-else>
          <p> {{ t("files.noDownloadAccess") }} </p>
        </div>
      </div>
    </div>
  </div>
</template>
<script setup vapor>
import { computed, onBeforeUnmount, onMounted, ref, useTemplateRef, watch } from "vue";
import { convertToVTT, getSubtitleFormatExtension } from "@/utils/subtitles.js";
import { useRoute, useRouter } from "vue-router";
import { useI18n } from "@/i18n/index.ts";
import { createAsyncComponent } from "@/utils/asyncComponent.js";
import FloatingActionButton from "@/components/settings/FloatingActionButton.vue";
import { countMediaInListing } from "@/utils/slideshow.ts";
import { resourcesApi, mediaApi } from "@/api/index.js";
import { ensureViewToken, requestViewIdentity } from "@/api/viewToken.js";
import { goToItem, removeTrailingSlash, removeLastDir } from "@/utils/url.js";
import LoadingSpinner from "@/components/LoadingSpinner.vue";
import { state, getters, mutations } from "@/store/index.ts";
import { isRawImageMimeType } from "@/utils/mimetype.js";
import { parseLyrics } from "@/utils/lyrics.ts";
import { globalVars } from "@/utils/constants.ts";
import { navigatePlaybackQueue } from "@/utils/playbackQueue.js";
import { shouldAutoPlayPreview } from "@/utils/previewAutoplay.js";
import { getTranscodeSessions } from "@/api/transcode.js";
import { needsTranscodeFirst } from "@/utils/canBrowserPlayNative.js";
import {
  buildPlaybackQueryPatch,
  parsePlaybackTimeFromQuery,
  parseTranscodeModeFromQuery,
  playbackQueryChanged,
} from "@/utils/playbackQuery.js";
import {
  hasActiveSession as hasActivePipSession,
  pendingInlineResumeFor,
} from "@/plyr/pipSession.js";
import { isPdfFile } from "@/utils/mediaFile.js";
import { shouldUsePdfPreviewFallback } from "@/utils/pdfPreview.js";
import { TranscodePlaybackController } from "@/plyr/transcodePlaybackController.js";
import { isTranscodeAvailable } from "@/plyr/transcodeMode.js";
import { openFileViewURL, selectOpenFile } from "@/utils/openFile.ts";

const ExtendedImage = createAsyncComponent(() => import('@/components/files/ExtendedImage.vue'));
const PlyrViewer = createAsyncComponent(() => import('@/views/files/plyrViewer.vue'));

const { t } = useI18n();
const route = useRoute();
const router = useRouter();
const playerRef = useTemplateRef("player");

const listing = ref(null);
const name = ref(""); // Replaces Vuex getter `currentPrompt`
const subtitlesList = ref([]);
const lyrics = ref([]);
const lyricsFetchedForPath = ref(null);
const isDeleted = ref(false);
const avMetadataLoading = ref(false);
/** Skip duplicate media-metadata fetch when patchRequestFileMediaMetadata updates `req` for same path. */
const mediaEnrichDoneForPath = ref(null);
const listingKey = ref(null);
/** User pressed play; enables autoplay for queue navigation even when autoplayMedia pref is off. */
const playbackStarted = ref(false);
const videoTranscodeOffer = ref(null);
const transcodePlaybackActive = ref(false);
const transcodePlaybackController = ref(null);
const lastVideoPreviewPath = ref(null);

// Slideshow entry point: images only, and only when the folder has at least two images or videos.
const showSlideshowButton = computed(() => previewType.value === 'image' && !isTransitioning.value && countMediaInListing(listing.value) >= 2);

const permissions = computed(() => getters.sourcePermissions());

const showImage = computed(() => {
  if (state.req.type === "image/heic" || state.req.type === "image/heif") {
    return isHeicAndViewable.value;
  }
  if (isRawImageMimeType(state.req.type)) {
    return true;
  }
  return previewType.value === 'image' || pdfConvertable.value;
});

const autoPlay = computed(() => shouldAutoPlayPreview(
  getters.previewPerms().autoplayMedia,
  playbackStarted.value,
  getters.isPreviewPlaybackQueueNavMode(),
));

// Safari: native HEIC in ExtendedImage. Other browsers: converted original when hasPreview.
const isHeicAndViewable = computed(() => {
  if (state.isSafari) return true;
  return Boolean(state.req?.hasPreview);
});

const pdfConvertable = computed(() => {
  const ext = `.${state.req.name.split(".").pop().toLowerCase()}`;
  if (state.user.disableViewingExt.includes(ext)) {
    return false;
  }
  const list = globalVars.docPreviewExtensions || [];
  return list.includes(ext.slice(1));
});

const previewType = computed(() => {
  if (getters.fileViewingDisabled(state.req.name)) {
    return "preview";
  }
  return getters.previewType();
});

const isPdf = computed(() => isPdfFile(state.req.type) || isPdfFile(state.req.name));
const usePdfPreviewFallback = computed(() => isPdf.value && shouldUsePdfPreviewFallback());

const raw = computed(() => {
  const viewToken = state.req.viewToken;
  const isHeicOrHeif = state.req.type === "image/heic" || state.req.type === "image/heif";

  const getRawPreview = isRawImageMimeType(state.req.type);
  // HEIC/HEIF at size=original for non-Safari; Safari full size is resolved in ExtendedImage.
  const getHeicConvertedPreview = isHeicOrHeif && !state.isSafari && state.req?.hasPreview;
  if (pdfConvertable.value || getRawPreview || getHeicConvertedPreview) {
    if (getters.isShare()) {
      const previewPath = removeTrailingSlash(state.req.path);
      return resourcesApi.getPreviewURLPublic(previewPath, "original", state.req.viewToken);
    }
    return (
      `${resourcesApi.getPreviewURL(
            state.req.source,
            state.req.path,
            state.req.modified,
          )}&size=original`
    );
  }
  return openFileViewURL(viewToken);
});

const isDarkMode = computed(() => getters.isDarkMode());

const downloadUrl = computed(() => {
  if (getters.isShare()) {
    return resourcesApi.getDownloadURLPublic(
      {
        path: state.shareInfo.subPath,
        hash: state.shareInfo.hash,
      },
      [state.req.path],
    );
  }
  return resourcesApi.getDownloadURL(state.req.source, state.req.path);
});

const isTransitioning = computed(() => state.navigation.isTransitioning);
const req = computed(() => state.req);
const showVideoPlayer = computed(() => !videoTranscodeOffer.value);
const plyrViewerKey = computed(() => `${state.req.path}-${transcodePlaybackActive.value ? 'transcode' : 'native'}`);

const transcodeOfferMessage = computed(() => {
  if (!videoTranscodeOffer.value) {
    return '';
  }
  switch (videoTranscodeOffer.value.mode) {
    case 'user_limit':
      return t('player.transcodeUserLimitReached');
    case 'system_limit':
      return t('player.transcodeSystemLimitReached', {
        limit: videoTranscodeOffer.value.systemLimit,
      });
    default:
      return t('player.transcodeUnsupportedFormat');
  }
});

const transcodeOfferTitle = computed(() => {
  if (!videoTranscodeOffer.value) {
    return '';
  }
  if (videoTranscodeOffer.value.mode === 'offer') {
    return t('player.transcodeUnsupportedFormat');
  }
  return t('files.noPreview');
});

const showTranscodeOfferDetail = computed(() => videoTranscodeOffer.value?.mode !== 'offer');

const showTranscodeSessionList = computed(() => {
  const mode = videoTranscodeOffer.value?.mode;
  if (!mode || mode === 'offer') {
    return false;
  }
  return (videoTranscodeOffer.value.sessions?.length > 0);
});

async function subtitles() {
  if (!state.req.subtitles?.length) {
    return [];
  }
  const subs = [];
  // Fetch subtitle content for each track using the media API
  for (let index = 0; index < state.req.subtitles.length; index++) {
    const subtitleTrack = state.req.subtitles.at(index);
    try {
      // Fetch subtitle content from API using name and embedded
      const content = await mediaApi.getSubtitleContent(
        state.req.source,
        state.req.path,
        subtitleTrack.name,
        subtitleTrack.embedded,
      );
      if (!content || content.length === 0) {
        console.warn("Subtitle track has no content:", subtitleTrack.name);
        continue;
      }
      // Convert to VTT if needed
      let vttContent = content;
      if (!content.startsWith("WEBVTT")) {
        const ext = getSubtitleFormatExtension(subtitleTrack.name);
        vttContent = convertToVTT(ext, content);
      }
      if (vttContent.startsWith("WEBVTT")) {
        // Create a virtual file (Blob) and get a URL for it
        const blob = new Blob([vttContent], { type: "text/vtt" });
        const vttURL = URL.createObjectURL(blob);

        subs.push({
          name: subtitleTrack.name,
          src: vttURL,
          srclang: subtitleTrack.srclang || subtitleTrack.language,
        });
      } else {
        console.warn(
          "Skipping subtitle track - no WEBVTT header after conversion:",
          subtitleTrack.name
        );
      }
    } catch (err) {
      console.error("Failed to load subtitle:", subtitleTrack.name, err);
    }
  }
  return subs;
}

function openSlideshowOptions() {
  mutations.showPrompt({
    name: 'SlideshowOptions',
    props: { startName: state.req.name },
  });
}

async function attachDirMediaMetadata(localListing, dirPath) {
  if (!localListing?.length) return;
  try {
    const metaMap = await mediaApi.getDirectoryMetadataMap(dirPath, { source: state.req.source });
    if (listing.value !== localListing) return;
    mutations.patchListingMetadata(localListing, metaMap, state.req.path);
    mutations.setupNavigation({
      listing: localListing,
      currentItem: state.req,
      directoryPath: dirPath,
    });
  } catch (e) {
    console.warn('dir items metadata fetch failed', e);
  }
}

function listingContextKey(directoryPath) {
  return getters.isShare()
    ? `share:${state.shareInfo?.hash || ""}:${directoryPath}`
    : `source:${state.req.source || ""}:${directoryPath}`;
}

async function loadPreviewForReq() {
  if (!getters.isLoggedIn() && !getters.isShare()) {
    return;
  }
  if (!getters.isPreviewPlaybackQueueNavMode()) {
    playbackStarted.value = false;
  }
  isDeleted.value = false;
  const path = state.req.path;
  if (previewType.value === 'video' && lastVideoPreviewPath.value !== path) {
    disposeTranscodePlaybackController();
    videoTranscodeOffer.value = null;
    transcodePlaybackActive.value = false;
    lastVideoPreviewPath.value = path;
  }
  const currentDirectoryPath = removeLastDir(state.req.path) || '/';
  const currentListingKey = listingContextKey(currentDirectoryPath);
  if (listingKey.value !== currentListingKey) {
    listing.value = null;
  }

  if (
    state.req.type !== "directory"
    && !getters.fileViewingDisabled(state.req.name)
  ) {
    const viewIdentity = requestViewIdentity(state.req);
    try {
      const viewToken = await ensureViewToken(state.req.source);
      if (viewToken && requestViewIdentity(state.req) === viewIdentity) {
        mutations.setRequestViewToken(viewToken);
      }
    } catch (err) {
      console.warn("Failed to refresh view token for preview:", err);
    }
  }

  if (!listing.value || listing.value === "undefined") {
    if (state.req.parentDirItems) {
      listing.value = state.req.parentDirItems;
      listingKey.value = currentListingKey;
    } else if (state.req.items) {
      listing.value = state.req.items;
      listingKey.value = currentListingKey;
    }
  }

  const isAv =
    !getters.fileViewingDisabled(state.req.name) &&
    state.req.type !== "directory" &&
    (previewType.value === "audio" || previewType.value === "video");

  if (!isAv) {
    avMetadataLoading.value = false;
    mediaEnrichDoneForPath.value = null;
    lyricsFetchedForPath.value = null;
  } else {
    const pipHandoffForThisFile =
      hasActivePipSession(state.req.source, state.req.path)
      || pendingInlineResumeFor(state.req.source, state.req.path);
    if (mediaEnrichDoneForPath.value !== path) {
      mediaEnrichDoneForPath.value = path;
      if (!pipHandoffForThisFile) {
        avMetadataLoading.value = true;
      }
      try {
        await enrichAvFromMediaApi(path);
        if (state.req.path !== path) {
          return;
        }
        await checkProactiveVideoTranscodeOffer(path);
      } finally {
        if (state.req.path === path) {
          avMetadataLoading.value = false;
        }
      }
    } else {
      avMetadataLoading.value = false;
    }
  }

  if (state.req.path !== path) {
    return;
  }
  await updatePreview();
  if (isAv && listing.value) {
    const directoryPath = removeLastDir(state.req.path) || '/';
    await attachDirMediaMetadata(listing.value, directoryPath);
  }
  subtitlesList.value = await subtitles();
  if (previewType.value === 'audio' && lyricsFetchedForPath.value !== state.req.path) {
    lyricsFetchedForPath.value = state.req.path;
    if (state.req.metadata?.hasLyrics) {
      try {
        const { lyrics: raw, format } = await mediaApi.getLyrics(state.req.source, state.req.path);
        lyrics.value = parseLyrics(raw, format);
      } catch (err) {
        console.warn("Failed to fetch lyrics:", err);
        lyrics.value = [];
      }
    } else {
      lyrics.value = [];
    }
  }
  selectOpenFile();
}

/** GET /api/media/metadata?albumArt=true — subtitles, duration, embedded cover for plyr. */
async function enrichAvFromMediaApi(expectedPath) {
  if (state.req.path !== expectedPath) {
    return;
  }
  const req = state.req;
  if (!getters.isShare() && !getters.isLoggedIn()) {
    return;
  }
  try {
    const enriched = await mediaApi.getItemMediaMetadata(req.path, {
      source: req.source,
      albumArt: true,
    });
    if (state.req.path !== expectedPath) {
      return;
    }
    if (enriched && enriched.type !== "directory") {
      mutations.patchRequestFileMediaMetadata(enriched);
    }
  } catch (e) {
    console.warn("Preview: media metadata fetch failed", e);
  }
}

async function keyEvent(event) {
  if (getters.currentPromptName() || event.repeat) {
    return;
  }

  const { key, altKey } = event;

  let shortcut = key;
  if (altKey) shortcut = `Alt+${key}`;

  switch (shortcut) {
    case "Alt+ArrowUp":
      event.preventDefault();
      close();
      break;
    case "Escape":
    case "Backspace":
      close();
      break;
    case "Delete":
      showDeletePrompt();
      break;
  }
}

async function updatePreview() {
  const expectedPath = state.req.path;
  let directoryPath = removeLastDir(state.req.path);

  // If directoryPath is empty, the file is in root - use '/' as the directory
  if (!directoryPath || directoryPath === '') {
    directoryPath = '/';
  }
  const expectedListingKey = listingContextKey(directoryPath);

  if (!listing.value || listing.value === "undefined") {
    // Try to use pre-fetched parent directory items first
    if (state.req.parentDirItems) {
      listing.value = state.req.parentDirItems;
    } else if (directoryPath !== state.req.path) {
      // Fetch directory listing (now with '/' for root files)
      try {
        let res;
        if (getters.isShare()) {
          // Use public API for shared files
          res = await resourcesApi.fetchFilesPublic(
            directoryPath,
            state.shareInfo?.hash,
          );
        } else {
          // Use regular files API for authenticated users
          res = await resourcesApi.fetchFiles(
            state.req.source,
            directoryPath,
          );
        }
        if (state.req.path !== expectedPath || listingContextKey(directoryPath) !== expectedListingKey) return;
        listing.value = res.items;
      } catch (error) {
        if (state.req.path !== expectedPath) return;
        console.error("error Preview.vue", error);
        listing.value = [state.req];
      }
    } else {
      listing.value = [state.req];
    }
  }

  if (!listing.value) {
    listing.value = [state.req];
  }
  listingKey.value = listingContextKey(directoryPath);
  name.value = state.req.name;

  // Setup navigation using the new state management
  mutations.setupNavigation({
    listing: listing.value,
    currentItem: state.req,
    directoryPath: directoryPath
  });
}

function showDeletePrompt() {
  const item = state.req;
  const previewUrl = item.hasPreview
    ? resourcesApi.getPreviewURL(item.source, item.path, item.modified)
    : null;
  mutations.showPrompt({
    name: "delete",
    props: {
      items: [{
        source: item.source,
        path: item.path,
        type: item.type,
        size: item.size,
        modified: item.modified,
        created: item.created,
        hasPreview: item.hasPreview,
        previewUrl: previewUrl,
      }],
    },
  });
}

function close() {
  if (state.previousHistoryItem?.name) {
    exitPreviewFromImageGesture();
    return;
  }
  mutations.replaceRequest({}); // Reset request data
  const uri = `${removeLastDir(state.route.path)}/`;
  router.push({ path: uri });
}

function navigatePrevious() {
  if (getters.isPreviewPlaybackQueueNavMode()) {
    if (!getters.playbackQueueCanGoPrevious()) {
      return;
    }
    navigatePlaybackQueue(-1);
    return;
  }
  if (state.navigation.previousLink) {
    mutations.setNavigationTransitioning(true);
    router.replace({ path: state.navigation.previousLink });
  }
}

function navigateNext() {
  if (getters.isPreviewPlaybackQueueNavMode()) {
    if (!getters.playbackQueueCanGoNext()) {
      return;
    }
    navigatePlaybackQueue(1);
    return;
  }
  if (state.navigation.nextLink) {
    mutations.setNavigationTransitioning(true);
    router.replace({ path: state.navigation.nextLink });
  }
}

/** Same navigation as header “back” in preview (Default.vue performNavigation). */
function exitPreviewFromImageGesture() {
  mutations.closeHovers();
  const prev = state.previousHistoryItem;
  // Consume the remembered item so a later close does not return here.
  mutations.setPreviousHistoryItem(null);
  if (prev?.name && !isCurrentPreviewItem(prev)) {
    goToItem(
      prev.source,
      prev.path,
      prev,
      false,
      prev.isShare
    );
    return;
  }
  const parentPath = removeLastDir(state.route.path);
  router.push({ path: parentPath });
}

/** True when a remembered history item points at the file being previewed. */
function isCurrentPreviewItem(item) {
  const current = state.req;
  if (!item?.path || !current?.path || item.returnTo) return false;
  return item.source === current.source && item.path === current.path;
}

function clearTranscodeFromUrl() {
  const hasTranscode = parseTranscodeModeFromQuery(route?.query);
  const hasTime = parsePlaybackTimeFromQuery(route?.query) !== null;
  if (!hasTranscode && !hasTime) {
    return;
  }
  const nextQuery = buildPlaybackQueryPatch(route.query, {
    transcodeMode: null,
    time: null,
  });
  if (!playbackQueryChanged(route.query, nextQuery)) {
    return;
  }
  router.replace({
    path: route.path,
    query: nextQuery,
    hash: route.hash,
  });
}

/** Offer transcode UI before mounting plyr when metadata indicates native playback will fail. */
async function checkProactiveVideoTranscodeOffer(expectedPath) {
  if (state.req.path !== expectedPath) {
    return;
  }
  if (previewType.value !== 'video' || getters.isShare()) {
    return;
  }
  if (transcodePlaybackActive.value || parseTranscodeModeFromQuery(route?.query)) {
    return;
  }
  const meta = state.req.metadata || {};
  if (!needsTranscodeFirst({
    videoCodec: meta.videoCodec,
    audioCodec: meta.audioCodec,
    mimeType: state.req.type,
    fileName: state.req.name,
  })) {
    return;
  }
  if (!isTranscodeAvailable()) {
    // Transcoding is off on this server: show the unsupported notice without
    // asking for sessions, which would answer 503.
    handleVideoTranscodeOffer({ enabled: false, canStart: false, sessions: [] });
    return;
  }
  try {
    const status = await getTranscodeSessions();
    if (state.req.path !== expectedPath) {
      return;
    }
    handleVideoTranscodeOffer(normalizeTranscodeSessionStatus(status));
  } catch (err) {
    console.warn('Failed to check transcode for unsupported format:', err);
    handleVideoTranscodeOffer({ enabled: false, canStart: false, sessions: [] });
  }
}

function disposeTranscodePlaybackController({ stopSession = true } = {}) {
  if (!transcodePlaybackController.value) {
    return;
  }
  transcodePlaybackController.value.dispose({ stopSession });
  transcodePlaybackController.value = null;
}

/** plyrViewer failed native playback or detected an unsupported container. */
function handleVideoTranscodeOffer(status) {
  if (previewType.value !== 'video' || getters.isShare()) {
    return;
  }
  disposeTranscodePlaybackController({ stopSession: true });
  status = normalizeTranscodeSessionStatus(status);
  let mode = 'offer';
  if (status.enabled === false) {
    mode = 'unsupported';
  } else if (!status.canStart) {
    if (status.blockReason === 'user_limit') {
      mode = 'user_limit';
    } else if (status.blockReason === 'global_limit') {
      mode = 'system_limit';
    }
  }
  transcodePlaybackActive.value = false;
  videoTranscodeOffer.value = {
    mode,
    sessions: status.sessions || [],
    systemLimit: status.globalLimit,
    userLimit: status.userLimit,
  };
  if (mode === 'offer') {
    clearTranscodeFromUrl();
  }
}

function normalizeTranscodeSessionStatus(status) {
  if (!status || status.canStart || status.blockReason !== 'user_limit') {
    return status;
  }
  const sameFileActive = (status.sessions || []).some(
    (session) => session.source === state.req.source && session.path === state.req.path,
  );
  if (!sameFileActive) {
    return status;
  }
  return { ...status, canStart: true, blockReason: '' };
}

async function startVideoTranscode() {
  if (transcodePlaybackActive.value) {
    videoTranscodeOffer.value = null;
    return;
  }
  try {
    let status = await getTranscodeSessions();
    status = normalizeTranscodeSessionStatus(status);
    if (!status.canStart) {
      handleVideoTranscodeOffer(status);
      return;
    }
    if (!transcodePlaybackController.value || transcodePlaybackController.value.disposed) {
      transcodePlaybackController.value = new TranscodePlaybackController();
    }
    // Pressing the offer button is a user gesture, so start playback right away
    // instead of mounting the viewer paused.
    playbackStarted.value = true;
    videoTranscodeOffer.value = null;
    transcodePlaybackActive.value = true;
  } catch (err) {
    console.error('Failed to verify transcode availability:', err);
  }
}

watch(req, async () => {
  await loadPreviewForReq();
}, { immediate: true });

onMounted(() => {
  window.addEventListener("keydown", keyEvent);
});

onBeforeUnmount(() => {
  window.removeEventListener("keydown", keyEvent);
  playerRef.value?.destroyPlyr?.();
  disposeTranscodePlaybackController();
  // Clear navigation state when leaving preview
  mutations.clearNavigation();
});
</script>

<style scoped>
/* Loading overlay for navigation transitions */
.transition-loading {
  position: fixed;
  inset: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  background: var(--background);
  z-index: 10000;
  transition: opacity 0.1s ease;
}

.transition-loading .spinner {
  width: 70px;
  text-align: center;
}

.transition-loading .spinner>div {
  width: 18px;
  height: 18px;
  background-color: var(--textPrimary);
  border-radius: 100%;
  display: inline-block;
  animation: sk-bouncedelay 1.4s infinite ease-in-out both;
}

@keyframes sk-bouncedelay {
  0%, 80%, 100% {
    transform: scale(0);
  }
  40% {
    transform: scale(1.0);
  }
}

.preview.transitioning {
  opacity: 0.3;
  pointer-events: none;
}

.pdf-wrapper {
  position: relative;
  width: 100%;
  height: 100%;
}

.pdf-wrapper .pdf {
  width: 100%;
  height: 100%;
  border: 0;
}

.preview-buttons {
  display: flex;
  flex-direction: row;
  gap: var(--space-4);
}

.av-preview-wrap {
  width: 100%;
  height: 100%;
  min-height: 12rem;
}

.av-preview-loading {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 100%;
  min-height: 12rem;
}

.transcode-offer-message {
  margin: var(--space-4) 0;
  text-align: center;
}

.transcode-session-list {
  list-style: none;
  padding: 0;
  margin: 0 0 var(--space-4);
  text-align: center;
}

.transcode-session-list li {
  margin: var(--space-1) 0;
}

.transcode-session-source {
  opacity: 0.7;
}
</style>
