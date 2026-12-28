<template>
  <div class="plyr-viewer">
    <!-- Audio with plyr -->
    <div
      v-if="previewType === 'audio'"
      ref="audioPlayerGestureRoot"
      class="audio-player-container audio-player-container--plyr-gestures"
      :class="{ 'audio-player-container--lyrics-open': isMobile && showMobileLyrics && lyrics.length }"
    >
      <!-- Desktop panel button, will auto‑hide only when panel is closed -->
      <FloatingActionButton
        v-if="previewType === 'audio' && !isMobile"
        :icon="showDesktopPanel ? 'close' : 'queue_music'"
        :badge="!showDesktopPanel ? queueCount : null"
        :auto-hide="!showDesktopPanel"
        :offset="{ zIndex: '9999' }"
        @press="showDesktopPanel = !showDesktopPanel"
        :label="desktopPanelToggleLabel"
      />

      <!-- Two‑column layout -->
        <div class="audio-player-content" :class="{ 'panel-open': !isMobile && showDesktopPanel }" >
        <!-- Left column: art + meta -->
        <div class="audio-left-column">
          <!-- Album art with a generic icon if no image/metadata -->
          <div class="album-art-container"
              :class="{ 'no-artwork': !artworkUrl }"
              :style="{
                width: `${displayArtSize}em`,
                maxWidth: '100%',
                aspectRatio: '1 / 1'
              }"
              @mouseenter="onAlbumArtHover"
              @mouseleave="onAlbumArtLeave"
              @wheel="onAlbumArtScroll">
            <img class="no-select album-art" v-if="artworkUrl" :src="artworkUrl" :alt="metadata.album || 'Album art'" />
            <div v-else class="album-art-fallback">
              <i class="material-symbols">music_note</i>
            </div>
          </div>

          <!-- Metadata info -->
          <div class="audio-metadata" v-if="metadata">
            <div class="audio-title">
              {{ metadata.title }}
            </div>
            <div class="audio-artist" v-if="metadata.artist">
              {{ formattedArtist }}
            </div>
            <div class="audio-album" v-if="metadata.album">
              {{ metadata.album }}
            </div>
            <div class="audio-year" v-if="metadata.album">
              {{ metadata.year }}
              <span class="filetype-badge">{{ filetype }}</span>
            </div>
          </div>
        </div>

        <!-- Right column: panel with Queue & Lyrics tabs (desktop) -->
        <Transition name="panel-slide">
          <AudioPanel
            v-if="!isMobile && showDesktopPanel"
            :lyrics="lyrics"
            :lyrics-meta="lyricsMeta"
            :active-lyric-index="activeLyricIndex"
            :active-word-index="activeWordIndex"
            :player="player"
            :audio-context="audioContext"
            :audio-source="audioSource"
            class="lyrics-panel"
            @seek="seekToLyric"
            @needs-audio-graph="setupAudioVisualizer"
          />
        </Transition>
      </div>

      <!-- Mobile inline lyrics -->
      <div v-if="isMobile && showMobileLyrics && lyrics.length" class="lyrics-mobile">
        <!-- Scrollable area -->
        <div class="lyrics-mobile-scrollable" ref="lyricsMobileScrollable">
          <p v-if="lyricsMeta" class="lyrics-meta-header" aria-hidden="true">{{ lyricsMeta }}</p>
          <p
            v-for="(line, i) in lyrics"
            :key="i"
            :class="{ active: syncedLyrics && lyrics[i].timestamp === lyrics[activeLyricIndex]?.timestamp }"
            class="lyric-line"
            @click.stop="syncedLyrics && seekToLyric(line.timestamp)"
            tabindex="0"
            role="button"
            :aria-label="syncedLyrics ? `Seek to ${line.text}` : undefined"
          >
            <template v-if="i === activeLyricIndex && line.words && line.words.length">
              <span
                v-for="(word, w) in line.words"
                :key="w"
                class="lyric-word"
                :class="{ sung: w <= activeWordIndex, current: w === activeWordIndex }"
              >{{ word.text }}&nbsp;</span>
            </template>
            <template v-else>{{ line.text }}</template>
          </p>
        </div>
      </div>

      <!-- Audio controls -->
      <div class="audio-controls-container">
        <div class="plyr-audio-container">
          <audio :src="raw" :type="req.type" :autoplay="shouldAutoplay" @play="handlePlay" ref="audioElement"></audio>
        </div>
      </div>

      <!-- Double‑tap / seek feedback overlay -->
      <div
        class="video-skip-feedback-layer"
        :class="{
          'video-skip-feedback-layer--visible': skipFeedbackVisible,
          'video-skip-feedback-layer--left': skipFeedbackSide === 'left',
          'video-skip-feedback-layer--right': skipFeedbackSide === 'right',
        }"
        aria-hidden="true"
      >
        <i :key="skipFeedbackKey" class="material-symbols video-skip-feedback-layer__icon">{{ skipFeedbackIcon }}</i>
      </div>
    </div>

    <!-- Video with plyr -->
    <div
      v-else-if="previewType === 'video'"
      class="video-player-container"
      :class="{
        'no-captions': !hasSubtitles,
        'video-player-container--transcode-switching': transcodeSwitchInProgress,
      }"
    >
      <div class="plyr-video-container">
        <video
          ref="videoElement"
          :type="req.type"
          :src="nativeVideoSrc"
          :poster="artworkUrl"
          :autoplay="videoElementAutoplay"
          @play="handlePlay"
          @error="onVideoPlaybackError"
          @loadedmetadata="onVideoLoadedMetadata"
          playsinline
        >
          <track kind="captions" v-for="(sub, index) in subtitlesList" :key="index" :src="sub.src"
            :label="sub.name || subtitleTrackLabel(sub)" :srclang="sub.srclang || sub.language" />
        </video>
      </div>
      <div
        v-if="videoPlaybackLoading || transcodeSwitchInProgress"
        class="video-loading-overlay"
        :class="{ 'video-loading-overlay--blocking': transcodeSwitchInProgress }"
        :aria-label="transcodeSwitchInProgress ? t('player.transcodeLoading') : undefined"
        aria-hidden="true"
        aria-busy="true"
      >
        <LoadingSpinner size="large" />
      </div>
      <div
        class="video-skip-feedback-layer"
        :class="{
          'video-skip-feedback-layer--visible': skipFeedbackVisible,
          'video-skip-feedback-layer--left': skipFeedbackSide === 'left',
          'video-skip-feedback-layer--right': skipFeedbackSide === 'right',
        }"
        aria-hidden="true"
      >
        <i :key="skipFeedbackKey" class="material-symbols video-skip-feedback-layer__icon">{{ skipFeedbackIcon }}</i>
      </div>
    </div>

    <!-- Right detection zone – always for video/mobile audio queue button & desktop panel toggle -->
    <FloatingActionButton
      v-if="showQueueButton"
      icon="queue_music"
      :badge="queueCount"
      group="plyr-controls"
      @press="showQueuePrompt"
      :label="queueButtonLabel"
    />

    <!-- Lyrics button (left side) – only on mobile when lyrics exist -->
    <FloatingActionButton
      v-if="isMobile && lyrics.length"
      icon="lyrics"
      position="top-left"
      zone-height="8.5em"
      group="plyr-controls"
      @press="showMobileLyrics = !showMobileLyrics"
      :label="lyricsToggleLabel"
    />

    <!-- Lyrics scroll lock (mobile, bottom‑right) – visible while lyrics overlay is open -->
    <FloatingActionButton
      v-if="isMobile && previewType === 'audio' && showMobileLyrics && lyrics.length && syncedLyrics"
      icon="lock"
      :icon-outlined="mobileLyricsScrollLocked"
      position="bottom-right"
      size="small"
      :offset="{ bottom: 'calc(env(safe-area-inset-bottom, 0px) + 6rem)' }"
      :auto-hide="false"
      @press="mobileLyricsScrollLocked = !mobileLyricsScrollLocked"
      :label="mobileLyricsLockToggleLabel"
    />

    <!-- Toast when you change playback modes in the media player -->
    <div :class="['playback-toast', toastVisible ? 'visible' : '']">
      <!-- Loop icon for "single playback", "loop single file" and "loop all files" -->
      <i class="material-symbols">{{ toastIcon }}</i>
      <span>{{ playbackModeMessage }}</span>

      <!-- Status indicator for loop -->
      <span v-if="toastType === 'loop'" :class="[
          'status-indicator', loop !== 'off' ? 'status-on' : 'status-off',]"></span>
    </div>
    <!-- Speed toast (long-press) -->
    <div v-if="speedToastVisible" class="playback-toast visible">
      <i class="material-symbols">speed</i>
      <span>{{ speedToastMessage }}</span>
    </div>
  </div>
</template>

<script>
const PLYR_CAPTION_SIZE_IDS = ['small', 'medium', 'large', 'xlarge'];

/** Same localStorage key Plyr uses for `captions`, `language`, etc. (see Plyr defaults `storage.key`). */
const PLYR_LOCALSTORAGE_KEY = 'plyr';

/** Custom field inside Plyr’s JSON blob so caption size travels with other Plyr prefs. */
const PLYR_CAPTION_SIZE_FIELD = 'captionSize';

let pendingFullscreenResume = false;

let pendingPipResume = false;

let pendingResumeTimestamp = 0;

let mediaSessionOwner = 0;

/**
 * Percent-decode a route path, tolerating malformed escapes. Vue Router and
 * buildItemUrl do not always encode the same characters (spaces, quotes,
 * parentheses), so route-leave checks compare both forms.
 */
function decodePathSafely(path) {
  try {
    return decodeURI(path);
  } catch (_) {
    return path;
  }
}
</script>

<script setup vapor>
import { computed, nextTick, onBeforeUnmount, onMounted, ref, useTemplateRef, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useI18n } from "@/i18n/index.ts";
import Plyr from 'plyr';
import {
  buildPlaybackQueue,
  navigatePlaybackQueue,
  getEndOfMediaAction,
  getNextItem,
  cyclePlaybackModes as cyclePlaybackModesUtil,
  toggleSingleLoop as toggleSingleLoopUtil,
  clearPlaybackQueue,
  getModeLabel,
  getModeIcon,
  getLoopLabel,
  getLoopIcon,
  formatArtist
} from '@/utils/playbackQueue.js';
import { getTypeFromMime } from '@/utils/files.js';
import { buildItemUrl, removeTrailingSlash } from '@/utils/url.js';
import AudioPanel from "@/components/files/AudioPanel.vue";
import { getters, mutations, state } from "@/store/index.ts";
import { getObjectProperty } from '@/utils/object.js';
import { globalVars } from "@/utils/constants.ts";
import { getSubtitleFormatExtension } from "@/utils/subtitles.js";
import { getPreviewURL, getPreviewURLPublic } from "@/api/resources.js";
import {
  blockPlyrSeekOnInput,
  enablePlyrSeekOnRelease,
} from "@/plyr/plyrSeekOnRelease.js";
import { enablePlyrScrubPreview } from "@/plyr/plyrScrubPreview.js";
import { enablePlyrVideoLoadingIndicator } from "@/plyr/plyrVideoLoading.js";
import { enableOverlaidHintController } from "@/plyr/overlaidHintController.js";
import {
  appendMediaFragment,
  clearPendingInlineResumeFor,
  exitPictureInPictureProgrammatically,
  getPendingInlineResume,
  hasActiveSession as hasActivePipSession,
  initPipSession,
  isPipBlockedForPreview,
  onPendingInlineResume,
  onPipAvailabilityChange,
  pendingMatchesPreview,
  registerSession as registerPipSession,
  resolvePipMediaKey,
  setPendingInlineResume,
  shouldDeferVideoStreamAttach,
  takeSessionSnapshot,
} from '@/plyr/pipSession.js';
import LoadingSpinner from '@/components/LoadingSpinner.vue';
import FloatingActionButton from '@/components/settings/FloatingActionButton.vue';
import {
  parseTranscodeModeFromQuery,
  buildPlaybackQueryPatch,
  playbackQueryChanged,
} from "@/utils/playbackQuery.js";
import {
  resolveTranscodeModeForPlayback,
  savePreferredTranscodeMode,
} from '@/utils/transcodePreference.js';
import { createTranscodeClientId } from '@/plyr/transcodeSession.js';
import { TranscodePlaybackController } from '@/plyr/transcodePlaybackController.js';
import {
  TRANSCODE_MODES as PLYR_TRANSCODE_MODES,
  TRANSCODE_HLS_MODES as PLYR_TRANSCODE_HLS_MODES,
  normalizeTranscodeMode,
  normalizeTranscodeSessionStatus,
  isTranscodeHlsMode,
  isTranscodeAvailable,
} from '@/plyr/transcodeMode.js';
import { transcodeLog, transcodeWarn } from '@/plyr/transcodeDebug.js';
import { isPlayBlockedError, primePlay } from '@/plyr/playbackIntent.js';
import { needsTranscodeFirst } from '@/utils/canBrowserPlayNative.js';
import { getTranscodeSessions } from '@/api/transcode.js';
import { getCachedViewToken } from '@/api/viewToken.js';
import { notify } from "@/notify/index.ts";
import { isInLeftNavTapZone, isInRightNavTapZone } from '@/utils/navigationEdgeZones.js';
import { zoneFromClientX } from '@/plyr/gestureZones.js';
import { ownsMediaSession as ownsMediaSessionSlot } from "@/utils/mediaSessionOwnership.js";

const props = defineProps({
  previewType: {
    type: String,
    required: true,
  },
  raw: {
    type: String,
    required: true,
  },
  subtitlesList: {
    type: Array,
    default: () => [],
  },
  lyrics: {
    type: Array,
    default: () => [],
  },
  req: {
    type: Object,
    required: true,
  },
  autoPlayEnabled: {
    type: Boolean,
    default: false,
  },
  listing: {
    type: Array,
    default: () => [],
  },
  startTranscode: {
    type: Boolean,
    default: false,
  },
  sharedTranscodePlayback: {
    type: Object,
    default: null,
  },
});

const emit = defineEmits({
  'playback-start': () => true,
  'navigate-previous': () => true,
  'navigate-next': () => true,
  'close-preview': () => true,
  'needs-transcode': () => true,
});

const { t } = useI18n();
const route = useRoute();
const router = useRouter();
const videoElement = useTemplateRef("videoElement");
const audioElement = useTemplateRef("audioElement");
const lyricsMobileScrollableRef = useTemplateRef("lyricsMobileScrollable");
const audioPlayerGestureRootRef = useTemplateRef("audioPlayerGestureRoot");

// Toast
const toastVisible = ref(false);
const toastTimeout = ref(null);
const toastType = ref('mode'); // 'mode' for the playback modes and 'loop'... for loop.
// Metadata & Art
const metadata = ref(null); // Null by default, will be loaded from the audio file.
const albumArtUrl = ref(null);
const albumArtSize = ref(Number.parseFloat(sessionStorage.getItem('plyrAlbumArtSize')) || 24);
const isHovering = ref(false); // Track hover state
// Lyrics
const activeLyricIndex = ref(-1);
const activeWordIndex = ref(-1);
const doubleTapSeekCleanup = ref(null);
const rewindForwardFeedback = ref(null);
const mobileLyricsScrollLocked = ref(false);
// Audio Visualizer
const audioContext = ref(null);
const audioSource = ref(null);
const audioGraphInitialized = ref(false);
// Playback settings
const playbackMenuInitialized = ref(false);
const loopMenuInitialized = ref(false);
const lastAppliedMode = ref(null);
const showDesktopPanel = ref(localStorage.getItem('plyrShowDesktopPanel') === '1');
const showMobileLyrics = ref(sessionStorage.getItem('plyrShowMobileLyrics') === '1');
const isFullscreen = ref(false);
// Gestures
const skipFeedbackVisible = ref(false);
const skipFeedbackSide = ref('left');
const skipFeedbackIcon = ref('replay_10');
const skipFeedbackKey = ref(0);
const skipFeedbackTimer = ref(null);
const skipNextTap = ref(false);
const skipNextTapTimer = ref(null); // Timer for clearing skipNextTap
const edgeTapLastTime = ref(0);
const edgeTapLastZone = ref(null);
const ignoreClickUntil = ref(0);
const hasStartedPlayback = ref(false);
const overlaidHintApi = ref(null);
const overlaidHintCleanup = ref(null);
// Plyr video: full-frame edge gestures
const videoEdgeKind = ref(null);
const videoEdgeStartX = ref(0);
const videoEdgeStartY = ref(0);
const videoEdgeDx = ref(0);
const videoEdgeDy = ref(0);
const videoDragOffsetX = ref(0);
const videoDragOffsetY = ref(0);
const videoGestureSnapBack = ref(false);
const videoEdgeMouseActive = ref(false);
const videoShowNavHint = ref(false);
const videoNavHintDir = ref('next');
const videoShowDismissHint = ref(false);
const videoDismissFlashActive = ref(false);
const videoEdgeHintPx = ref(44);
const videoEdgeCommitX = ref(130);
const videoEdgeCommitY = ref(110);
const videoEdgeRubberMax = ref(100);
const videoSwipeCleanup = ref(null);
/** When audio scrub/menu steals touchstart, ignore move/end for this touch id (Plyr has no video wrapper). */
const videoSwipeSuppressedTouchId = ref(null);
const videoDismissCloseTimer = ref(null);
const videoDismissHintTimer = ref(null);
// Long-press for 2x speed (only for touch)
const longPressTimer = ref(null);
const longPressPending = ref(false);
const longPressTriggered = ref(false);
const longPressPreviousSpeed = ref(1);
const speedToastVisible = ref(false);
const speedToastMessage = ref('');
// Plyr instance
const player = ref(null);
const captionSizeMenuInitialized = ref(false);
/** Native video: defer stream URL until play so opening preview does not range-fetch the file. */
const videoStreamAttached = ref(false);
const attachVideoStreamResume = ref(null);
const mediaSessionOwnerId = ref(0);
const nativePlayerPlay = ref(null);
/** Centered spinner while the video is loading or buffering. */
const videoPlaybackLoading = ref(false);
const seekOnReleaseCleanup = ref(null);
const scrubPreviewCleanup = ref(null);
const videoLoadingCleanup = ref(null);
const plyrTeardownDone = ref(false);
/** Inline resume after PiP handoff; applied when the video stream attaches. */
const inlineResumeSnapshot = ref(null);
/** Seek target passed via Media Fragments URI (#t=) when handing off from PiP. */
const pipHandoffSeekSeconds = ref(null);
const pipReadinessHandler = ref(null);
const pipAvailabilityCleanup = ref(null);
const pipPendingResumeCleanup = ref(null);
/** Source+path this instance mounted for; guards stale instances during route transitions. */
const mountedPreviewKey = ref(null);
const pipHandoffApplying = ref(false);
/** Keeps :src stable after PiP handoff so Vue does not rebind without #t=. */
const lockedNativeVideoSrc = ref(null);
const transcodePlayback = ref(null);
const transcodeClientId = ref(createTranscodeClientId());
const transcodeSwitchInProgress = ref(false);
const transcodeFallbackAttempted = ref(false);
const transcodeMode = ref('native');
const transcodeMenuInitialized = ref(false);
const transcodeModeButtons = ref(null);
const transcodeModeValueSpan = ref(null);
const playbackButtons = ref(null);
const playbackValueSpan = ref(null);
const captionSizeButtons = ref(null);
const captionSizeValueSpan = ref(null);
const loopButtons = ref(null);
const loopValueSpan = ref(null);
const transcodeOfferEmitted = ref(false);
const mountPlyrInProgress = ref(false);
/** Armed when autoplay is blocked so the next user gesture can resume playback. */
const resumeOnGestureArmed = ref(false);
const resumeOnGestureHandler = ref(null);

const routePath = computed(() => state.route.path);
const filetype = computed(() => getTypeFromMime(props.req.type || ''));
const formattedArtist = computed(() => formatArtist(metadata.value?.artist));
const desktopPanelToggleLabel = computed(() => showDesktopPanel.value ? t('player.closePanel') : t('player.openPanel'));
const queueButtonLabel = computed(() => t('player.QueueButtonHint'));
const lyricsToggleLabel = computed(() => t('player.toggleLyrics'));
const mobileLyricsLockToggleLabel = computed(() => mobileLyricsScrollLocked.value ? t('player.unlockLyrics') : t('player.lockLyrics'));

const showQueueButton = computed(() => {
  if (props.previewType === 'video') {
    return !isFullscreen.value;
  }
  return isMobile.value && props.previewType === 'audio';
});

const mobileLyricsActive = computed(() => isMobile.value && showMobileLyrics.value && props.lyrics.length > 0);

const displayArtSize = computed(() => {
  if (isMobile.value && showMobileLyrics.value && props.lyrics.length) {
    return 5;
  }
  return albumArtSize.value;
});

const queueCount = computed(() => state.playbackQueue.queue.length || 0);
const shouldTogglePlayPause = computed(() => state.playbackQueue.shouldTogglePlayPause || false);
const isPlaying = computed(() => state.playbackQueue.isPlaying || false);
const playbackQueue = computed(() => state.playbackQueue.queue);
const currentQueueIndex = computed(() => state.playbackQueue.currentIndex ?? -1);
const playbackMode = computed(() => state.playbackQueue.mode);
const loop = computed(() => state.playbackQueue.loop || 'off');

const playbackModeMessage = computed(() => {
  if (toastType.value === 'loop') {
    return getLoopLabel(loop.value);
  }
  if (toastType.value === 'cleared') {
    return t('player.queueCleared');
  }
  return getModeLabel(playbackMode.value);
});

const toastIcon = computed(() => {
  if (toastType.value === 'loop') {
    return getLoopIcon(loop.value);
  }
  if (toastType.value === 'cleared') {
    return 'delete';
  }
  return getModeIcon(playbackMode.value);
});

const hasSubtitles = computed(() => props.subtitlesList && props.subtitlesList.length > 0);

const mediaElement = computed(() => props.previewType === 'video'
  ? videoElement.value
  : audioElement.value);

const shouldAutoplay = computed(() => props.autoPlayEnabled || playbackQueue.value.length > 1);
const fileName = computed(() => props.req.name ? props.req.name.replace(/\.[^/.]+$/, "") : '');

const videoSwipeGesturesActive = computed(() => (props.previewType === 'video' || props.previewType === 'audio') &&
!!player.value && !mobileLyricsActive.value);

const videoNavigationGestureAllowed = computed(() => state.navigation.enabled && getters.currentPrompt() === null);

const hasVideoPreviousNav = computed(() => {
  if (getters.isPreviewPlaybackQueueNavMode()) {
    return videoNavigationGestureAllowed.value && getters.playbackQueueCanGoPrevious();
  }
  return videoNavigationGestureAllowed.value && state.navigation.previousLink !== '';
});

const hasVideoNextNav = computed(() => {
  if (getters.isPreviewPlaybackQueueNavMode()) {
    return videoNavigationGestureAllowed.value && getters.playbackQueueCanGoNext();
  }
  return videoNavigationGestureAllowed.value && state.navigation.nextLink !== '';
});

const isMobile = computed(() => getters.isMobile());
const syncedLyrics = computed(() => props.lyrics.length > 0 && !props.lyrics.every(line => line.timestamp === 0));

// "Title - Artist" shown above the lyrics from the [ti:] [ar:] tags on lyrics (if present)
const lyricsMeta = computed(() => {
  const lyricsTitle = props.lyrics?.lrcMeta?.title;
  const lyricsArtist = props.lyrics?.lrcMeta?.artist;
  if (lyricsTitle && lyricsArtist) return `${lyricsTitle} - ${lyricsArtist}`;
  return lyricsTitle || lyricsArtist || '';
});

const scrubPreviewEnabled = computed(() => props.previewType === 'video'
&& Boolean(props.req?.hasPreview)
&& getters.previewPerms().video);

const artworkUrl = computed(() => {
  if (albumArtUrl.value) return albumArtUrl.value;
  if (!scrubPreviewEnabled.value) return undefined;
  return getters.isShare()
    ? getPreviewURLPublic(props.req.path, 'original')
    : `${getPreviewURL(props.req.source, props.req.path, props.req.modified)}&size=original`;
});
const transcodeEnabled = computed(() => isTranscodeAvailable());
const transcodeActive = computed(() => transcodePlayback.value?.active === true);
const transcodeStartInProgress = computed(() => transcodePlayback.value?.startInProgress === true);

const transcodeMenuAvailable = computed(() => transcodeEnabled.value
&& props.previewType === 'video'
&& getters.isLoggedIn()
&& !getters.isShare());

const isTranscodePlaybackMode = computed(() => transcodeEnabled.value
&& PLYR_TRANSCODE_HLS_MODES.includes(transcodeMode.value));

const wantsTranscodePlayback = computed(() => props.previewType === 'video' && isTranscodePlaybackMode.value);

const formatNeedsTranscode = computed(() => {
  if (props.previewType !== 'video') {
    return false;
  }
  return needsTranscodeFirst(transcodeProbeParams());
});

const transcodeProfileOptions = computed(() => {
  const live = state.mediaSettings?.profiles;
  const configured = Array.isArray(live) ? live : PLYR_TRANSCODE_HLS_MODES;
  return configured.filter((id) => PLYR_TRANSCODE_HLS_MODES.includes(id));
});

const shouldProactivelyOfferTranscode = computed(() => {
  if (props.previewType !== 'video' || props.startTranscode) {
    return false;
  }
  if (isTranscodePlaybackMode.value || getters.isShare()) {
    return false;
  }
  return formatNeedsTranscode.value;
});

const plyrSettingsMenu = computed(() => {
  const base = ['captions', 'captionSize', 'quality', 'speed', 'playback', 'loop'];
  // Register the slot whenever authenticated video can show it later.
  // Plyr only builds settings panels at mount; applyCustomSettings toggles
  // visibility when media/live settings settle (e.g. after syncMediaSettings).
  if (props.previewType === 'video' && getters.isLoggedIn() && !getters.isShare()) {
    return [...base, 'transcodeMode'];
  }
  return base;
});

const nativeVideoSrc = computed(() => {
  if (props.previewType !== 'video' || transcodeActive.value || transcodeStartInProgress.value) {
    return null;
  }
  if (isTranscodeHlsMode(transcodeMode.value) || formatNeedsTranscode.value) {
    return null;
  }
  if (lockedNativeVideoSrc.value) {
    return lockedNativeVideoSrc.value;
  }
  if (shouldAttachVideoStream.value) {
    const handoffTime = pipHandoffSeekSeconds.value
      ?? inlineResumeSnapshot.value?.currentTime;
    return appendMediaFragment(props.raw, handoffTime);
  }
  return null;
});

const shouldAttachVideoStream = computed(() => {
  if (formatNeedsTranscode.value) {
    return false;
  }
  if (
    props.previewType === 'video'
    && shouldDeferVideoStreamAttach(props.req?.source, props.req?.path)
  ) {
    return false;
  }
  return videoStreamAttached.value || shouldAutoplay.value;
});

const pipHandoffShouldAutoplay = computed(() => {
  if (props.previewType !== 'video') {
    return false;
  }
  const snap = inlineResumeSnapshot.value;
  if (!snap && !pipHandoffSeekSeconds.value) {
    return false;
  }
  return snap?.wasPlaying !== false;
});

const videoElementAutoplay = computed(() => {
  if (props.previewType !== 'video') {
    return false;
  }
  if (isTranscodeHlsMode(transcodeMode.value) || transcodeStartInProgress.value) {
    return false;
  }
  if (formatNeedsTranscode.value) {
    return false;
  }
  if (shouldDeferVideoStreamAttach(props.req?.source, props.req?.path)) {
    return false;
  }
  if (pipHandoffShouldAutoplay.value) {
    return true;
  }
  if (inlineResumeSnapshot.value || pipHandoffSeekSeconds.value) {
    return false;
  }
  return shouldAutoplay.value;
});

/** Rewind / fast-forward in the control bar only on non-mobile (gestures stay as elsewhere). */
const plyrOptions = computed(() => {
  const controlsDesktop = [
    'play-large',
    'rewind',
    'play',
    'fast-forward',
    'progress',
    'current-time',
    'duration',
    'mute',
    'volume',
    'captions',
    'pip',
    'settings',
    'fullscreen',
  ];
  const controlsMobile = [
    'play-large',
    'play',
    'progress',
    'current-time',
    'duration',
    'mute',
    'volume',
    'captions',
    'pip',
    'settings',
    'fullscreen',
  ];
  return {
    controls: isMobile.value ? controlsMobile : controlsDesktop,
    settings: plyrSettingsMenu.value,
    i18n: {
      playback: t('player.playbackMode'),
      captionSize: t('player.captionSize'),
      loop: t('player.loop'),
      transcodeMode: t('general.transcode'),
    },
    speed: {
      selected: 1,
      options: [0.25, 0.5, 0.75, 1, 1.25, 1.5, 2],
    },
    disableContextMenu: true,
    seekTime: 10,
    hideControls: true,
    keyboard: { focused: true, global: true },
    tooltips: { controls: true, seek: !scrubPreviewEnabled.value },
    loop: { active: false },
    blankVideo: '',
    muted: false,
    autoplay: false,
    playsinline: true,
    clickToPlay: false, // we manage this ourselves with the gestures, plyr has a issue where this doesn't work in mobile.
    resetOnEnd: false,
    preload: 'none',
    fullscreen: {
      enabled: true,
      fallback: true,
      // iPhone Safari has no element Fullscreen API; only video.webkitEnterFullscreen() hides the browser UI.
      iosNative: true,
      container: '.plyr-viewer',
    },
    iconUrl: `${globalVars.baseURL}public/static/img/plyr.svg`,
    // Blob/async tracks need addtrack → captions.update; otherwise meta never fills and toggle CC throws (track undefined).
    // Do not call toggleCaptions() here — Plyr already applies `plyr` localStorage for captions on/off.
    captions: {
      active: false,
      language: 'auto',
      update: true,
    },
    listeners: {
      seek: blockPlyrSeekOnInput,
    },
  };
});

function onPageHide(event) {
  if (event.persisted) return;
  cleanupAudioVisualizer(); // to stop the visualizer when viewing another browser tab
  teardownTranscodePlayback({ stopSession: true, keepalive: true });
  stopMediaElement();
}

/** Plyr captions menu: show format only (e.g. `.srt`, `.ass`), not the video basename. */
function subtitleTrackLabel(sub) {
  const ext = getSubtitleFormatExtension(sub?.name || '');
  return ext || sub?.name || '';
}

function ownsMediaSession() {
  return ownsMediaSessionSlot(mediaSessionOwnerId.value, mediaSessionOwner);
}

function showQueuePrompt() {
  mutations.showPrompt({
    name: "PlaybackQueue",
  });
}

function setupMediaSession() {
  if (!('mediaSession' in navigator) || !player.value) return;
  mediaSessionOwnerId.value = ++mediaSessionOwner;
  // Create a fresh fallback URL with timestamp to prevent caching issues
  const fallbackIcon = globalVars.loginIcon;
  const timestamp = Date.now();
  const fallbackUrl = fallbackIcon.includes('?')
    ? `${fallbackIcon}&t=${timestamp}`
    : `${fallbackIcon}?t=${timestamp}`;
  // Video and audio uses the embedded artwork (if any), otherwise will fallback to the thumbnail/preview url.
  const artworkSrc = artworkUrl.value;
  const localMetadata = {
    title: metadata.value?.title || fileName.value,
    artist: metadata.value?.artist || globalVars.name || "Filebrowser Quantum",
    album: metadata.value?.album || "",
    // In current versions of Firefox the artwork will not work, seems that doesn't like blob URLs.
    // But testing in 149.0a1 (nightly builds), it seems to work, so this something that will solve over time :)
    artwork: [ { src: artworkSrc || fallbackUrl } ]
  };
  navigator.mediaSession.metadata = new MediaMetadata(localMetadata);
  // Setup handlers for the media session
  const actionHandlers = [
    ['play', () => player.value?.play()],
    ['pause', () => player.value?.pause()],
    ['seekbackward', (details) => player.value?.rewind(details.seekOffset || 10)],
    ['seekforward', (details) => player.value?.forward(details.seekOffset || 10)],
    ['seekto', (details) => {
      if (details.fastSeek && details.fastSeek === 'optional') return;
      player.value.currentTime = details.seekTime;
    }]
  ];
  for (const [action, handler] of actionHandlers) {
    try {
      navigator.mediaSession.setActionHandler(action, handler);
    } catch (e) {
      console.warn(`The media session action "${String(action)}" is not supported`, e);
    }
  }
  updateMediaSessionNavHandlers();
  updateMediaSessionPlaybackState();
}

function updateMediaSessionNavHandlers() {
  if (!('mediaSession' in navigator) || !ownsMediaSession()) return;
  const { queue, currentIndex, loop } = state.playbackQueue;
  const hasPrevious = queue.length > 1 && !!getNextItem(queue, currentIndex, loop, -1);
  const hasNext = queue.length > 1 && !!getNextItem(queue, currentIndex, loop, 1);
  try {
    navigator.mediaSession.setActionHandler(
      'previoustrack',
      hasPrevious ? () => playPrevious() : null
    );
  } catch (_e) { /*ignore*/ }
  try {
    navigator.mediaSession.setActionHandler(
      'nexttrack',
      hasNext ? () => playNext() : null
    );
  } catch (_e) { /*ignore*/ }
}

function onRateChange() {
  updateMediaSessionPlaybackState();
}

function updateMediaSessionPlaybackState() {
  if (!('mediaSession' in navigator)) return;
  if (!ownsMediaSession()) return;
  if (player.value) {
    navigator.mediaSession.playbackState = player.value.playing ? 'playing' : 'paused';
    // Update position state
    if (navigator.mediaSession.setPositionState) {
      navigator.mediaSession.setPositionState({
        duration: player.value.duration,
        playbackRate: player.value.speed || 1,
        position: player.value.currentTime,
      });
    }
  }
}

function clearMediaSession() {
  if (!('mediaSession' in navigator)) return;
  if (!ownsMediaSession()) return;
  // Clear metadata
  navigator.mediaSession.metadata = null;
  // Clear all action handlers
  const actions = [ 'play', 'pause', 'previoustrack', 'nexttrack', 'seekbackward', 'seekforward', 'seekto', 'stop' ];
  for (const action of actions) {
    navigator.mediaSession.setActionHandler(action, null);
  }
  // Clear position state
  if (navigator.mediaSession.setPositionState) {
    navigator.mediaSession.setPositionState(null);
  }
  // Reset playback state
  navigator.mediaSession.playbackState = 'none';
  mediaSessionOwnerId.value = 0;
}

function resetFilePlaybackState() {
  videoStreamAttached.value = false;
  pipHandoffSeekSeconds.value = null;
  lockedNativeVideoSrc.value = null;
  hasStartedPlayback.value = false;
  transcodeOfferEmitted.value = false;
  transcodeFallbackAttempted.value = false;
  overlaidHintApi.value?.reset();
}

function getActiveMediaElement() {
  return player.value?.media ?? mediaElement.value ?? null;
}

function isMediaInPictureInPicture(media = null) {
  const el = media ?? getActiveMediaElement();
  return Boolean(el && document.pictureInPictureElement === el);
}

function stopIfRouteLeftThisFile() {
  if (plyrTeardownDone.value) {
    return;
  }
  // Preview.close() clears state.req before navigating; fall back to the
  // file this instance mounted for so route changes still stop playback.
  const source = props.req?.source ?? mountedPreviewKey.value?.source;
  const path = props.req?.path ?? mountedPreviewKey.value?.path;
  if (!path) {
    destroyPlyr();
    return;
  }
  const expected = buildItemUrl(source, path);
  const current = state.route.path;
  const normalizedCurrent = removeTrailingSlash(current);
  const normalizedExpected = removeTrailingSlash(expected);
  if (
    normalizedCurrent === normalizedExpected
    || current === expected
    || current.startsWith(`${expected}#`)
  ) {
    return;
  }
  // Encoding differences must not look like a route change while the file
  // is still open, nor hide a real departure.
  if (
    decodePathSafely(normalizedCurrent) === decodePathSafely(normalizedExpected)
    || decodePathSafely(current).startsWith(`${decodePathSafely(expected)}#`)
  ) {
    return;
  }
  destroyPlyr();
}

function stopMediaElement(media = null) {
  const el = media ?? getActiveMediaElement();
  if (!el) {
    return;
  }
  clearAttachVideoStreamWait();
  try {
    el.pause();
  } catch (_) {
    // ignore
  }
  if (document.pictureInPictureElement === el) {
    void exitPictureInPictureProgrammatically();
  }
  el.removeAttribute('src');
  try {
    el.load();
  } catch (_) {
    // ignore
  }
}

function destroyPlyr() {
  if (plyrTeardownDone.value) {
    return;
  }
  plyrTeardownDone.value = true;
  cleanupAlbumArt();

  if (scrubPreviewCleanup.value) {
    scrubPreviewCleanup.value();
    scrubPreviewCleanup.value = null;
  }
  if (seekOnReleaseCleanup.value) {
    seekOnReleaseCleanup.value();
    seekOnReleaseCleanup.value = null;
  }
  if (videoLoadingCleanup.value) {
    videoLoadingCleanup.value();
    videoLoadingCleanup.value = null;
  }
  videoPlaybackLoading.value = false;
  teardownOverlaidHintController();
  teardownPipControlGuard();
  pipPendingResumeCleanup.value?.();
  pipPendingResumeCleanup.value = null;
  mountedPreviewKey.value = null;
  pipHandoffApplying.value = false;
  lockedNativeVideoSrc.value = null;
  const media = getActiveMediaElement();
  const inPip = isMediaInPictureInPicture(media);
  const isTransition = state.navigation.isTransitioning;
  const leavingInPip = inPip && props.req?.path;

  // Stop the element before controller/player teardown. Those paths can
  // throw or await, and a failure there must never leave audio playing on
  // an element that is about to be detached from the DOM.
  if (!leavingInPip && media) {
    stopMediaElement(media);
  }

  // Any deliberate teardown of this viewer (route leave, source swap, close)
  // must stop the server session. The only exemption is the PiP handoff,
  // which keeps hls.js + the session feeding the adopted element. This used
  // to pass stopSession:false while a transcode was active, so closing a
  // playing video only detached the client and left the session (and its
  // per-user slot) alive until the 15-90s janitor reclaim.
  teardownTranscodePlayback({
    stopSession: !leavingInPip,
    keepAlive: Boolean(leavingInPip),
  });
  if (!usesSharedTranscodePlayback()) {
    transcodePlayback.value = null;
  }
  disarmResumeOnNextGesture();

  if (player.value) {
    if (isTransition && !inPip) {
      pendingFullscreenResume = player.value.fullscreen?.active || false;
      pendingPipResume = false;
      pendingResumeTimestamp = Date.now();
    }
    if (nativePlayerPlay.value) {
      player.value.play = nativePlayerPlay.value;
      nativePlayerPlay.value = null;
    }
    teardownVideoSwipeGestures();
    teardownDoubleTapSeek();
    clearRewindForwardFeedback();
    cleanupAudioVisualizer();
    clearMediaSession();
    player.value.off();
    if (leavingInPip && media) {
      registerPipSession(media, {
        ...resolvePipMediaKey(props.req.source, props.req.path),
        wasInlineFullscreen: Boolean(player.value?.fullscreen?.active),
        wasPlaying: !media.paused,
      });
      player.value = null;
    } else {
      stopMediaElement(media);
      player.value.destroy();
      player.value = null;
      // hls.js can re-attach its MediaSource while Plyr tears down; stop the
      // element once more so no audio survives the unmount.
      stopMediaElement(media);
    }
  } else if (leavingInPip && media) {
    registerPipSession(media, {
      ...resolvePipMediaKey(props.req.source, props.req.path),
      wasInlineFullscreen: Boolean(player.value?.fullscreen?.active),
      wasPlaying: !media.paused,
    });
  } else if (!inPip) {
    stopMediaElement(media);
  }

  playbackMenuInitialized.value = false;
  captionSizeMenuInitialized.value = false;
  loopMenuInitialized.value = false;
  transcodeMenuInitialized.value = false;
  lastAppliedMode.value = null;
  playbackButtons.value = null;
  playbackValueSpan.value = null;
  captionSizeButtons.value = null;
  captionSizeValueSpan.value = null;
  transcodeModeButtons.value = null;
  transcodeModeValueSpan.value = null;
  loopButtons.value = null;
  loopValueSpan.value = null;
}

function cleanupAudioVisualizer() {
  if (audioSource.value) {
    try { audioSource.value.disconnect(); } catch (_) { /* ignore */ }
    audioSource.value = null;
  }
  if (audioContext.value) {
    const context = audioContext.value;
    try {
      const closed = context.close();
      if (closed?.catch) closed.catch(() => {});
    } catch (_) {
      /* ignore */
    }
    audioContext.value = null;
  }
  audioGraphInitialized.value = false;
}

function togglePlayPause() {
  if (plyrTeardownDone.value) {
    return;
  }
  if (player.value) {
    player.value.togglePlay();
    return;
  }
  const media = mediaElement.value;
  if (!media) return;
  if (media.paused) media.play(); else media.pause();
}

function handlePlay() {
  if (plyrTeardownDone.value) {
    return;
  }
  emit('playback-start');
  if (
    props.previewType === 'video'
    && isTranscodePlaybackMode.value
    && !transcodeActive.value
    && !transcodeStartInProgress.value
  ) {
    void startTranscodePlayback({ autoplay: true });
  }
  if (props.previewType === 'audio') {
    resumeAudioGraph();
  }
}

function ensurePlaybackModeApplied() {
  if (!player.value) return;
  try {
    const settingsMenu = player.value.elements.settings?.menu;
    const playbackBtn = player.value.elements.settings?.buttons?.playback;
    const captionSizeBtn = player.value.elements.settings?.buttons?.captionSize;
    const loopBtn = player.value.elements.settings?.buttons?.loop;
    const transcodeBtn = player.value.elements.settings?.buttons?.transcodeMode;
    const menuOpen =
      settingsMenu
      && settingsMenu.style.display !== 'none'
      && settingsMenu.getAttribute('hidden') === null;
    const needPlayback = playbackBtn && !playbackMenuInitialized.value;
    const needCaptionSize = captionSizeBtn && !captionSizeMenuInitialized.value;
    const needLoop = loopBtn && !loopMenuInitialized.value;
    const needTranscodeMode = transcodeBtn && !transcodeMenuInitialized.value;

    if (menuOpen || needPlayback || needCaptionSize || needLoop || needTranscodeMode) {
      applyCustomSettings(player.value);
    }
  } catch (error) {
    console.error('Error ensuring playback mode applied:', error);
  }
}

function getStoredCaptionSize() {
  try {
    const raw = localStorage.getItem(PLYR_LOCALSTORAGE_KEY);
    if (!raw) {
      return 'medium';
    }
    const data = JSON.parse(raw);
    const id = getObjectProperty(data, PLYR_CAPTION_SIZE_FIELD);
    if (id && PLYR_CAPTION_SIZE_IDS.includes(id)) {
      return id;
    }
  } catch {
    /* ignore */
  }
  return 'medium';
}

function setStoredCaptionSize(id) {
  if (!PLYR_CAPTION_SIZE_IDS.includes(id)) {
    return;
  }
  _mergePlyrStorage({ [PLYR_CAPTION_SIZE_FIELD]: id });
}

/** Merge into Plyr’s JSON store without clobbering `captions`, `language`, etc. */
function _mergePlyrStorage(partial) {
  try {
    let data = {};
    const raw = localStorage.getItem(PLYR_LOCALSTORAGE_KEY);
    if (raw) {
      data = JSON.parse(raw);
      if (typeof data !== 'object' || data === null) {
        data = {};
      }
    }
    Object.assign(data, partial);
    localStorage.setItem(PLYR_LOCALSTORAGE_KEY, JSON.stringify(data));
  } catch {
    /* ignore */
  }
}

function applyCaptionSizeClass() {
  if (!player.value?.elements?.container) {
    return;
  }
  const el = player.value.elements.container;
  for (const id of PLYR_CAPTION_SIZE_IDS) {
    el.classList.remove(`plyr-caption-size--${id}`);
  }
  el.classList.add(`plyr-caption-size--${getStoredCaptionSize()}`);
}

function syncCaptionSizeSettingsVisibility() {
  if (!player.value) {
    return;
  }
  const btn = player.value.elements.settings?.buttons?.captionSize;
  if (!btn) {
    return;
  }
  const visible = props.previewType === 'video' && hasSubtitles.value;
  if (visible) {
    btn.removeAttribute('hidden');
  } else {
    btn.setAttribute('hidden', '');
  }
}

function getCaptionSizeLabel(size) {
  switch (size) {
    case 'small': return 'Small';
    case 'medium': return 'Medium';
    case 'large': return 'Large';
    case 'xlarge': return 'Extra large';
    default: return 'Medium';
  }
}

function toggleSingleLoop() {
  const newLoop = toggleSingleLoopUtil(loop.value);
  mutations.setPlaybackQueue({
    queue: playbackQueue.value,
    currentIndex: currentQueueIndex.value,
    mode: playbackMode.value,
    loop: newLoop
  });
}

function handleKeydown(event) {
  if (event.repeat) return;
  if (event.ctrlKey || event.metaKey || event.altKey) return;
  const key = event.key.toLowerCase();
  const target = event.target;
  if (target && (target.tagName === 'INPUT' || target.tagName === 'TEXTAREA' || target.tagName === 'SELECT')) {
    return;
  }
  // Handle 'P' and 'L' keys for loop and change playback
  if (key === 'p' || key === 'l') {
    event.stopPropagation();
    event.preventDefault();
    if (key === 'p') cyclePlaybackModes();
    if (key === 'l') toggleSingleLoop();
    return;
  }
  // left/right arrows for seek feedback
  if (key === 'arrowleft' || key === 'arrowright') {
    if (!player.value) return;
    event.preventDefault();
    const rewind = key === 'arrowleft';
    flashSkipFeedback(rewind);
    return;
  }
  // "Q" key – open/close panel on desktop audio, queue prompt on vids
  if (key === 'q') {
    if (props.previewType === 'audio' && !isMobile.value) {
      event.stopPropagation();
      event.preventDefault();
      showDesktopPanel.value = !showDesktopPanel.value;
    } else if (state.prompts.length === 0) {
      event.stopPropagation();
      event.preventDefault();
      showQueuePrompt();
    }
  }
}

function cyclePlaybackModes() {
  cyclePlaybackModesUtil(playbackMode.value, {
    listing: props.listing,
    currentItem: props.req,
    isShare: getters.isShare()
  });
}

// Seek the player to the given timestamp (in milliseconds)
function seekToLyric(timestampMs) {
  if (!player.value) return;
  player.value.currentTime = timestampMs / 1000;
}

// Update active lyric line based on current player time.
function syncLyrics() {
  if (!props.lyrics.length || !syncedLyrics.value) return;
  const currentMs = player.value.currentTime * 1000;
  let idx = activeLyricIndex.value;
  if (idx > props.lyrics.length - 1) {
    idx = -1;
  }
  if (idx >= 0 && props.lyrics.at(idx)?.timestamp > currentMs) {
    idx = -1;
  }
  while (
    idx + 1 < props.lyrics.length &&
    props.lyrics.at(idx + 1).timestamp <= currentMs
  ) {
    idx++;
  }
  let first = idx;
  while (
    first > 0 &&
    props.lyrics.at(first - 1)?.timestamp === props.lyrics.at(idx)?.timestamp
  ) {
    first--;
  }
  if (first !== activeLyricIndex.value) {
    activeLyricIndex.value = first;
    activeWordIndex.value = -1;
  }
  syncActiveWord(currentMs);
}

// Update active word within the active lyric line (for elrc)
function syncActiveWord(currentMs) {
  const words = activeLyricIndex.value >= 0 ? props.lyrics.at(activeLyricIndex.value)?.words : null;
  if (!words?.length) {
    activeWordIndex.value = -1;
    return;
  }
  let idx = activeWordIndex.value;
  if (idx > words.length - 1) {
    idx = -1;
  }
  if (idx < 0 || words.at(idx)?.timestamp > currentMs) {
    idx = 0;
  }
  while (idx + 1 < words.length && words.at(idx + 1).timestamp <= currentMs) {
    idx++;
  }
  if (words.at(idx)?.timestamp > currentMs) {
    idx = -1;
  }
  if (idx !== activeWordIndex.value) {
    activeWordIndex.value = idx;
  }
}

function scrollMobileLyrics() {
  if (mobileLyricsScrollLocked.value) return;
  const el = lyricsMobileScrollableRef.value;
  if (!el) return;
  const active = el.querySelector('.lyric-line.active');
  if (active) active.scrollIntoView({ behavior: 'smooth', block: 'center' });
}

function showToast() {
  if (toastTimeout.value) {
    clearTimeout(toastTimeout.value);
  }
  toastVisible.value = true;
  toastTimeout.value = setTimeout(() => {
    toastVisible.value = false;
  }, 1500);
}

// Album art hover and scroll handlers
function onAlbumArtHover() {
  isHovering.value = true;
}

function onAlbumArtLeave() {
  isHovering.value = false;
}

function onAlbumArtScroll(event) {
  if (!isHovering.value) return;
  event.preventDefault();
  const scrollDelta = event.deltaY > 0 ? -5 : 5; // Scroll down decreases, scroll up increases
  const newSize = albumArtSize.value + scrollDelta;
  // Apply size constraints (minimum 10em, maximum 50em)
  albumArtSize.value = Math.max(10, Math.min(50, newSize));
}

// Load metadata from the backend response
function loadMediaMetadata() {
  const meta = props.req.metadata;
  metadata.value = {
    title: meta?.title || fileName.value, // Fallback to filename
    artist: meta?.artist || null,
    album: meta?.album || null,
    year: meta?.year || null,
  };
  if (!meta?.albumArt) return;
  // Base64 encoded art
  try {
    const bytes = Uint8Array.from(atob(meta.albumArt), (c) => c.charCodeAt(0));
    albumArtUrl.value = URL.createObjectURL(new Blob([bytes], { type: 'image/jpeg' }));
  } catch (error) {
    console.error("Failed to decode album art:", error);
    albumArtUrl.value = null;
  }
}

function cleanupAlbumArt() {
  if (typeof albumArtUrl.value === 'string' && albumArtUrl.value.startsWith('blob:')) {
    URL.revokeObjectURL(albumArtUrl.value);
  }
  albumArtUrl.value = null;
  metadata.value = null;
}

async function preparePlyrMount() {
  // Captions are optional. Initialize even if all subtitle requests fail;
  // the subtitlesList watcher updates Plyr when valid tracks arrive.
  void initializePlyr();
}

async function initializePlyr() {
  if (!mediaElement.value || player.value || plyrTeardownDone.value) {
    return;
  }
  await nextTick();
  if (!mediaElement.value || player.value || plyrTeardownDone.value) {
    return;
  }
  void mountPlyrPlayer();
}

function usesSharedTranscodePlayback() {
  return Boolean(
    props.sharedTranscodePlayback
    && transcodePlayback.value === props.sharedTranscodePlayback,
  );
}

function bindTranscodePlaybackController() {
  if (props.sharedTranscodePlayback && !props.sharedTranscodePlayback.disposed) {
    transcodePlayback.value = props.sharedTranscodePlayback;
    return;
  }
  if (!transcodePlayback.value || transcodePlayback.value.disposed) {
    transcodePlayback.value = new TranscodePlaybackController();
  }
}

async function mountPlyrPlayer() {
  if (!mediaElement.value || player.value || mountPlyrInProgress.value || plyrTeardownDone.value) {
    return;
  }
  mountPlyrInProgress.value = true;
  try {
    bindTranscodePlaybackController();
    mountedPreviewKey.value = resolvePipMediaKey(props.req?.source, props.req?.path);
    pipHandoffApplying.value = false;
    initTranscodeModeFromRoute();
    await stripPlaybackTimeFromUrl();
    await reconcilePipSessionOnMount();
    if (!mediaElement.value || plyrTeardownDone.value || player.value) {
      return;
    }
    if (
      props.previewType === 'video'
      && !props.startTranscode
      && !wantsTranscodePlayback.value
      && shouldProactivelyOfferTranscode.value
    ) {
      await offerTranscodePlayback();
      if (!mediaElement.value || plyrTeardownDone.value || player.value) {
        return;
      }
    }
    player.value = new Plyr(mediaElement.value, plyrOptions.value);
    if (props.previewType === 'video' && !shouldAttachVideoStream.value) {
      nativePlayerPlay.value = player.value.play.bind(player.value);
      player.value.play = () => {
        if (!videoStreamAttached.value) {
          attachVideoStreamAndPlay();
          return Promise.resolve();
        }
        return nativePlayerPlay.value();
      };
    }
    setupMediaSession();
    setupPlyrEvents();
    if (props.previewType === 'video') {
      setupPipControlGuard();
      pipPendingResumeCleanup.value = onPendingInlineResume((snapshot) => {
        if (!mountedPreviewMatchesPending(snapshot)) {
          return;
        }
        resumePlaybackAfterNavigation();
      });
    }
    seekOnReleaseCleanup.value = enablePlyrSeekOnRelease(player.value);
    setupScrubPreview();
    setupVideoLoadingIndicator();
    if (props.previewType === 'video' && (props.startTranscode || (wantsTranscodePlayback.value && !shouldProactivelyOfferTranscode.value))) {
      await startTranscodePlayback({
        autoplay: shouldAutoplay.value,
      });
    }
    resumePlaybackAfterNavigation();
  } finally {
    mountPlyrInProgress.value = false;
  }
}

function applyInlineResumeSeek(el, snapshot, onDone) {
  if (!el || !snapshot) {
    onDone?.();
    return;
  }
  const targetTime = Number.isFinite(snapshot.currentTime) ? snapshot.currentTime : 0;
  let finished = false;
  let handoffCompleted = false;
  const completeHandoff = () => {
    if (handoffCompleted) {
      return;
    }
    handoffCompleted = true;
    if (snapshot.wasFullscreen) {
      player.value?.fullscreen?.enter();
    }
    if (snapshot.wasPlaying !== false) {
      attemptPipHandoffPlay(el, snapshot);
    }
    const boundSrc = el.currentSrc || el.getAttribute('src');
    if (boundSrc) {
      lockedNativeVideoSrc.value = boundSrc;
    }
    inlineResumeSnapshot.value = null;
    pipHandoffSeekSeconds.value = null;
    pipHandoffApplying.value = false;
    clearPendingInlineResumeFor(snapshot.source, snapshot.path);
    onDone?.();
  };
  const finish = () => {
    if (finished) {
      return;
    }
    finished = true;
    if (snapshot.wasPlaying !== false && el.readyState < HTMLMediaElement.HAVE_FUTURE_DATA) {
      el.addEventListener('canplay', () => completeHandoff(), { once: true });
      window.setTimeout(() => completeHandoff(), 8000);
    } else {
      completeHandoff();
    }
  };
  const readTime = () => player.value?.currentTime ?? el.currentTime;
  const writeTime = (time) => {
    if (player.value) {
      player.value.currentTime = time;
    } else {
      el.currentTime = time;
    }
  };
  const nearTarget = () => targetTime <= 0 || Math.abs(readTime() - targetTime) <= 1.5;
  const seek = () => {
    if (targetTime <= 0) {
      finish();
      return;
    }
    if (nearTarget()) {
      finish();
      return;
    }
    try {
      writeTime(targetTime);
    } catch (_) {
      finish();
      return;
    }
    const onSeeked = () => {
      if (nearTarget()) {
        finish();
        return;
      }
      el.addEventListener('canplay', () => {
        try {
          writeTime(targetTime);
        } catch (_) {
          finish();
          return;
        }
        el.addEventListener('seeked', () => {
          if (nearTarget()) {
            finish();
          }
        }, { once: true });
      }, { once: true });
    };
    el.addEventListener('seeked', onSeeked, { once: true });
    window.setTimeout(() => {
      if (!finished && nearTarget()) {
        finish();
      }
    }, 5000);
  };
  const whenSeekable = () => {
    if (nearTarget()) {
      finish();
      return;
    }
    if (el.readyState >= HTMLMediaElement.HAVE_FUTURE_DATA) {
      seek();
      return;
    }
    el.addEventListener('canplay', seek, { once: true });
  };
  if (el.readyState >= HTMLMediaElement.HAVE_METADATA) {
    whenSeekable();
  } else {
    el.addEventListener('loadedmetadata', whenSeekable, { once: true });
  }
}

async function attachVideoStreamAndPlay() {
  if (plyrTeardownDone.value || videoStreamAttached.value || props.previewType !== 'video' || !props.raw) {
    if (inlineResumeSnapshot.value) {
      pipHandoffApplying.value = false;
    }
    return;
  }
  videoStreamAttached.value = true;
  videoLoadingCleanup.value?.expectPlayback?.();
  await nextTick();
  await nextTick();
  if (plyrTeardownDone.value || !mediaElement.value) {
    return;
  }
  const el = mediaElement.value;
  if (!el) {
    return;
  }
  const snap = inlineResumeSnapshot.value;
  const handoffTime = snap?.currentTime ?? pipHandoffSeekSeconds.value;
  const streamUrl = appendMediaFragment(props.raw, handoffTime);
  if (streamUrl && !el.getAttribute('src')) {
    el.setAttribute('src', streamUrl);
    lockedNativeVideoSrc.value = streamUrl;
    if (snap?.wasPlaying !== false) {
      el.autoplay = true;
    }
  }
  if (snap?.wasPlaying !== false) {
    const onCanPlay = () => attemptPipHandoffPlay(el, snap);
    if (el.readyState >= HTMLMediaElement.HAVE_FUTURE_DATA) {
      onCanPlay();
    } else {
      el.addEventListener('canplay', onCanPlay, { once: true });
    }
  }

  const startDefault = () => {
    clearAttachVideoStreamWait();
    if (plyrTeardownDone.value) {
      return;
    }
    void el.play().catch(() => {});
  };

  const startWithResume = () => {
    clearAttachVideoStreamWait();
    const onMeta = () => {
      applyInlineResumeSeek(el, snap);
    };
    if (el.readyState >= HTMLMediaElement.HAVE_METADATA) {
      onMeta();
    } else {
      el.addEventListener('loadedmetadata', onMeta, { once: true });
    }
  };

  const start = snap ? startWithResume : startDefault;
  attachVideoStreamResume.value = start;
  if (snap) {
    if (el.readyState >= HTMLMediaElement.HAVE_METADATA) {
      start();
    } else {
      el.addEventListener('loadedmetadata', start, { once: true });
    }
  } else {
    start();
  }
}

function clearAttachVideoStreamWait() {
  const el = mediaElement.value;
  if (el && attachVideoStreamResume.value) {
    el.removeEventListener('canplay', attachVideoStreamResume.value);
    el.removeEventListener('loadedmetadata', attachVideoStreamResume.value);
  }
  attachVideoStreamResume.value = null;
}

function resolveViewTokenForTranscode() {
  return props.req?.viewToken || getCachedViewToken(props.req?.source) || '';
}

function transcodeProbeParams() {
  const meta = props.req?.metadata || {};
  return {
    videoCodec: meta.videoCodec,
    audioCodec: meta.audioCodec,
    mimeType: props.req?.type,
    fileName: props.req?.name,
  };
}

function ensureTranscodePlaybackController() {
  bindTranscodePlaybackController();
  return transcodePlayback.value;
}

async function offerTranscodePlayback() {
  if (plyrTeardownDone.value || transcodeSwitchInProgress.value || isTranscodePlaybackMode.value) {
    return;
  }
  if (transcodeOfferEmitted.value) {
    return;
  }
  if (props.previewType !== 'video' || getters.isShare() || !formatNeedsTranscode.value) {
    return;
  }
  transcodeOfferEmitted.value = true;
  if (!transcodeEnabled.value) {
    // Transcoding is off on this server: show the unsupported notice without
    // asking for sessions, which would answer 503.
    emit('needs-transcode', { enabled: false, canStart: false, sessions: [] });
    return;
  }
  try {
    const status = await getTranscodeSessions();
    emit('needs-transcode', normalizeTranscodeSessionStatus(status, {
      source: props.req?.source,
      path: props.req?.path,
    }));
  } catch (err) {
    console.error('Failed to check transcode sessions:', err);
    emit('needs-transcode', { enabled: false, canStart: false, sessions: [] });
  }
}

function onVideoLoadedMetadata() {
  if (transcodeOfferEmitted.value || getters.isShare()) {
    return;
  }
  const video = mediaElement.value;
  if (!video || video.videoWidth > 0 || video.videoHeight > 0) {
    return;
  }
  if (!Number.isFinite(video.duration) || video.duration <= 0) {
    return;
  }
  void offerTranscodePlayback();
}

function syncPlyrAfterTranscodeReady() {
  if (!transcodeActive.value || !player.value) {
    return;
  }
  const video = player.value.media || mediaElement.value;
  if (!video) {
    return;
  }
  const container = player.value.elements?.container;
  if (container && video.videoWidth > 0 && video.videoHeight > 0) {
    container.style.aspectRatio = `${video.videoWidth} / ${video.videoHeight}`;
  }
  ensurePlaybackModeApplied();
}

function resumeTranscodePlayback() {
  const media = player.value?.media || mediaElement.value;
  // After teardown the element is an orphan unless it was handed to PiP;
  // a PiP-adopted element is intentionally alive and may still resume.
  if (plyrTeardownDone.value && !isMediaInPictureInPicture(media)) {
    return Promise.resolve();
  }
  transcodeLog('resumeTranscodePlayback', {
    playerPaused: player.value?.paused,
    mediaPaused: media?.paused,
    readyState: media?.readyState,
  });
  const playResult = player.value?.play ? player.value.play() : media?.play();
  return Promise.resolve(playResult).then(() => {
    transcodeLog('resumeTranscodePlayback play resolved');
  }).catch((playErr) => {
    transcodeWarn('player.play failed during transcode attach', {
      name: playErr?.name,
      message: playErr?.message,
    });
    if (isPlayBlockedError(playErr)) {
      armResumeOnNextGesture();
    }
    throw playErr;
  });
}

/**
 * Autoplay was blocked (Safari requires the play() call to come directly from
 * a gesture handler). Arm a one-shot resume so a single tap or keypress
 * anywhere restarts playback instead of the user hunting for the play button.
 */
function armResumeOnNextGesture() {
  if (resumeOnGestureArmed.value) {
    return;
  }
  resumeOnGestureArmed.value = true;
  const handler = () => {
    disarmResumeOnNextGesture();
    const media = player.value?.media || mediaElement.value;
    if (!transcodeActive.value || !media?.paused) {
      return;
    }
    transcodeLog('resuming transcode playback after user gesture');
    void resumeTranscodePlayback().catch(() => {});
  };
  resumeOnGestureHandler.value = handler;
  window.addEventListener('pointerdown', handler, { once: true, capture: true });
  window.addEventListener('keydown', handler, { once: true, capture: true });
}

function disarmResumeOnNextGesture() {
  const handler = resumeOnGestureHandler.value;
  resumeOnGestureArmed.value = false;
  resumeOnGestureHandler.value = null;
  if (!handler) {
    return;
  }
  window.removeEventListener('pointerdown', handler, { capture: true });
  window.removeEventListener('keydown', handler, { capture: true });
}

function syncTranscodePlaybackState() {
  if (plyrTeardownDone.value) {
    return;
  }
  mutations.setPlaybackState(true);
  emit('playback-start');
}

function initTranscodeModeFromRoute() {
  if (props.previewType !== 'video' || !transcodeEnabled.value) {
    transcodeMode.value = 'native';
    return;
  }
  if (props.startTranscode) {
    transcodeMode.value = resolveTranscodeModeForPlayback(route?.query);
    return;
  }
  if (needsTranscodeFirst(transcodeProbeParams())) {
    transcodeMode.value = 'native';
    return;
  }
  const urlTranscode = parseTranscodeModeFromQuery(route?.query);
  if (urlTranscode) {
    transcodeMode.value = urlTranscode;
    return;
  }
  transcodeMode.value = 'native';
}

function resolveActiveTranscodeMode() {
  const urlMode = parseTranscodeModeFromQuery(route?.query);
  if (urlMode) {
    return urlMode;
  }
  if (PLYR_TRANSCODE_HLS_MODES.includes(transcodeMode.value)) {
    return transcodeMode.value;
  }
  return resolveTranscodeModeForPlayback(route?.query);
}

async function resolveReuseSessionId() {
  if (!props.req?.source || !props.req?.path) {
    return undefined;
  }
  try {
    const status = await getTranscodeSessions();
    const sameFile = (status.sessions || []).filter(
      (session) => session.source === props.req?.source && session.path === props.req?.path,
    );
    // Prefer a live session so a completed cache entry for another profile
    // is not passed as replaceSessionId while an older profile is still active.
    const active = sameFile.find(
      (session) => session.state === 'starting' || session.state === 'running',
    );
    return active?.id ?? sameFile[0]?.id;
  } catch {
    return undefined;
  }
}

async function startTranscodePlayback({
      replaceSessionId,
      startSec,
      mode,
      autoplay,
      playPrime,
      manageSwitchState = true,
    } = {}) {
  if (plyrTeardownDone.value) {
    return;
  }
  transcodeLog('startTranscodePlayback called', {
    source: props.req?.source,
    path: props.req?.path,
    transcodeEnabled: transcodeEnabled.value,
    transcodeMode: transcodeMode.value,
    requestedMode: mode,
    hasPlayer: Boolean(player.value),
    replaceSessionId,
    startSec,
  });
  if (props.previewType !== 'video' || !props.req?.source || !props.req?.path || !transcodeEnabled.value) {
    transcodeWarn('startTranscodePlayback skipped — preconditions failed', {
      previewType: props.previewType,
      source: props.req?.source,
      path: props.req?.path,
      transcodeEnabled: transcodeEnabled.value,
    });
    return;
  }
  const activeMode = isTranscodeHlsMode(mode)
    ? normalizeTranscodeMode(mode)
    : resolveActiveTranscodeMode();
  if (!isTranscodeHlsMode(activeMode)) {
    transcodeWarn('startTranscodePlayback skipped — not an HLS mode', { activeMode });
    return;
  }
  const viewToken = resolveViewTokenForTranscode();
  if (!viewToken) {
    transcodeWarn('startTranscodePlayback skipped — missing view token');
    return;
  }
  const manageSwitch = manageSwitchState && !transcodeSwitchInProgress.value;
  if (manageSwitch) {
    transcodeSwitchInProgress.value = true;
  }
  const effectiveReplaceSessionId = replaceSessionId
    ?? transcodePlayback.value?.sessionController?.session?.id
    ?? await resolveReuseSessionId();
  const seekSec = startSec ?? player.value?.currentTime ?? 0;
  const shouldPlay = autoplay ?? shouldAutoplay.value;
  transcodeLog('startTranscodePlayback params', {
    activeMode,
    manageSwitch,
    shouldPlay,
    seekSec,
    hasPlayPrime: Boolean(playPrime),
    transcodeSwitchInProgress: transcodeSwitchInProgress.value,
  });

  try {
    transcodeLog('preparing video element for HLS', {
      replaceSessionId: effectiveReplaceSessionId,
      seekSec,
    });
    videoStreamAttached.value = true;
    transcodeMode.value = activeMode;
    lockedNativeVideoSrc.value = null;

    const startParams = {
      source: props.req.source,
      path: props.req.path,
      viewToken,
      mode: activeMode,
      clientId: transcodeClientId.value,
      replaceSessionId: effectiveReplaceSessionId,
      startSec: seekSec,
      playPrime,
      getVideoElement: () => player.value?.media || mediaElement.value,
      nextTick: () => nextTick(),
      shouldAutoplay: shouldPlay,
      onFirstBuffered: () => {
        transcodeLog('first HLS fragment buffered — starting playback');
        syncPlyrAfterTranscodeReady();
      },
      onResumePlayback: () => resumeTranscodePlayback(),
      onPlaybackStarted: () => syncTranscodePlaybackState(),
      onFatal: () => {
        notify.showError(t('player.transcodeFailed'));
      },
      onRecoverPlayback: async (ctx) => {
        transcodeLog('recovering transcode playback after HLS failure', {
          startSec: ctx?.startSec,
          sessionId: ctx?.sessionId,
        });
        await startTranscodePlayback({
          mode: ctx?.mode ?? resolveActiveTranscodeMode(),
          startSec: ctx?.startSec ?? player.value?.currentTime ?? 0,
          replaceSessionId: ctx?.sessionId,
          autoplay: ctx?.shouldAutoplay ?? shouldAutoplay.value,
          manageSwitchState: true,
          playPrime: ctx?.playPrime,
        });
        return true;
      },
      onCapacityStatus: (status) => {
        emit('needs-transcode', normalizeTranscodeSessionStatus(status, {
          source: props.req?.source,
          path: props.req?.path,
        }));
      },
      onShowError: (err) => {
        notify.showError(err?.message || t('player.transcodeFailed'));
      },
      onAttachNative: () => {
        if (!transcodeFallbackAttempted.value && !wantsTranscodePlayback.value) {
          attachVideoStreamAndPlay();
        }
      },
    };

    const result = await ensureTranscodePlaybackController().start(startParams);

    if (!result.ok && result.reason !== 'cancelled' && result.reason !== 'disposed' && result.reason !== 'recovered') {
      transcodeWarn('transcode playback did not start', { reason: result.reason });
      if (result.reason === 'error') {
        notify.showError(t('player.transcodeFailed'));
      }
    }

    if (result.reason === 'capacity' && isTranscodeHlsMode(transcodeMode.value)) {
      // Fall back fully: leaving transcodeMode on an HLS profile would make
      // the play event fired by attachVideoStreamAndPlay re-enter
      // startTranscodePlayback and spin on the 409 limit.
      transcodeMode.value = 'native';
      updateTranscodeModeMenuSelection();
      syncPlaybackUrl();
      await switchToNativePlayback();
      return;
    }
    if (result.ok) {
      updateTranscodeModeMenuSelection();
      syncPlaybackUrl({ transcodeMode: activeMode });
    }
  } finally {
    if (manageSwitch) {
      transcodeSwitchInProgress.value = false;
    }
  }
}

function teardownTranscodePlayback({ stopSession = false, keepAlive = false, keepalive = false } = {}) {
  if (!transcodePlayback.value || keepAlive) {
    return;
  }
  if (usesSharedTranscodePlayback()) {
    transcodePlayback.value.teardownLocal({ stopSession, keepalive });
    return;
  }
  transcodePlayback.value.dispose({ stopSession, keepalive });
}

function onVideoPlaybackError(event) {
  if (
    transcodeSwitchInProgress.value
    || transcodeStartInProgress.value
    || isTranscodePlaybackMode.value
  ) {
    return;
  }
  if (transcodeOfferEmitted.value || getters.isShare()) {
    return;
  }
  const code = event?.target?.error?.code;
  if (
    code !== MediaError.MEDIA_ERR_DECODE
    && code !== MediaError.MEDIA_ERR_SRC_NOT_SUPPORTED
  ) {
    return;
  }
  void offerTranscodePlayback();
}

async function stripPlaybackTimeFromUrl() {
  const nextQuery = buildPlaybackQueryPatch(route.query, { time: null });
  if (!playbackQueryChanged(route.query, nextQuery)) {
    return;
  }
  await router.replace({
    path: route.path,
    query: nextQuery,
    hash: route.hash,
  });
}

function syncPlaybackUrl({ transcodeMode: localTranscodeMode } = {}) {
  if (props.previewType !== 'video' && props.previewType !== 'audio') {
    return;
  }
  if (transcodeSwitchInProgress.value) {
    return;
  }
  const explicitMode = localTranscodeMode !== undefined;
  const resolvedMode = normalizeTranscodeMode(
    explicitMode ? localTranscodeMode : transcodeMode.value,
  );
  let modeForQuery = null;
  if (PLYR_TRANSCODE_HLS_MODES.includes(resolvedMode)) {
    if (explicitMode || transcodeActive.value) {
      modeForQuery = resolvedMode;
    }
  }
  const nextQuery = buildPlaybackQueryPatch(route.query, {
    time: null,
    transcodeMode: modeForQuery,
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

function getTranscodeModeLabel(mode) {
  switch (normalizeTranscodeMode(mode)) {
    case 'datasaver':
      return t('general.dataSaver');
    case 'balanced':
      return t('general.balanced');
    case 'quality':
      return t('general.quality');
    default:
      return t('general.off');
  }
}

function updateTranscodeModeMenuSelection() {
  if (!transcodeModeButtons.value) {
    return;
  }
  const label = getTranscodeModeLabel(transcodeMode.value);
  for (const btn of transcodeModeButtons.value) {
    btn.setAttribute('aria-checked', btn.getAttribute('value') === transcodeMode.value);
  }
  if (transcodeModeValueSpan.value) {
    // Only the profile name is shown; the resolved encoder/accel is a
    // backend/ops detail and does not belong in the player's profile picker.
    transcodeModeValueSpan.value.textContent = label;
  }
}

function setTranscodeModeMenuDisabled(disabled) {
  if (!transcodeModeButtons.value) {
    return;
  }
  for (const btn of transcodeModeButtons.value) {
    btn.disabled = disabled;
    if (disabled) {
      btn.setAttribute('aria-disabled', 'true');
    } else {
      btn.removeAttribute('aria-disabled');
    }
  }
}

async function switchToNativePlayback({ autoplay } = {}) {
  const currentTime = player.value?.currentTime ?? 0;
  const shouldPlay = autoplay ?? !!player.value?.playing;
  transcodeLog('switchToNativePlayback', { currentTime, shouldPlay });

  // Release the HLS source even when a shared controller owns it. hls.js
  // otherwise keeps its MediaSource attached to the element and the native
  // source never loads, leaving the player frozen on the last frame.
  const controller = transcodePlayback.value;
  if (controller) {
    if (usesSharedTranscodePlayback()) {
      controller.teardownLocal({ stopSession: true });
    } else {
      controller.dispose({ stopSession: true });
    }
  }
  lockedNativeVideoSrc.value = null;
  videoStreamAttached.value = false;
  // hls.js leaves its (now revoked) MediaSource blob URL on the element, and
  // attachVideoStreamAndPlay only binds when no src is present.
  const media = player.value?.media || mediaElement.value;
  if (media?.hasAttribute('src')) {
    media.removeAttribute('src');
  }
  await nextTick();

  // Restore the playhead through the inline-resume path, which waits for the
  // new source to report metadata before seeking. Setting currentTime any
  // earlier is discarded and playback restarts at 0:00.
  const canResume = Number.isFinite(currentTime) && currentTime > 0;
  if (canResume) {
    pipHandoffSeekSeconds.value = currentTime;
    inlineResumeSnapshot.value = {
      source: props.req?.source,
      path: props.req?.path,
      currentTime,
      wasPlaying: shouldPlay,
      wasFullscreen: false,
    };
  }

  await attachVideoStreamAndPlay();
  if (!canResume && shouldPlay && player.value) {
    await player.value.play().catch(() => {});
  }
}

async function switchTranscodeMode(mode, { playPrime } = {}) {
  mode = normalizeTranscodeMode(mode);
  if (!PLYR_TRANSCODE_MODES.includes(mode)) {
    return;
  }
  if (mode === transcodeMode.value || transcodeSwitchInProgress.value) {
    return;
  }
  const previousMode = transcodeMode.value;
  const wasPlaying = !!player.value?.playing;
  transcodeLog('switchTranscodeMode start', {
    mode,
    previousMode,
    wasPlaying,
    playerPaused: player.value?.paused,
    mediaPaused: (player.value?.media || mediaElement.value)?.paused,
    shouldAutoplay: shouldAutoplay.value,
    currentTime: player.value?.currentTime,
  });
  transcodeSwitchInProgress.value = true;
  // Capture before mode/teardown changes so same-file profile switches always
  // send replaceSessionId even if the controller is mid-start.
  const replaceSessionId = transcodePlayback.value?.sessionController?.session?.id
    ?? await resolveReuseSessionId();
  transcodeMode.value = mode;
  if (PLYR_TRANSCODE_HLS_MODES.includes(mode)) {
    savePreferredTranscodeMode(mode);
  }
  try {
    if (PLYR_TRANSCODE_HLS_MODES.includes(mode)) {
      await startTranscodePlayback({
        replaceSessionId,
        startSec: player.value?.currentTime ?? 0,
        mode,
        autoplay: wasPlaying || shouldAutoplay.value,
        playPrime: wasPlaying ? playPrime : null,
        manageSwitchState: false,
      });
    } else if (needsTranscodeFirst(transcodeProbeParams())) {
      transcodeOfferEmitted.value = false;
      if (!usesSharedTranscodePlayback()) {
        teardownTranscodePlayback({ stopSession: true });
      }
      try {
        const status = await getTranscodeSessions();
        emit('needs-transcode', normalizeTranscodeSessionStatus(status, {
          source: props.req?.source,
          path: props.req?.path,
        }));
      } catch (err) {
        console.error('Failed to check transcode sessions:', err);
      }
    } else {
      await switchToNativePlayback({ autoplay: wasPlaying || shouldAutoplay.value });
    }
    updateTranscodeModeMenuSelection();
  } catch (err) {
    console.error('Transcode mode switch failed:', err);
    transcodeMode.value = previousMode;
    updateTranscodeModeMenuSelection();
    if (previousMode === 'native') {
      await switchToNativePlayback();
    } else {
      await startTranscodePlayback({
        startSec: player.value?.currentTime ?? 0,
        manageSwitchState: false,
      });
    }
  } finally {
    transcodeSwitchInProgress.value = false;
    syncPlaybackUrl({ transcodeMode: transcodeMode.value });
    transcodeLog('switchTranscodeMode done', {
      mode: transcodeMode.value,
      transcodeActive: transcodeActive.value,
      playerPaused: player.value?.paused,
      mediaPaused: (player.value?.media || mediaElement.value)?.paused,
      videoPlaybackLoading: videoPlaybackLoading.value,
    });
  }
}

async function reconcilePipSessionOnMount() {
  if (!props.req?.path) {
    return;
  }
  if (hasActivePipSession(props.req.source, props.req.path)) {
    const snap = await takeSessionSnapshot(props.req.source, props.req.path);
    if (snap) {
      setPendingInlineResume({
        source: snap.source,
        path: snap.path,
        currentTime: snap.currentTime,
        wasPlaying: snap.wasPlaying,
        wasFullscreen: Boolean(snap.wasFullscreen),
        timestamp: Date.now(),
      });
    }
  }
}

function mountedPreviewMatchesPending(snapshot = getPendingInlineResume()) {
  if (!mountedPreviewKey.value || !snapshot) {
    return false;
  }
  return pendingMatchesPreview(mountedPreviewKey.value.source, mountedPreviewKey.value.path, snapshot);
}

function resumePlaybackAfterNavigation() {
  const pending = getPendingInlineResume();
  const inlineSnap = mountedPreviewMatchesPending(pending) ? pending : null;
  if (inlineSnap) {
    if (pipHandoffApplying.value) {
      return;
    }
    const isStale = Date.now() - inlineSnap.timestamp > 30000;
    if (!isStale) {
      applyInlineResume(inlineSnap);
    } else {
      clearPendingInlineResumeFor(props.req.source, props.req.path);
    }
    return;
  }

  const isStale = Date.now() - pendingResumeTimestamp > 3000;
  if (pendingFullscreenResume) {
    pendingFullscreenResume = false;
    if (!isStale) player.value.fullscreen?.enter();
  }
  if (pendingPipResume) {
    pendingPipResume = false;
    if (!isStale) {
      void requestPictureInPictureWhenReady();
    }
  }
}

function waitForMediaReady(el, minReadyState = HTMLMediaElement.HAVE_METADATA) {
  if (!el) {
    return Promise.resolve();
  }
  if (el.readyState >= minReadyState) {
    return Promise.resolve();
  }
  const event = minReadyState >= HTMLMediaElement.HAVE_FUTURE_DATA ? 'canplay' : 'loadedmetadata';
  return new Promise((resolve) => {
    el.addEventListener(event, () => resolve(), { once: true });
  });
}

async function requestPictureInPictureWhenReady() {
  if (plyrTeardownDone.value || isPipControlBlocked()) {
    return;
  }
  const el = mediaElement.value;
  if (!el?.requestPictureInPicture) {
    return;
  }
  if (!videoStreamAttached.value && props.previewType === 'video') {
    void attachVideoStreamAndPlay();
  }
  await waitForMediaReady(el, HTMLMediaElement.HAVE_METADATA);
  if (document.pictureInPictureElement === el) {
    return;
  }
  try {
    await el.requestPictureInPicture();
  } catch (_) {
    // ignore
  }
}

function isPipControlBlocked() {
  return isPipBlockedForPreview(props.req?.source, props.req?.path, mediaElement.value);
}

function syncPipControlAvailability() {
  const pipBtn = player.value?.elements?.buttons?.pip;
  if (!pipBtn || props.previewType !== 'video') {
    return;
  }
  const blocked = isPipControlBlocked();
  pipBtn.disabled = blocked;
  pipBtn.classList.toggle('plyr__control--disabled', blocked);
  pipBtn.setAttribute('aria-disabled', blocked ? 'true' : 'false');
}

function setupPipControlGuard() {
  teardownPipControlGuard();
  const pipBtn = player.value?.elements?.buttons?.pip;
  if (!pipBtn) {
    return;
  }
  syncPipControlAvailability();
  pipAvailabilityCleanup.value = onPipAvailabilityChange(() => {
    syncPipControlAvailability();
  });
  pipReadinessHandler.value = (event) => {
    if (isPipControlBlocked()) {
      event.preventDefault();
      event.stopImmediatePropagation();
      return;
    }
    const el = mediaElement.value;
    if (!el || el.readyState >= HTMLMediaElement.HAVE_METADATA) {
      return;
    }
    event.preventDefault();
    event.stopImmediatePropagation();
    void requestPictureInPictureWhenReady();
  };
  pipBtn.addEventListener('click', pipReadinessHandler.value, true);
}

function teardownPipControlGuard() {
  const pipBtn = player.value?.elements?.buttons?.pip;
  if (pipBtn && pipReadinessHandler.value) {
    pipBtn.removeEventListener('click', pipReadinessHandler.value, true);
  }
  pipReadinessHandler.value = null;
  pipAvailabilityCleanup.value?.();
  pipAvailabilityCleanup.value = null;
  if (pipBtn) {
    pipBtn.disabled = false;
    pipBtn.classList.remove('plyr__control--disabled');
    pipBtn.setAttribute('aria-disabled', 'false');
  }
}

function attemptPipHandoffPlay(el, snapshot) {
  if (plyrTeardownDone.value || !el || snapshot?.wasPlaying === false) {
    return;
  }
  const tryPlay = () => {
    if (plyrTeardownDone.value) {
      return;
    }
    const playCall = nativePlayerPlay.value
      ?? (() => player.value?.play?.() ?? el.play());
    void Promise.resolve(playCall()).then(() => {
      mutations.setPlaybackState(true);
      emit('playback-start');
    }).catch(() => {});
  };
  if (el.readyState >= HTMLMediaElement.HAVE_FUTURE_DATA && !el.paused) {
    return;
  }
  if (el.readyState >= HTMLMediaElement.HAVE_FUTURE_DATA) {
    tryPlay();
    return;
  }
  el.addEventListener('canplay', tryPlay, { once: true });
}

function applyInlineResume(snapshot) {
  const el = mediaElement.value;
  if (!el || !player.value) {
    return;
  }
  if (!mountedPreviewMatchesPending(snapshot)) {
    return;
  }
  if (!pendingMatchesPreview(mountedPreviewKey.value.source, mountedPreviewKey.value.path, snapshot)) {
    return;
  }
  if (pipHandoffApplying.value) {
    return;
  }
  pipHandoffApplying.value = true;
  if (props.previewType === 'video') {
    if (videoStreamAttached.value) {
      stopMediaElement(el);
      videoStreamAttached.value = false;
    }
    const seekSeconds = Number.isFinite(snapshot.currentTime) ? snapshot.currentTime : 0;
    pipHandoffSeekSeconds.value = seekSeconds > 0 ? seekSeconds : null;
    inlineResumeSnapshot.value = snapshot;
    void attachVideoStreamAndPlay();
    return;
  }
  applyInlineResumeSeek(el, snapshot);
}

function getPlaybackDuration() {
  const fromPlayer = player.value?.duration;
  if (Number.isFinite(fromPlayer) && fromPlayer > 0) {
    return fromPlayer;
  }
  const meta = props.req?.metadata?.duration;
  if (Number.isFinite(meta) && meta > 0) {
    return meta;
  }
  return 0;
}

function setupVideoLoadingIndicator() {
  if (props.previewType !== 'video' || !player.value) {
    return;
  }
  videoLoadingCleanup.value?.();
  videoLoadingCleanup.value = enablePlyrVideoLoadingIndicator(
    player.value,
    (loading) => {
      videoPlaybackLoading.value = loading;
    }
  );
}

function setupScrubPreview() {
  if (!scrubPreviewEnabled.value || !player.value) {
    return;
  }
  scrubPreviewCleanup.value?.();
  scrubPreviewCleanup.value = enablePlyrScrubPreview(player.value, {
    buildPreviewUrl: (atPercentage) => {
      const base = getters.isShare()
        ? getPreviewURLPublic(props.req.path, 'large')
        : `${getPreviewURL(props.req.source, props.req.path, props.req.modified)}&size=large`;
      return `${base}&atPercentage=${atPercentage}`;
    },
    getDuration: () => getPlaybackDuration(),
  });
}

function setupAudioVisualizer() {
  // This method gets called once only when in the visualizer tab of the audio panel
  if (audioGraphInitialized.value) return;
  if (props.previewType !== 'audio') return;
  if (audioContext.value) {
    cleanupAudioVisualizer();
  }
  const audio = mediaElement.value;
  if (!audio) return;
  try {
    const AudioContextCtor = window.AudioContext || window.webkitAudioContext;
    if (!AudioContextCtor) return;
    const ctx = new AudioContextCtor({ latencyHint: 'playback' });
    const source = ctx.createMediaElementSource(audio);
    // Connect source to destination
    source.connect(ctx.destination);
    audioContext.value = ctx;
    audioSource.value = source;
    audioGraphInitialized.value = true;
  } catch (err) {
    console.warn('Audio visualizer creation failed:', err);
  }
}

function resumeAudioGraph() {
  const context = audioContext.value;
  if (context?.state !== 'suspended') return;
  try {
    const resumed = context.resume();
    if (resumed?.catch) resumed.catch(err => console.warn('Audio graph resume failed:', err));
  } catch (err) {
    console.warn('Audio visualizer resume failed:', err);
  }
}

function setupPlyrEvents() {
  if (!player.value) return;
  mutations.setPlaybackState(player.value.playing);
  const eventMap = {
    ended: handleMediaEnd,
    play: () => {
      hasStartedPlayback.value = true;
      mutations.setPlaybackState(true);
      updateMediaSessionPlaybackState();
      transcodePlayback.value?.updatePlayback({
        currentTime: player.value?.currentTime,
        paused: false,
      });
    },
    pause: () => {
      mutations.setPlaybackState(false);
      updateMediaSessionPlaybackState();
      transcodePlayback.value?.updatePlayback({
        currentTime: player.value?.currentTime,
        paused: true,
      });
    },
    timeupdate: () => {
      updateMediaSessionPlaybackState();
      syncLyrics();
      if (transcodePlayback.value.sessionController) {
        transcodePlayback.value.updatePlayback({
          currentTime: player.value?.currentTime,
          paused: !player.value?.playing,
        });
      }
    },
    seeked: updateMediaSessionPlaybackState,
    loadedmetadata: updateMediaSessionPlaybackState,
    ratechange: onRateChange,
    canplay: updateMediaSessionPlaybackState,
  };
  for (const [evt, fn] of Object.entries(eventMap)) {
    player.value.on(evt, fn);
  }
  if ((props.previewType === 'video' || props.previewType === 'audio')) {
    player.value.on('enterfullscreen', onFullscreenEnter);
    player.value.on('exitfullscreen', onFullscreenExit);
  }
  if (props.previewType === 'video') {
    player.value.on('enterfullscreen', applyCaptionSizeClass);
    player.value.on('exitfullscreen', applyCaptionSizeClass);
  }
  ensurePlaybackModeApplied();
  if (props.previewType === 'video') {
    applyCaptionSizeClass();
    syncCaptionSizeSettingsVisibility();
  }
  if (props.previewType === 'video' || props.previewType === 'audio') {
    setupDoubleTapSeek();
    setupVideoSwipeGestures();
    setupRewindForwardFeedback();
  }
  if (props.previewType === 'video') {
    setupOverlaidHintController();
  }
}

function getPlyrGestureSurface() {
  if (
    props.previewType === 'audio' &&
    player.value &&
    audioPlayerGestureRootRef.value
  ) {
    return audioPlayerGestureRootRef.value;
  }
  if (!player.value?.elements) {
    return null;
  }
  if (player.value.elements.wrapper) {
    return player.value.elements.wrapper;
  }
  return player.value.elements.container ?? null;
}

function isPlyrControlOrMenuTarget(el) {
  if (!el || typeof el.closest !== 'function') return false;
  if (el.closest('.plyr__control--overlaid')) {
    return true;
  }
  return !!el.closest(
    '.plyr__controls, .plyr__control, .plyr__menu__container, .plyr__menu, ' +
    '[data-plyr="seek"], .plyr__progress, [data-plyr="volume"], .plyr__volume, ' +
    '.audio-side-panel .sliding-tab, ' +
    '.audio-side-panel .fab-button, ' +
    '.audio-side-panel .lyric-line, ' +
    '.audio-side-panel .repeat-one-btn, ' +
    '.audio-side-panel .queue-item, ' +
    '.audio-side-panel .clear-queue-btn, ' +
    '.lyrics-mobile .lyric-line'
  );
}

function teardownDoubleTapSeek() {
  if (typeof doubleTapSeekCleanup.value === 'function') {
    doubleTapSeekCleanup.value();
    doubleTapSeekCleanup.value = null;
  }
}

function setupRewindForwardFeedback() {
  clearRewindForwardFeedback();
  const container = player.value?.elements?.container;
  if (!container) {
    return;
  }
  const rewind = container.querySelector('[data-plyr="rewind"]');
  const forward = container.querySelector('[data-plyr="fast-forward"]');
  if (!rewind && !forward) {
    return;
  }
  const onRewind = () => flashSkipFeedback(true);
  const onForward = () => flashSkipFeedback(false);
  rewind?.addEventListener('click', onRewind);
  forward?.addEventListener('click', onForward);
  rewindForwardFeedback.value = () => {
    rewind?.removeEventListener('click', onRewind);
    forward?.removeEventListener('click', onForward);
  };
}

function clearRewindForwardFeedback() {
  if (typeof rewindForwardFeedback.value === 'function') {
    rewindForwardFeedback.value();
  }
  rewindForwardFeedback.value = null;
}

function setupOverlaidHintController() {
  teardownOverlaidHintController();
  if (!player.value) {
    return;
  }
  const api = enableOverlaidHintController({
    player: player.value,
    hasStartedPlayback: () => hasStartedPlayback.value,
    baseUrl: globalVars.baseURL,
    isPlaying: isPlaying.value,
  });
  overlaidHintApi.value = api;
  overlaidHintCleanup.value = api.cleanup;
}

function teardownOverlaidHintController() {
  if (typeof overlaidHintCleanup.value === 'function') {
    overlaidHintCleanup.value();
  }
  overlaidHintCleanup.value = null;
  overlaidHintApi.value = null;
}

function clearEdgeTapGestureState() {
  edgeTapLastTime.value = 0;
  edgeTapLastZone.value = null;
}

function setupDoubleTapSeek() {
  if ((props.previewType !== 'video' && props.previewType !== 'audio') || !player.value) {
    return;
  }
  teardownDoubleTapSeek();
  const surface = getPlyrGestureSurface();
  if (!surface || !player.value) return;

  const EDGE_CLICK_MS = 200;

  const peekNavChromeForEdgeTap = (clientX, zone) => {
    if (!state.navigation.enabled) {
      return;
    }
    const moveWithSidebar = getters.isSidebarVisible() && getters.isStickySidebar();
    const sidebarWidthEm = state.sidebar?.width || 20;
    const opts = { moveWithSidebar, sidebarWidthEm };
    if (zone === 'left' && isInLeftNavTapZone(clientX, opts)) {
      mutations.peekNavigationChrome('left');
    } else if (zone === 'right' && isInRightNavTapZone(clientX)) {
      mutations.peekNavigationChrome('right');
    }
  };

  const zoneFromSurfaceX = (clientX) => {
    const rect = surface.getBoundingClientRect();
    return zoneFromClientX(clientX, rect);
  };
  const OVERLAID_BUTTON_TOUCH_PADDING = 8;
  const isOverlaidButtonHit = (clientX, clientY) => {
    const btn = player.value?.elements?.container?.querySelector('.plyr__control--overlaid');
    if (!btn) return false;
    const r = btn.getBoundingClientRect();
    if (!r.width || !r.height) return false;
    const cx = r.left + (r.width / 2);
    const cy = r.top + (r.height / 2);
    const radius = (Math.min(r.width, r.height) / 2) + OVERLAID_BUTTON_TOUCH_PADDING;
    const dx = clientX - cx;
    const dy = clientY - cy;
    return (dx * dx) + (dy * dy) <= radius * radius;
  };

  const applySeek = (rewind) => {
    clearEdgeTapGestureState();
    clearLongPressTimer();
    longPressPending.value = false;

    const step = player.value.config.seekTime || 10;
    const cur = player.value.currentTime;
    const dur = player.value.duration;
    const next = rewind ? cur - step : cur + step;
    const max = Number.isFinite(dur) && dur > 0 ? dur : next;
    player.value.currentTime = Math.max(0, Math.min(next, max));
    flashSkipFeedback(rewind);
  };

  const togglePlayPause = () => {
    if (player.value.playing) {
      player.value.pause();
      return;
    }
    // Only offer transcoding when the source cannot play natively and no
    // transcode is already running. Otherwise a transcoded `.wmv` could never
    // be resumed from the player surface or the overlaid play button.
    if (formatNeedsTranscode.value && !isTranscodePlaybackMode.value && !transcodeActive.value) {
      void offerTranscodePlayback();
      return;
    }
    void player.value.play().catch((playErr) => {
      transcodeWarn('player.play failed', { message: playErr?.message });
      if (playErr?.name === 'NotSupportedError' && !transcodeActive.value) {
        void offerTranscodePlayback();
      }
    });
  };
  const handleEdgeZoneTap = (zone, event) => {
    const now = Date.now();
    if (zone === edgeTapLastZone.value && now - edgeTapLastTime.value < 300) {
      applySeek(zone === 'left');
      if (event) {
        event.preventDefault();
        event.stopPropagation();
      }
      return;
    }
    edgeTapLastTime.value = now;
    edgeTapLastZone.value = zone;
    if (event) {
      event.preventDefault();
      event.stopPropagation();
    }
  };

  const handleCenterTap = (event) => {
    clearEdgeTapGestureState();
    if (props.previewType === 'video') {
      togglePlayPause();
    }
    if (event) {
      event.preventDefault();
      event.stopPropagation();
    }
  };

  const onTouchEnd = (event) => {
    if (longPressTriggered.value) {
      return;
    }
    if (skipNextTap.value) return;

    if (event.changedTouches.length !== 1) return;
    const t = event.changedTouches[0];
    const topEl = typeof document.elementFromPoint === 'function'
      ? document.elementFromPoint(t.clientX, t.clientY)
      : null;
    if (isPlyrControlOrMenuTarget(topEl)) {
      clearEdgeTapGestureState();
      return;
    }
    if (isOverlaidButtonHit(t.clientX, t.clientY)) {
      handleCenterTap(event);
      ignoreClickUntil.value = Date.now() + 500;
      return;
    }
    const zone = zoneFromSurfaceX(t.clientX);
    if (zone === 'left' || zone === 'right') {
      handleEdgeZoneTap(zone, event);
      peekNavChromeForEdgeTap(t.clientX, zone);
      ignoreClickUntil.value = Date.now() + 500;
      return;
    }
    clearEdgeTapGestureState();
    ignoreClickUntil.value = Date.now() + 500;
  };
  let edgeClickToggleTimer = null;
  const clearEdgeClickToggleTimer = () => {
    if (edgeClickToggleTimer) {
      clearTimeout(edgeClickToggleTimer);
      edgeClickToggleTimer = null;
    }
  };
  const onClick = (event) => {
    if (Date.now() < ignoreClickUntil.value) {
      event.preventDefault();
      event.stopPropagation();
      return;
    }
    if (isPlyrControlOrMenuTarget(event.target)) {
      return;
    }
    if (skipNextTap.value) return;
    clearEdgeTapGestureState();
    const zone = zoneFromSurfaceX(event.clientX);
    if (zone === 'left' || zone === 'right') {
      if (event.detail >= 2) {
        clearEdgeClickToggleTimer();
      } else {
        clearEdgeClickToggleTimer();
        edgeClickToggleTimer = setTimeout(() => {
          edgeClickToggleTimer = null;
          if (props.previewType === 'video') {
            togglePlayPause();
          }
        }, EDGE_CLICK_MS);
      }
      peekNavChromeForEdgeTap(event.clientX, zone);
    } else if (props.previewType === 'video') {
      togglePlayPause();
    }

    event.preventDefault();
    event.stopPropagation();
  };

  const onDblClick = (event) => {
    if (Date.now() < ignoreClickUntil.value) {
      return;
    }
    if (isPlyrControlOrMenuTarget(event.target)) {
      return;
    }
    const zone = zoneFromSurfaceX(event.clientX);
    if (zone === 'left' || zone === 'right') {
      clearEdgeClickToggleTimer();
      applySeek(zone === 'left');
      event.preventDefault();
      event.stopPropagation();
    }
  };

  surface.addEventListener('touchend', onTouchEnd, { passive: false });
  surface.addEventListener('click', onClick);
  surface.addEventListener('dblclick', onDblClick);

  doubleTapSeekCleanup.value = () => {
    surface.removeEventListener('touchend', onTouchEnd);
    surface.removeEventListener('click', onClick);
    surface.removeEventListener('dblclick', onDblClick);
    clearEdgeClickToggleTimer();
    clearEdgeTapGestureState();
  };
}

function flashSkipFeedback(rewind) {
  if (skipFeedbackTimer.value) {
    clearTimeout(skipFeedbackTimer.value);
  }
  skipFeedbackSide.value = rewind ? 'left' : 'right';
  skipFeedbackIcon.value = rewind ? 'replay_10' : 'forward_10';
  skipFeedbackKey.value += 1;
  skipFeedbackVisible.value = true;
  skipFeedbackTimer.value = setTimeout(() => {
    skipFeedbackVisible.value = false;
    skipFeedbackTimer.value = null;
  }, 700);
}

function applyVideoSwipeTransform() {
  const el = getPlyrGestureSurface();
  if (!el) {
    return;
  }
  const transition = videoGestureSnapBack.value
    ? 'transform 0.22s cubic-bezier(0.32, 0.72, 0, 1)'
    : 'none';
  el.style.transition = transition;
  const x = videoDragOffsetX.value;
  const y = videoDragOffsetY.value;
  el.style.transform = x || y ? `translate(${x}px, ${y}px)` : '';
}

function syncVideoNavigationGestureHintToStore() {
  const ax = Math.abs(videoEdgeDx.value);
  const ay = Math.abs(videoEdgeDy.value);
  const navPrevReady =
    hasVideoPreviousNav.value &&
    videoEdgeDx.value >= videoEdgeCommitX.value &&
    ax >= ay;
  const navNextReady =
    hasVideoNextNav.value &&
    videoEdgeDx.value <= -videoEdgeCommitX.value &&
    ax >= ay;
  const dismissReady =
    videoEdgeDy.value >= videoEdgeCommitY.value && ay >= ax;
  let kind = null;
  let commitReady = false;
  let flashClose = false;
  if (videoDismissFlashActive.value) {
    kind = 'close';
    commitReady = dismissReady;
    flashClose = true;
  } else if (videoShowDismissHint.value) {
    kind = 'close';
    commitReady = dismissReady;
  } else if (videoShowNavHint.value && videoNavHintDir.value === 'prev' && hasVideoPreviousNav.value) {
    kind = 'previous';
    commitReady = navPrevReady;
  } else if (videoShowNavHint.value && videoNavHintDir.value === 'next' && hasVideoNextNav.value) {
    kind = 'next';
    commitReady = navNextReady;
  }
  mutations.setNavigationGestureHint({ kind, commitReady, flashClose });
}

function videoRubberband(value, max) {
  const sign = value < 0 ? -1 : 1;
  const a = Math.abs(value);
  if (a <= max) {
    return value;
  }
  return sign * (max + (a - max) * 0.32);
}

function decideVideoEdgeKind() {
  if (videoEdgeKind.value) return;
  const ax = Math.abs(videoEdgeDx.value);
  const ay = Math.abs(videoEdgeDy.value);
  if (ax < 12 && ay < 12) return;
  if (props.previewType === 'audio') {
    if (ay > ax * 1.12 && ay > 14 && videoEdgeDy.value > 0) {
      videoEdgeKind.value = 'vertical-dismiss';
    } else if (ax > ay * 1.12 && ax > 14) {
      videoEdgeKind.value = 'horizontal';
    }
    return;
  }
  if (ay > ax * 1.12 && ay > 14) {
    videoEdgeKind.value = videoEdgeDy.value > 0 ? 'vertical-dismiss' : 'vertical-fullscreen';
  } else if (ax > ay * 1.12 && ax > 14) {
    videoEdgeKind.value = 'horizontal';
  }
}

function applyVideoEdgeVisuals() {
  if (props.previewType === 'audio' && videoEdgeDy.value < 0 && Math.abs(videoEdgeDy.value) > Math.abs(videoEdgeDx.value)) {
    videoDragOffsetX.value = 0;
    videoDragOffsetY.value = 0;
    videoShowNavHint.value = false;
    videoShowDismissHint.value = false;
    applyVideoSwipeTransform();
    syncVideoNavigationGestureHintToStore();
    return;
  }

  const kind = videoEdgeKind.value;
  if (kind === 'horizontal') {
    videoDragOffsetX.value = videoRubberband(videoEdgeDx.value, videoEdgeRubberMax.value);
    videoDragOffsetY.value = 0;
    const adx = Math.abs(videoEdgeDx.value);
    videoShowNavHint.value = adx >= videoEdgeHintPx.value;
    videoNavHintDir.value = videoEdgeDx.value > 0 ? 'prev' : 'next';
    if (videoNavHintDir.value === 'prev' && !hasVideoPreviousNav.value) videoShowNavHint.value = false;
    if (videoNavHintDir.value === 'next' && !hasVideoNextNav.value) videoShowNavHint.value = false;
    videoShowDismissHint.value = false;
  } else if (kind === 'vertical-dismiss') {
    videoDragOffsetX.value = 0;
    videoDragOffsetY.value = videoEdgeDy.value;
    videoShowDismissHint.value = videoEdgeDy.value >= videoEdgeHintPx.value;
    videoShowNavHint.value = false;
  } else if (kind === 'vertical-fullscreen') {
    videoDragOffsetX.value = 0;
    videoDragOffsetY.value = videoEdgeDy.value;
    videoShowDismissHint.value = false;
    videoShowNavHint.value = false;
  } else {
    videoDragOffsetX.value = 0;
    videoDragOffsetY.value = 0;
    videoShowNavHint.value = false;
    videoShowDismissHint.value = false;
  }
  applyVideoSwipeTransform();
  syncVideoNavigationGestureHintToStore();
}

function snapBackVideoEdgeGesture() {
  videoGestureSnapBack.value = true;
  videoDragOffsetX.value = 0;
  videoDragOffsetY.value = 0;
  videoShowNavHint.value = false;
  videoShowDismissHint.value = false;
  videoEdgeKind.value = null;
  videoEdgeDx.value = 0;
  videoEdgeDy.value = 0;
  setSkipNextTap(200);
  applyVideoSwipeTransform();
  mutations.setNavigationGestureHint({});
  setTimeout(() => {
    videoGestureSnapBack.value = false;
    applyVideoSwipeTransform();
  }, 240);
}

function resetVideoSwipeVisualState() {
  clearVideoDismissAnimTimers();
  videoSwipeSuppressedTouchId.value = null;
  videoEdgeKind.value = null;
  videoEdgeDx.value = 0;
  videoEdgeDy.value = 0;
  videoDragOffsetX.value = 0;
  videoDragOffsetY.value = 0;
  videoShowNavHint.value = false;
  videoShowDismissHint.value = false;
  videoGestureSnapBack.value = false;
  videoDismissFlashActive.value = false;
  applyVideoSwipeTransform();
  mutations.setNavigationGestureHint({});
}

function resetVideoEdgeGestureImmediate() {
  resetVideoSwipeVisualState();
  clearEdgeTapGestureState();
  skipNextTap.value = false;
  if (skipNextTapTimer.value) {
    clearTimeout(skipNextTapTimer.value);
    skipNextTapTimer.value = null;
  }
}

function clearVideoDismissAnimTimers() {
  if (videoDismissCloseTimer.value) {
    clearTimeout(videoDismissCloseTimer.value);
    videoDismissCloseTimer.value = null;
  }
  if (videoDismissHintTimer.value) {
    clearTimeout(videoDismissHintTimer.value);
    videoDismissHintTimer.value = null;
  }
}

function finishVideoEdgeGesture() {
  if (!videoSwipeGesturesActive.value) {
    resetVideoEdgeGestureImmediate();
    return;
  }
  const ax0 = Math.abs(videoEdgeDx.value);
  const ay0 = Math.abs(videoEdgeDy.value);
  if (!videoEdgeKind.value && ax0 < 5 && ay0 < 5) {
    resetVideoSwipeVisualState();
    return;
  }
  let kind = videoEdgeKind.value;
  if (!kind) {
    const ax = Math.abs(videoEdgeDx.value);
    const ay = Math.abs(videoEdgeDy.value);
    if (ax < videoEdgeHintPx.value && ay < videoEdgeHintPx.value) {
      snapBackVideoEdgeGesture();
      return;
    }
    kind = ax >= ay ? 'horizontal' : 'vertical-dismiss';
  }
  if (kind === 'horizontal') {
    if (videoEdgeDx.value >= videoEdgeCommitX.value && hasVideoPreviousNav.value) {
      emit('navigate-previous');
      resetVideoEdgeGestureImmediate();
      return;
    }
    if (videoEdgeDx.value <= -videoEdgeCommitX.value && hasVideoNextNav.value) {
      emit('navigate-next');
      resetVideoEdgeGestureImmediate();
      return;
    }
  } else if (kind === 'vertical-dismiss') {
    if (videoEdgeDy.value >= videoEdgeCommitY.value) {
      clearVideoDismissAnimTimers();
      videoDismissFlashActive.value = true;
      videoShowDismissHint.value = true;
      videoDragOffsetX.value = 0;
      videoDragOffsetY.value = 0;
      videoEdgeKind.value = null;
      applyVideoSwipeTransform();
      syncVideoNavigationGestureHintToStore();
      setSkipNextTap(200);
      // If we're in fullscreen, exit fullscreen instead of closing preview
      if (player.value?.fullscreen?.active) {
        player.value.fullscreen.exit();
        videoDismissHintTimer.value = setTimeout(() => {
          videoDismissHintTimer.value = null;
          videoDismissFlashActive.value = false;
          videoShowDismissHint.value = false;
          mutations.setNavigationGestureHint({});
        }, 420);
        return;
      }
      // Normal close preview
      videoDismissCloseTimer.value = setTimeout(() => {
        videoDismissCloseTimer.value = null;
        emit('close-preview');
      }, 120);
      videoDismissHintTimer.value = setTimeout(() => {
        videoDismissHintTimer.value = null;
        videoDismissFlashActive.value = false;
        videoShowDismissHint.value = false;
        mutations.setNavigationGestureHint({});
      }, 420);
      return;
    }
  } else if (kind === 'vertical-fullscreen') {
    if (!player.value) {
      resetVideoEdgeGestureImmediate();
      return;
    }
    if (videoEdgeDy.value <= -videoEdgeCommitY.value) {
      player.value.fullscreen.toggle();
      resetVideoEdgeGestureImmediate();
      // Set skipNextTap to prevent play/pause toggle
      setSkipNextTap(300);
      return;
    }
  }
  snapBackVideoEdgeGesture();
}

function teardownVideoSwipeMouseDocListeners() {
  document.removeEventListener('mousemove', onVideoSwipeMouseDocMove, true);
  document.removeEventListener('mouseup', onVideoSwipeMouseDocUp, true);
  videoEdgeMouseActive.value = false;
}

function onVideoSwipeMouseDocMove(event) {
  if (!videoEdgeMouseActive.value || !videoSwipeGesturesActive.value) {
    return;
  }
  videoEdgeDx.value = event.clientX - videoEdgeStartX.value;
  videoEdgeDy.value = event.clientY - videoEdgeStartY.value;
  decideVideoEdgeKind();
  applyVideoEdgeVisuals();
  if (Math.abs(videoEdgeDx.value) > 3 || Math.abs(videoEdgeDy.value) > 3) {
    event.preventDefault();
  }
}

function onVideoSwipeMouseDocUp(event) {
  if (!videoEdgeMouseActive.value) {
    teardownVideoSwipeMouseDocListeners();
    return;
  }
  videoEdgeDx.value = event.clientX - videoEdgeStartX.value;
  videoEdgeDy.value = event.clientY - videoEdgeStartY.value;
  finishVideoEdgeGesture();
  teardownVideoSwipeMouseDocListeners();
  if (Math.abs(videoEdgeDx.value) > 3 || Math.abs(videoEdgeDy.value) > 3) {
    event.preventDefault();
  }
}

function onVideoSwipeMouseDown(event) {
  if (event.button !== 0 || !videoSwipeGesturesActive.value) return;
  // Don't start a gesture if we are selecting some text
  if (window.getSelection()?.toString().length > 0) return;
  if (isPlyrControlOrMenuTarget(event.target)) {
    return;
  }
  clearVideoDismissAnimTimers();
  teardownVideoSwipeMouseDocListeners();
  videoEdgeMouseActive.value = true;
  videoEdgeStartX.value = event.clientX;
  videoEdgeStartY.value = event.clientY;
  videoEdgeDx.value = 0;
  videoEdgeDy.value = 0;
  videoEdgeKind.value = null;
  document.addEventListener('mousemove', onVideoSwipeMouseDocMove, true);
  document.addEventListener('mouseup', onVideoSwipeMouseDocUp, true);
}

function onVideoSwipeTouchStart(event) {
  if (!videoSwipeGesturesActive.value || event.targetTouches.length !== 1) return;
  // Don't start a gesture if we are selecting some text
  if (window.getSelection()?.toString().length > 0) return;
  if (isPlyrControlOrMenuTarget(event.target)) {
    videoSwipeSuppressedTouchId.value = event.targetTouches[0].identifier;
    return;
  }
  videoSwipeSuppressedTouchId.value = null;
  clearVideoDismissAnimTimers();

  // long-press timer
  clearLongPressTimer();
  longPressPending.value = true;
  longPressTriggered.value = false;
  longPressPreviousSpeed.value = player.value?.speed || 1;

  // only start timer if not already at 2x
  if (player.value && player.value.speed !== 2) {
    longPressTimer.value = setTimeout(() => {
      longPressTimer.value = null;
      if (player.value && longPressPending.value) {
        longPressPreviousSpeed.value = player.value.speed || 1;
        player.value.speed = 2;
        longPressTriggered.value = true;
        longPressPending.value = false;
        // Show toast
        speedToastVisible.value = true;
        speedToastMessage.value = '2x';
      }
    }, 500);
  } else {
    // If already at 2x don't change speed again
    if (player.value?.speed === 2) {
      longPressPending.value = false;
    }
  }

  const touch = event.targetTouches[0];
  videoEdgeStartX.value = touch.pageX;
  videoEdgeStartY.value = touch.pageY;
  videoEdgeDx.value = 0;
  videoEdgeDy.value = 0;
  videoEdgeKind.value = null;
  videoDragOffsetX.value = 0;
  videoDragOffsetY.value = 0;
}

function onVideoSwipeTouchMove(event) {
  if (longPressTriggered.value) {
    event.preventDefault();
    return;
  }

  // If there's significant movement cancel any pending long press so if when using swipe gestures they don't change speed
  if (longPressPending.value) {
    const touch = event.targetTouches[0];
    const dx = Math.abs(touch.pageX - videoEdgeStartX.value);
    const dy = Math.abs(touch.pageY - videoEdgeStartY.value);
    if (dx > 20 || dy > 20) {
      clearLongPressTimer();
      longPressPending.value = false;
      clearEdgeTapGestureState();
    }
  }

  if (!videoSwipeGesturesActive.value || event.targetTouches.length !== 1) {
    if (videoEdgeKind.value || videoEdgeDx.value || videoEdgeDy.value) {
      resetVideoEdgeGestureImmediate();
    }
    return;
  }
  const touch = event.targetTouches[0];
  if (
    videoSwipeSuppressedTouchId.value !== null &&
    touch.identifier === videoSwipeSuppressedTouchId.value
  ) {
    return;
  }
  videoEdgeDx.value = touch.pageX - videoEdgeStartX.value;
  videoEdgeDy.value = touch.pageY - videoEdgeStartY.value;
  decideVideoEdgeKind();
  applyVideoEdgeVisuals();
  const ax = Math.abs(videoEdgeDx.value);
  const ay = Math.abs(videoEdgeDy.value);
  if (videoEdgeKind.value || ax > 14 || ay > 14) {
    event.preventDefault();
  }
}

function onVideoSwipeTouchEnd(event) {
  if (!videoSwipeGesturesActive.value || event.changedTouches.length === 0) {
    return;
  }
  const t = event.changedTouches[0];
  if (
    videoSwipeSuppressedTouchId.value !== null &&
    t.identifier === videoSwipeSuppressedTouchId.value
  ) {
    videoSwipeSuppressedTouchId.value = null;
    return;
  }
  if (longPressPending.value) {
    clearLongPressTimer();
    longPressPending.value = false;
  }

  // Handle long-press release
  if (longPressTriggered.value) {
    clearLongPressTimer();
    speedToastVisible.value = false;
    if (player.value && longPressPreviousSpeed.value !== 2) {
      player.value.speed = longPressPreviousSpeed.value;
    }
    longPressTriggered.value = false;
    clearEdgeTapGestureState();
    resetVideoEdgeGestureImmediate();
    event.preventDefault();
    return;
  }

  // Normal swipe gesture
  videoEdgeDx.value = t.pageX - videoEdgeStartX.value;
  videoEdgeDy.value = t.pageY - videoEdgeStartY.value;
  const ax = Math.abs(videoEdgeDx.value);
  const ay = Math.abs(videoEdgeDy.value);
  const hadLockedKind = videoEdgeKind.value !== null;
  finishVideoEdgeGesture();
  if (hadLockedKind || ax > 14 || ay > 14) {
    clearEdgeTapGestureState();
    event.preventDefault();
  }
}

function onVideoSwipeTouchCancel(event) {
  // If long-press was triggered, handle release
  if (longPressTriggered.value) {
    clearLongPressTimer();
    speedToastVisible.value = false;
    if (player.value && longPressPreviousSpeed.value !== 2) {
      player.value.speed = longPressPreviousSpeed.value;
    }
    longPressTriggered.value = false;
    longPressPending.value = false;
    resetVideoEdgeGestureImmediate();
    if (event) event.preventDefault();
    return;
  }

  // If long-press was pending clear it
  if (longPressPending.value) {
    clearLongPressTimer();
    longPressPending.value = false;
  }

  if (event?.changedTouches?.length) {
    const t = event.changedTouches[0];
    if (
      videoSwipeSuppressedTouchId.value !== null &&
      t.identifier === videoSwipeSuppressedTouchId.value
    ) {
      videoSwipeSuppressedTouchId.value = null;
      return;
    }
  }
  if (videoEdgeKind.value || videoEdgeDx.value || videoEdgeDy.value) {
    snapBackVideoEdgeGesture();
  }
}

function setupVideoSwipeGestures() {
  teardownVideoSwipeGestures();
  if ((props.previewType !== 'video' && props.previewType !== 'audio') || !player.value) {
    return;
  }
  const surface = getPlyrGestureSurface();
  if (!surface) {
    return;
  }
  const touchOpts = { passive: false };
  surface.addEventListener('touchstart', onVideoSwipeTouchStart, touchOpts);
  surface.addEventListener('touchmove', onVideoSwipeTouchMove, touchOpts);
  surface.addEventListener('touchend', onVideoSwipeTouchEnd, touchOpts);
  surface.addEventListener('touchcancel', onVideoSwipeTouchCancel, touchOpts);
  surface.addEventListener('mousedown', onVideoSwipeMouseDown);

  videoSwipeCleanup.value = () => {
    surface.removeEventListener('touchstart', onVideoSwipeTouchStart, touchOpts);
    surface.removeEventListener('touchmove', onVideoSwipeTouchMove, touchOpts);
    surface.removeEventListener('touchend', onVideoSwipeTouchEnd, touchOpts);
    surface.removeEventListener('touchcancel', onVideoSwipeTouchCancel, touchOpts);
    surface.removeEventListener('mousedown', onVideoSwipeMouseDown);
    teardownVideoSwipeMouseDocListeners();
  };
}

function teardownVideoSwipeGestures() {
  if (typeof videoSwipeCleanup.value === 'function') {
    videoSwipeCleanup.value();
    videoSwipeCleanup.value = null;
  }
  clearVideoDismissAnimTimers();
  resetVideoEdgeGestureImmediate();
  clearLongPressTimer();
  clearLongPressTimer();
  longPressPending.value = false;
  speedToastVisible.value = false;
  if (longPressTriggered.value && player.value && longPressPreviousSpeed.value !== 2) {
    player.value.speed = longPressPreviousSpeed.value;
  }
  longPressTriggered.value = false;
}

function clearLongPressTimer() {
  if (longPressTimer.value) {
    clearTimeout(longPressTimer.value);
    longPressTimer.value = null;
  }
  if (longPressTimer.value) {
    clearTimeout(longPressTimer.value);
    longPressTimer.value = null;
  }
}

function setSkipNextTap(delay) {
  clearEdgeTapGestureState();
  if (skipNextTapTimer.value) {
    clearTimeout(skipNextTapTimer.value);
    skipNextTapTimer.value = null;
  }
  skipNextTap.value = true;
  skipNextTapTimer.value = setTimeout(() => {
    skipNextTap.value = false;
    skipNextTapTimer.value = null;
  }, delay);
}

async function onFullscreenEnter() {
  isFullscreen.value = true;
  resetVideoEdgeGestureImmediate();
  // Allow free rotation when video enters full screen mode. This works even if the device's orientation is currently locked.
  try {
    await screen.orientation.lock('any');
  } catch (error) {
    // The NotSupportedError is thrown for non-mobile browsers and there seems to be no way to pre-check if it is supported.
    // -> Swallow NotSupportedError but let other errors be thrown.
    if (error.name !== 'NotSupportedError')
      throw error;
  }
}

function onFullscreenExit() {
  isFullscreen.value = false;
  if (!screen.orientation?.unlock) return;
  try {
    screen.orientation.unlock();
  } catch (error) {
    if (error.name !== 'NotSupportedError') throw error;
  }
}

function handleMediaEnd() {
  mutations.setPlaybackState(false);
  const queue = state.playbackQueue.queue;
  const currentIndex = state.playbackQueue.currentIndex;
  const loop = state.playbackQueue.loop;
  const action = getEndOfMediaAction(queue, currentIndex, loop);
  if (action === 'next') {
    navigatePlaybackQueue(1);
  } else if (action === 'restart') {
    restartCurrentFile();
  }
}

function playPrevious() {
  navigatePlaybackQueue(-1);
}

function playNext() {
  navigatePlaybackQueue(1);
}

function restartCurrentFile() {
  if (player.value) {
    player.value.currentTime = 0;
    player.value.play();
  }
}

function setupPlaybackQueue() {
  const listing = props.listing;
  if (!listing || !props.req) return;
  const isShare = getters.isShare();
  const currentItem = props.req;
  const mode = state.playbackQueue.mode || 'single';
  const { queue, currentIndex } = buildPlaybackQueue(listing, currentItem, mode, isShare);
  mutations.setPlaybackQueue({
    queue,
    currentIndex,
    mode,
    loop: loop.value
  });
}

// Builds playback and caption menus once, then updates state without rebuilding again.
function applyCustomSettings(localPlayer) {
  try {
    const playbackBtn = localPlayer.elements.settings?.buttons?.playback;
    const playbackPanel = localPlayer.elements.settings?.panels?.playback;
    const captionSizeBtn = localPlayer.elements.settings?.buttons?.captionSize;
    const captionSizePanel = localPlayer.elements.settings?.panels?.captionSize;

    // --- Playback menu ---
    if (playbackBtn && playbackPanel) {
      playbackBtn.removeAttribute('hidden');
      const title = localPlayer.config.i18n?.playback || 'Playback';
      const currentLabel = getModeLabel(playbackMode.value, queueCount.value);

      if (!playbackMenuInitialized.value) {
        const menu = playbackPanel.querySelector('div[role="menu"]');
        menu.innerHTML = `
              <button data-plyr="playback" type="button" role="menuitemradio" class="plyr__control" value="single">
                <span>${getModeLabel('single')}</span>
              </button>
              <button data-plyr="playback" type="button" role="menuitemradio" class="plyr__control" value="sequential">
                <span>${getModeLabel('sequential')}</span>
              </button>
              <button data-plyr="playback" type="button" role="menuitemradio" class="plyr__control" value="shuffle">
                <span>${getModeLabel('shuffle')}</span>
              </button>
            `;
        playbackButtons.value = menu.querySelectorAll('button[data-plyr="playback"]');
        // Set initial checked state
        for (const btn of playbackButtons.value) {
          btn.setAttribute('aria-checked', btn.getAttribute('value') === playbackMode.value);
        }
        // Add click listeners
        for (const btn of playbackButtons.value) {
          btn.addEventListener('click', (event) => {
            const value = event.currentTarget.getAttribute('value');
            if (value === 'single') {
              clearPlaybackQueue();
            } else {
              cyclePlaybackModesUtil(playbackMode.value, {
                listing: props.listing,
                currentItem: props.req,
                isShare: getters.isShare(),
                targetMode: value
              });
            }
            const newLabel = getModeLabel(value);
            if (playbackValueSpan.value) playbackValueSpan.value.textContent = newLabel;
            for (const b of playbackButtons.value) {
              b.setAttribute('aria-checked', b.getAttribute('value') === value);
            }
          });
        }
        const valueSpan = playbackBtn.querySelector('span .plyr__menu__value');
        if (valueSpan) {
          valueSpan.textContent = currentLabel;
          playbackValueSpan.value = valueSpan;
        } else {
          playbackBtn.querySelector('span').innerHTML = `${title}: <span class="plyr__menu__value">${currentLabel}</span>`;
          playbackValueSpan.value = playbackBtn.querySelector('span .plyr__menu__value');
        }
        lastAppliedMode.value = playbackMode.value;
        playbackMenuInitialized.value = true;
      } else {
        // Just update checked states and label
        if (playbackButtons.value) {
          for (const btn of playbackButtons.value) {
            btn.setAttribute('aria-checked', btn.getAttribute('value') === playbackMode.value);
          }
        }
        if (playbackValueSpan.value) {
          playbackValueSpan.value.textContent = currentLabel;
        }
      }
    }
    // --- Loop menu (off, loop all, loop single) ---
    const loopBtn = localPlayer.elements.settings?.buttons?.loop;
    const loopPanel = localPlayer.elements.settings?.panels?.loop;
    if (loopBtn && loopPanel) {
      loopBtn.removeAttribute('hidden');
      const loopTitle = t('player.loop');
      const currentLoopLabel = getLoopLabel(loop.value);

      if (!loopMenuInitialized.value) {
        const menu = loopPanel.querySelector('div[role="menu"]');
        menu.innerHTML = `
              <button data-plyr="loop" type="button" role="menuitemradio" class="plyr__control" value="off">
                <span>${getLoopLabel('off')}</span>
              </button>
              <button data-plyr="loop" type="button" role="menuitemradio" class="plyr__control" value="all">
                <span>${getLoopLabel('all')}</span>
              </button>
              <button data-plyr="loop" type="button" role="menuitemradio" class="plyr__control" value="single">
                <span>${getLoopLabel('single')}</span>
              </button>
            `;
        loopButtons.value = menu.querySelectorAll('button[data-plyr="loop"]');
        // Set initial checked state
        for (const btn of loopButtons.value) {
          btn.setAttribute('aria-checked', btn.getAttribute('value') === loop.value);
        }
        // Add click listeners
        for (const btn of loopButtons.value) {
          btn.addEventListener('click', (event) => {
            const value = event.currentTarget.getAttribute('value');
            if (value !== loop.value) {
              mutations.setPlaybackQueue({
                queue: playbackQueue.value,
                currentIndex: currentQueueIndex.value,
                mode: playbackMode.value,
                loop: value
              });
            }
            const newLabel = getLoopLabel(value);
            if (loopValueSpan.value) loopValueSpan.value.textContent = newLabel;
            for (const b of loopButtons.value) {
              b.setAttribute('aria-checked', b.getAttribute('value') === value);
            }
          });
        }
        const valueSpan = loopBtn.querySelector('span .plyr__menu__value');
        if (valueSpan) {
          valueSpan.textContent = currentLoopLabel;
          loopValueSpan.value = valueSpan;
        } else {
          loopBtn.querySelector('span').innerHTML = `${loopTitle}: <span class="plyr__menu__value">${currentLoopLabel}</span>`;
          loopValueSpan.value = loopBtn.querySelector('span .plyr__menu__value');
        }
        loopMenuInitialized.value = true;
      } else {
        // Update checked states and label
        if (loopButtons.value) {
          for (const btn of loopButtons.value) {
            btn.setAttribute('aria-checked', btn.getAttribute('value') === loop.value);
          }
        }
        if (loopValueSpan.value) {
          loopValueSpan.value.textContent = currentLoopLabel;
        }
      }
    }
    // --- Caption size menu ---
    if (captionSizeBtn && captionSizePanel) {
      const visible = props.previewType === 'video' && hasSubtitles.value;
      if (!visible) {
        captionSizeBtn.setAttribute('hidden', '');
        captionSizeMenuInitialized.value = true;
      } else {
      captionSizeBtn.removeAttribute('hidden');
      const title = localPlayer.config.i18n?.captionSize || 'Caption size';
      const currentSize = getStoredCaptionSize();
      const currentSizeLabel = getCaptionSizeLabel(currentSize);

      if (!captionSizeMenuInitialized.value) {
        const menu = captionSizePanel.querySelector('div[role="menu"]');
        menu.innerHTML = PLYR_CAPTION_SIZE_IDS.map(
          (id) => `<button type="button" data-plyr="caption-size" role="menuitemradio" class="plyr__control" value="${id}">
                        <span>${getCaptionSizeLabel(id)}</span>
                      </button>`
        ).join('');

        captionSizeButtons.value = menu.querySelectorAll('button[data-plyr="caption-size"]');
        // Set initial checked state
        for (const btn of captionSizeButtons.value) {
          btn.setAttribute('aria-checked', btn.getAttribute('value') === currentSize);
        }
        // Add click listeners
        for (const btn of captionSizeButtons.value) {
          btn.addEventListener('click', (event) => {
            const value = event.currentTarget.getAttribute('value');
            if (!PLYR_CAPTION_SIZE_IDS.includes(value)) return;
            setStoredCaptionSize(value);
            applyCaptionSizeClass();
            // Update checked states and label
            for (const b of captionSizeButtons.value) {
              b.setAttribute('aria-checked', b.getAttribute('value') === value);
            }
            // Update label in button
            const label = getCaptionSizeLabel(value);
            if (captionSizeValueSpan.value) captionSizeValueSpan.value.textContent = label;
          });
        }
        const valueSpan = captionSizeBtn.querySelector('span .plyr__menu__value');
        if (valueSpan) {
          valueSpan.textContent = currentSizeLabel;
          captionSizeValueSpan.value = valueSpan;
        } else {
          captionSizeBtn.querySelector('span').innerHTML = `${title}: <span class="plyr__menu__value">${currentSizeLabel}</span>`;
          captionSizeValueSpan.value = captionSizeBtn.querySelector('span .plyr__menu__value');
        }
        captionSizeMenuInitialized.value = true;
      } else {
        // Update checked states and label
        if (captionSizeButtons.value) {
          for (const btn of captionSizeButtons.value) {
            btn.setAttribute('aria-checked', btn.getAttribute('value') === currentSize);
          }
        }
        if (captionSizeValueSpan.value) {
          captionSizeValueSpan.value.textContent = currentSizeLabel;
        }
      }
      applyCaptionSizeClass();
      }
    }

    // --- Transcode mode menu (video + transcode enabled) ---
    const transcodeBtn = localPlayer.elements.settings?.buttons?.transcodeMode;
    const transcodePanel = localPlayer.elements.settings?.panels?.transcodeMode;
    if (transcodeBtn && transcodePanel) {
      // Stable hook for tests — Plyr stamps data-plyr="settings" on every menu item.
      transcodeBtn.setAttribute('data-plyr-menu', 'transcodeMode');
      if (!transcodeMenuAvailable.value) {
        transcodeBtn.setAttribute('hidden', '');
        // Availability flipped off after init (logout, live settings
        // sync): the built buttons are stale, so a later availability flip
        // must rebuild them.
        transcodeMenuInitialized.value = false;
        transcodeModeButtons.value = null;
        transcodeModeValueSpan.value = null;
      } else {
        transcodeBtn.removeAttribute('hidden');
        const currentLabel = getTranscodeModeLabel(transcodeMode.value);

        if (!transcodeMenuInitialized.value) {
          const menu = transcodePanel.querySelector('div[role="menu"]');
          const modeButtons = [{ value: 'native', label: t('general.off') }]
            .concat(transcodeProfileOptions.value.map((id) => ({
              value: id,
              label: getTranscodeModeLabel(id),
            })));
          menu.innerHTML = modeButtons.map((opt) => `
                <button data-plyr="transcode-mode" type="button" role="menuitemradio" class="plyr__control" value="${opt.value}">
                  <span>${opt.label}</span>
                </button>`).join('');
          transcodeModeButtons.value = menu.querySelectorAll('button[data-plyr="transcode-mode"]');
          for (const btn of transcodeModeButtons.value) {
            btn.setAttribute('aria-checked', btn.getAttribute('value') === transcodeMode.value);
          }
          for (const btn of transcodeModeButtons.value) {
            btn.addEventListener('click', (event) => {
              if (transcodeSwitchInProgress.value) {
                return;
              }
              const value = event.currentTarget.getAttribute('value');
              if (!PLYR_TRANSCODE_MODES.includes(value)) {
                return;
              }
              const wasPlaying = !!player.value?.playing;
              const el = player.value?.media || mediaElement.value;
              transcodeLog('transcode menu selection', {
                value,
                wasPlaying,
                playerPaused: player.value?.paused,
                mediaPaused: el?.paused,
                currentTime: player.value?.currentTime,
                shouldAutoplay: shouldAutoplay.value,
              });
              const playPrime = wasPlaying ? primePlay(el) : null;
              void switchTranscodeMode(value, { playPrime });
            });
          }
          const valueSpan = transcodeBtn.querySelector('span .plyr__menu__value');
          if (valueSpan) {
            valueSpan.textContent = currentLabel;
            transcodeModeValueSpan.value = valueSpan;
          } else {
            transcodeBtn.querySelector('span').innerHTML = `<span class="plyr__menu__value">${currentLabel}</span>`;
            transcodeModeValueSpan.value = transcodeBtn.querySelector('span .plyr__menu__value');
          }
          transcodeMenuInitialized.value = true;
        } else if (transcodeModeButtons.value) {
          for (const btn of transcodeModeButtons.value) {
            btn.setAttribute('aria-checked', btn.getAttribute('value') === transcodeMode.value);
          }
          if (transcodeModeValueSpan.value) {
            transcodeModeValueSpan.value.textContent = currentLabel;
          }
        }
      }
    }
  } catch (error) {
    console.error('Error applying custom settings:', error);
  }
}

watch(playbackMode, async (newMode, oldMode) => {
  if (newMode !== oldMode) {
    if (oldMode !== undefined) {
      // can only be "single" via clearPlaybackQueue
      toastType.value = newMode === 'single' ? 'cleared' : 'mode';
      showToast();
    }
    updateMediaSessionNavHandlers();
    await nextTick();
    ensurePlaybackModeApplied();
  }
});

watch(loop, async (newVal, oldVal) => {
  if (newVal !== oldVal) {
    toastType.value = 'loop';
    showToast();
    updateMediaSessionNavHandlers();
    await nextTick();
    ensurePlaybackModeApplied();
  }
});

watch(currentQueueIndex, () => {
  updateMediaSessionNavHandlers();
});

watch(showDesktopPanel, (val) => {
  localStorage.setItem('plyrShowDesktopPanel', val ? '1' : '0');
});

watch(albumArtSize, (val) => {
  sessionStorage.setItem('plyrAlbumArtSize', val.toString());
});

watch(activeLyricIndex, async () => {
  if (showMobileLyrics.value && isMobile.value) {
    await nextTick();
    scrollMobileLyrics();
  }
});

watch(() => props.lyrics, (newLyrics, oldLyrics) => {
  if (newLyrics !== oldLyrics) {
    activeLyricIndex.value = -1;
    activeWordIndex.value = -1;
  }
});

watch(mobileLyricsScrollLocked, async (val) => {
  if (!val && showMobileLyrics.value && props.lyrics.length) {
    await nextTick();
    scrollMobileLyrics();
  }
});

watch(showMobileLyrics, async (val) => {
    sessionStorage.setItem('plyrShowMobileLyrics', val ? '1' : '0');
    if (val && props.lyrics.length) {
        await nextTick();
        scrollMobileLyrics();
    }
});

watch(shouldTogglePlayPause, (newVal, oldVal) => {
  if (newVal !== oldVal) {
  togglePlayPause();
  }
});

watch(isPlaying, (isPlaying) => {
  if (props.previewType === 'video') {
    overlaidHintApi.value?.syncPlayback(isPlaying);
  }
});

watch(() => props.req?.path, () => {
  resetFilePlaybackState();
});

watch(() => props.req?.source, (newSource, oldSource) => {
  if (!newSource || newSource === oldSource) {
    return;
  }
  resetFilePlaybackState();
  destroyPlyr();
  plyrTeardownDone.value = false;
  void initializePlyr();
});

watch(routePath, () => {
  stopIfRouteLeftThisFile();
});

watch(() => props.listing, (newListing) => {
  if (!newListing?.length) return;
  const isShare = getters.isShare();
  const getId = item => isShare ? item.name : item.path;
  const mediaFiles = newListing.filter(item => /^(audio|video)\//.test(item.type || ''));
  const queue = state.playbackQueue.queue;
  const mode = state.playbackQueue.mode;

  if (queue.length && mediaFiles.length === queue.length) {
    const currIds = mediaFiles.map(getId);
    const queIds = queue.map(getId);
    let match;
    if (mode === 'shuffle') {
      const set = new Set(queIds);
      match = currIds.every(id => set.has(id));
    } else {
      match = currIds.every((id, i) => id === queIds.at(i));
    }
    if (match) {
      const byId = new Map(mediaFiles.map(item => [getId(item), item]));
      const playbackQueue = queue.map(item => byId.get(getId(item)) || item);
      const currentItemId = getId(props.req);
      const newIndex = playbackQueue.findIndex(item => getId(item) === currentItemId);
      mutations.setPlaybackQueue({
        queue: playbackQueue,
        currentIndex: newIndex !== -1 ? newIndex : state.playbackQueue.currentIndex,
        mode,
        loop: loop.value
      });
      return;
    }
  }
  setupPlaybackQueue();
}, { immediate: true });

watch(() => props.subtitlesList, async (newSubs, oldSubs) => {
  const gained = newSubs && newSubs.length > 0 && (!oldSubs || oldSubs.length === 0);
  const lost = (!newSubs || newSubs.length === 0) && oldSubs && oldSubs.length > 0;
  if (gained || lost) {
    captionSizeMenuInitialized.value = false;
  }
  if (gained) {
    if (!player.value && props.previewType === 'video') {
      await nextTick();
      void initializePlyr();
    } else if (player.value && props.previewType === 'video') {
      await nextTick();
      applyCustomSettings(player.value);
      syncCaptionSizeSettingsVisibility();
      applyCaptionSizeClass();
    }
  } else if (player.value && props.previewType === 'video') {
    await nextTick();
    syncCaptionSizeSettingsVisibility();
    captionSizeMenuInitialized.value = false;
    applyCustomSettings(player.value);
  }
}, { deep: true });

watch(() => route.query, (newQuery, oldQuery) => {
    const urlTranscode = parseTranscodeModeFromQuery(newQuery);
    const oldUrlTranscode = parseTranscodeModeFromQuery(oldQuery);
    if (urlTranscode !== oldUrlTranscode) {
      const requestedMode = urlTranscode || 'native';
      if (requestedMode !== transcodeMode.value) {
        void switchTranscodeMode(requestedMode);
      }
    }
  });

watch(transcodeSwitchInProgress, (val) => {
  setTranscodeModeMenuDisabled(val);
});

watch(transcodeMode, () => {
  updateTranscodeModeMenuSelection();
});

watch(transcodeMenuAvailable, () => {
  if (player.value) {
    applyCustomSettings(player.value);
  }
});

onMounted(async () => {
  initPipSession();
  // Record the mounted file before any async prepare step so route-leave
  // detection works while Plyr is still waiting on subtitles/metadata.
  mountedPreviewKey.value = resolvePipMediaKey(props.req?.source, props.req?.path);
  loadMediaMetadata();
  if (props.previewType === 'video' || props.previewType === 'audio') {
    await preparePlyrMount();
  }
  document.addEventListener('keydown', handleKeydown);
  window.addEventListener('pagehide', onPageHide);
});

onBeforeUnmount(() => {
  // Cleanup timeouts
  for (const timeout of [toastTimeout.value,
  skipFeedbackTimer.value,
  videoDismissCloseTimer.value,
  videoDismissHintTimer.value,
  skipNextTapTimer.value,
]) {
    if (timeout) clearTimeout(timeout);
  }
  // Cleanup Plyr. Always finish listener/media-session cleanup even if a
  // teardown step throws, so an orphaned element cannot keep playing.
  disarmResumeOnNextGesture();
  try {
    destroyPlyr();
  } finally {
    clearMediaSession();
    document.removeEventListener('keydown', handleKeydown);
    window.removeEventListener('pagehide', onPageHide);
  }
});

defineExpose({ destroyPlyr });
</script>

<style >
@import url("plyr/dist/plyr.css");

/* Remove blue overlay when tapping on mobile */
.plyr,
.plyr__video-wrapper,
.plyr video {
  -webkit-tap-highlight-color: transparent;
}

.plyr__video-wrapper:focus,
.plyr video:focus {
  outline: none;
}

/* Background styles for the audio player */
.plyr-background-dark {
  background: var(--background);
}

.plyr-background-light {
  background: var(--background);
}

/**********************************
*** STYLES FOR THE MEDIA PLAYER ***
**********************************/

.plyr-video-container {
  width: 100%;
  height: 100%;
}

.plyr-viewer {
  height: 100%;
  width: 100%;
}

.plyr {
  --plyr-color-main: var(--primaryColor);
  --plyr-video-background: rgb(0 0 0 / 100%);
  --plyr-focus-visible-color: var(--primaryColor);
  --plyr-audio-control-color: #fff;
  --plyr-menu-background: rgb(0 0 0 / 70%);
  --plyr-menu-color: #fff;
  --plyr-menu-border-shadow-color: rgb(0 0 0 / 50%);
  --plyr-menu-radius: 12px;
  --plyr-menu-shadow: 0 1px 2px rgb(0 0 0 / 50%);
  --plyr-control-radius: 12px;
  --plyr-control-icon-size: 16px;
  --plyr-control-spacing: 8px;
  --plyr-control-padding: 6px;
  --plyr-tooltip-background: rgb(0 0 0 / 80%);
  --plyr-tooltip-color: #fff;
  --plyr-video-controls-background: linear-gradient(transparent,
          rgb(0 0 0 / 70%));

  overflow: visible;
  background-color: var(--alt-background);
}

.plyr__controls {
  color: var(--textPrimary);
}

/* Position/space of the buttons */
.plyr .plyr__controls {
  display: flex;
  flex-direction: row;
  gap: 8px;
  background-color: transparent;
}

.plyr .plyr__controls__items {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: nowrap;
}

/* Transitions (e.g. how much time take to hide the player UI) */
.plyr .plyr__control {
  transition: background 0.2s ease, color 0.2s ease, box-shadow 0.2s ease;
  flex-shrink: 0;
  display: flex;
  min-width: 2em;
  justify-content: center;
  align-items: center;
}

/* Progress bar with full width (audio and video) */
.plyr .plyr__progress__container {
  flex: 100%;
  margin: 0;
}

/* this is just a workaround, the own plyr poster was hiding the video poster and showing black
   when it didn't loaded (somehow happens); but summarizing, this a bug of plyr, it also loads the poster image 2 times
   cuz it sets the URL on the html video tags and in their own */
.plyr__poster {
  display: none !important;
}

/* Scrub preview popup (mounted on Plyr container / fullscreen root while scrubbing) */
.fb-scrub-preview {
  position: fixed;
  z-index: 2147483646;
  pointer-events: none;
  transform: translate(-50%, calc(-100% - 14px));
  opacity: 0;
  visibility: hidden;
  transition: opacity 0.12s ease;
}

.fb-scrub-preview--visible {
  opacity: 1;
  visibility: visible;
}

.fb-scrub-preview__frame {
  overflow: hidden;
  position: relative;
  max-height: 600px;
  max-width: 600px;
  border-radius: var(--radius-lg);
  background: var(--mediaBackground);
  border: 2px solid var(--primaryColor);
  box-shadow:
    var(--shadow-lg);
}

.fb-scrub-preview__frame::after {
  content: '';
  position: absolute;
  left: 0;
  right: 0;
  bottom: 0;
  height: 44%;
  background: linear-gradient(to top, rgb(0 0 0 / 60%), rgb(0 0 0 / 0%));
  pointer-events: none;
}

.fb-scrub-preview__frame img {
  display: block;
  width: 100%;
  height: 100%;
  object-fit: contain;
}

.fb-scrub-preview__loading {
  position: absolute;
  inset: 0;
  z-index: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--overlay);
}

.fb-scrub-preview__loading[hidden] {
  display: none;
}

/* Spinner sits above the previous frame while the next preview loads. */
.fb-scrub-preview__frame--loading:not(.fb-scrub-preview__frame--empty) .fb-scrub-preview__loading {
  background: rgb(0 0 0 / 50%);
}

.fb-scrub-preview__frame--loading:not(.fb-scrub-preview__frame--empty) img {
  opacity: 1;
}

.fb-scrub-preview__loading .loader {
  position: relative;
  z-index: 1;
}

.fb-scrub-preview__time {
  position: absolute;
  left: 50%;
  bottom: 8px;
  transform: translateX(-50%);
  z-index: 1;
  font-size: var(--text-xs);
  font-weight: var(--weight-bold);
  line-height: 1;
  color: var(--onColor);
  white-space: nowrap;
  text-shadow:
    var(--shadow-text);
  pointer-events: none;
}

.fb-scrub-preview__arrow {
  position: absolute;
  top: calc(100% - 2px);
  transform: translateX(-50%);
  width: 14px;
  height: 8px;
  pointer-events: none;
}

.fb-scrub-preview__arrow::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  width: 0;
  height: 0;
  border-left: 7px solid transparent;
  border-right: 7px solid transparent;
  border-top: 8px solid var(--primaryColor);
}

.plyr__control--overlaid {
  background: var(--plyr-video-control-background-hover, var(--primaryColor));
  border: 0;
  display: none;
  position: absolute;
  transition:
    opacity 0.2s ease-out,
    visibility 0.2s ease-out,
    transform 0.3s ease,
    box-shadow 0.3s ease !important;
  z-index: 5;
  height: 4em;
  inset: 50% auto auto 50%;
  transform: translate(-50%, -50%) !important;
  width: 4em !important;
  margin: 0 !important;
  border-radius: var(--radius-full) !important;
  pointer-events: auto;
  cursor: pointer;
  outline: none;
  box-shadow: var(--shadow-md);
}

.plyr--fullscreen-active .plyr__control--overlaid {
  top: 50% !important;
  left: 50% !important;
  transform: translate(-50%, -50%) !important;
}

/* Hide the overlaid play button in audio mode */
.plyr--audio .plyr__control--overlaid {
  display: none !important;
}

/* Big play button when pause/start the video */
.plyr--full-ui.plyr--video .plyr__control--overlaid {
  display: flex;
  justify-content: center;
  align-items: center;
}

.plyr--video .plyr__control--overlaid:hover,
.plyr--video .plyr__control--overlaid:focus-visible,
.plyr--fullscreen-active .plyr__control--overlaid:hover,
.plyr--fullscreen-active .plyr__control--overlaid:focus-visible {
  transform: translate(-50%, -50%) scale(1.05) !important;
  opacity: 1 !important;
  outline: none;
  box-shadow:
    0 0 0 2px rgb(255 255 255 / 90%),
    0 8px 25px color-mix(in srgb, var(--primaryColor) 30%, transparent),
    0 4px 12px rgb(0 0 0 / 20%);
}

.plyr.fb-overlaid--fade-in .plyr__control--overlaid {
  transition:
    opacity 0.4s ease-in-out,
    transform 0.3s ease,
    box-shadow 0.3s ease !important;
}

.plyr.fb-overlaid--fade-out .plyr__control--overlaid {
  opacity: 0 !important;
  visibility: visible !important;
  pointer-events: none !important;
  transition:
    opacity 0.4s ease-in-out,
    transform 0.3s ease,
    box-shadow 0.3s ease !important;
}

.plyr--playing:not(.plyr--hide-controls) .plyr__control--overlaid,
.plyr--playing.fb-overlaid--shown:not(.fb-overlaid--fade-out) .plyr__control--overlaid {
  opacity: 1 !important;
  visibility: visible !important;
  pointer-events: auto !important;
  transition:
    opacity 0.4s ease-in-out,
    transform 0.3s ease,
    visibility 0.2s ease-out,
    box-shadow 0.3s ease !important;
}

/* Hide center button while playing unless shown or fading out */
.plyr--playing.plyr--hide-controls:not(.fb-overlaid--shown, .fb-overlaid--fade-out)
  .plyr__control--overlaid {
  opacity: 0 !important;
  visibility: hidden !important;
  pointer-events: none !important;
}

/************
*** VIDEO ***
************/

/* Video container size */
.video-player-container {
  position: relative;
  width: 100%;
  height: 100%;
  background-color: var(--mediaBackground);
}

.video-loading-overlay {
  position: absolute;
  inset: 0;
  z-index: 6;
  display: flex;
  align-items: center;
  justify-content: center;
  pointer-events: none;
  background: var(--overlay);
}

/* Letterboxing and Plyr chrome: match cinema-style black (audio uses .audio-controls-container .plyr) */
.video-player-container .plyr {
  background-color: var(--mediaBackground);
  box-shadow: none;
}

.video-player-container .plyr .plyr__controls {
  color: var(--onColor);
}

/* Video size in the container */
.plyr.plyr--video {
  width: 100%;
  height: 100%;
}

.plyr .plyr__video-wrapper {
  touch-action: manipulation;
  cursor: pointer;
}

/* Double-tap / double-click seek feedback (left/right third of video) */
.video-skip-feedback-layer {
  position: absolute;
  inset: 0;
  z-index: 8;
  display: flex;
  align-items: center;
  justify-content: center;
  pointer-events: none;
}

.video-skip-feedback-layer--left {
  justify-content: flex-start;
  padding-left: min(22%, 7rem);
}

.video-skip-feedback-layer--right {
  justify-content: flex-end;
  padding-right: min(22%, 7rem);
}

/*
 * Global fonts.css sets `.material-symbols { font-size: 24px }`.
 * Use high specificity and flex-shrink: 0 so the flex parent cannot squeeze the glyph.
 */
.video-skip-feedback-layer i.material-symbols.video-skip-feedback-layer__icon {
  flex-shrink: 0;
  font-size: clamp(2.5rem, 7vmin, 6rem);
  line-height: 1;
  color: rgb(255 255 255 / 96%);
  filter: drop-shadow(0 2px 16px rgb(0 0 0 / 85%));
  opacity: 0;
  transform: scale(0.55);
  font-variation-settings: 'FILL' 1, 'wght' 500, 'GRAD' 0, 'opsz' 40;
}

.video-skip-feedback-layer--visible i.material-symbols.video-skip-feedback-layer__icon {
  animation: video-skip-feedback-pop 0.7s cubic-bezier(0.34, 1.56, 0.64, 1) forwards;
}

@keyframes video-skip-feedback-pop {
  0% {
    opacity: 0;
    transform: scale(0.55);
  }
  28% {
    opacity: 1;
    transform: scale(1.12);
  }
  100% {
    opacity: 0;
    transform: scale(1);
  }
}

/* Hide the captions button in audio mode */
.plyr--audio .plyr__control[data-plyr="captions"] {
  display: none !important;
}

/* Hide captions button when there are no subtitle tracks */
.video-player-container.no-captions .plyr__control[data-plyr="captions"] {
  display: none !important;
}

/*
 * Caption size: --fb-captions-font-size on .plyr (plyr-caption-size--* from JS; inherits to .plyr__captions).
 * Video: cqmin replaces vmin when supported so small players don’t use the full viewport scale.
 */
.plyr__captions {
  pointer-events: none;
  font-size: var(--fb-captions-font-size, max(20px, 4vmin));
  line-height: 150%;
  font-weight: var(--weight-bold);
  -webkit-font-smoothing: antialiased;
  color: var(--onColor);
  -webkit-text-stroke: 0.1em #000;
  paint-order: stroke fill;
  text-shadow:
    0.0625em 0.0625em 0 #000,
    -0.0625em 0.0625em 0 #000,
    -0.0625em -0.0625em 0 #000,
    0.0625em -0.0625em 0 #000,
    0 0.08em 0.2em rgb(0 0 0 / 55%);
}

.plyr.plyr-caption-size--small {
  --fb-captions-font-size: max(1em, 2.5vmin);
}

.plyr.plyr-caption-size--medium {
  --fb-captions-font-size: max(1.5em, 4vmin);
}

.plyr.plyr-caption-size--large {
  --fb-captions-font-size: max(2em, 5vmin);
}

.plyr.plyr-caption-size--xlarge {
  --fb-captions-font-size: max(2.5em, 5.5vmin);
}

.video-player-container .plyr--fullscreen-fallback .plyr__captions,
.video-player-container .plyr:fullscreen .plyr__captions {
  font-size: var(--fb-captions-font-size);
}

.plyr__caption {
  background: transparent;
  line-height: 150%;
}

/************
*** AUDIO ***
************/

.plyr.plyr--audio {
  border-radius: var(--radius-md);
  backdrop-filter: var(--panel-blur);
  background-color: var(--alt-background);
}

.audio-controls-container .plyr .plyr__controls {
  color: var(--textPrimary);
}

/* Hide some unnesary buttons on the audio player */
.plyr--audio .plyr__control[data-plyr="fullscreen"],
.plyr--audio .plyr__control[data-plyr="pip"] {
  display: none !important;
}

/* Style for audio player on mobile */
@media (width <= 768px) {
  /* Buttons container more "big" for easy touch */
  .plyr--audio .plyr__control {
    min-width: 44px;
    min-height: 44px;
  }
  .plyr--audio .plyr__progress__container {
    margin: 10px 0;
  }
  .plyr--audio .plyr__controls__items {
    justify-content: center;
    gap: 12px;
  }

  /* Play button a bit more big */
  .plyr--audio .plyr__control--play {
    transform: scale(1.25);
  }
}

/*****************************
*** ALBUM ART AND METADATA ***
*****************************/

.audio-player-container {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 1em;
  margin: 0 auto;
  padding: 1em;
  width: 100%;
  box-sizing: border-box;
  height: 100%;
  justify-content: center;
}

/* When mobile lyrics are open: push art+meta to top */
.audio-player-container--lyrics-open {
  justify-content: flex-start;
  gap: 0;
}

/* Full-area swipe / double-tap seek (album art + metadata + Plyr); skip overlay uses position absolute. */
.audio-player-container--plyr-gestures {
  position: relative;
  touch-action: manipulation;
}

.audio-player-content {
  width: 100%;
  max-width: 1500px;
  margin: 0 auto;
  padding: 0 3.5em;
  padding-bottom: 0;
  box-sizing: border-box;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: flex-start;
  overflow: hidden;
  position: relative;
}

.audio-player-container--lyrics-open .audio-player-content {
  height: auto;
  flex: none;
}

/* Left column (album art + metadata) */
.audio-left-column {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  text-align: center;
  width: 100%;
  padding: 0 2em;
  box-sizing: border-box;
  transition: width 0.4s cubic-bezier(0.25, 0.8, 0.25, 1);
  min-width: 0;
  flex-shrink: 0;
}

.panel-open .audio-left-column {
  width: 50%;
}

/* Right panel (lyrics / queue) */
.lyrics-panel {
  width: 50%;
  flex-shrink: 0;
  height: 100%;
  overflow-y: auto;
  padding: 0.5em 2em;
  color: var(--textPrimary);
  scroll-behavior: smooth;
  text-align: center;
  background: transparent;
  border-radius: var(--radius-md);
  box-sizing: border-box;
}

/* --- panel transition --- */
.panel-slide-enter-active {
  transition: opacity 0.4s cubic-bezier(0.25, 0.8, 0.25, 1);
}

.panel-slide-leave-active {
  transition: none;
}

.panel-slide-enter-from,
.panel-slide-leave-to {
  opacity: 0;
}

/* Lyrics */
.lyric-line {
  padding: 0.2em 0;
  opacity: 0.5;
  transition: opacity 0.25s ease, color 0.25s ease, font-size 0.25s ease, transform 0.25s ease;
  transform: scale(1);
  transform-origin: center;
  overflow-wrap: break-word;
  cursor: pointer;
  font-size: var(--text-lg);
}

.lyric-line:hover {
  opacity: 0.85;
}

.lyric-line.active {
  opacity: 1;
  font-weight: var(--weight-bold);
  color: var(--primaryText);
  font-size: var(--text-xl);
  animation: lyric-line-in 0.3s ease;
}

@keyframes lyric-line-in {
  0% { transform: scale(0.98); }
  100% { transform: scale(1); }
}

.lyric-word {
  display: inline-block;
  opacity: 0.4;
  transform: scale(1);
  transition: opacity 0.35s ease, transform 0.35s cubic-bezier(0.25, 0.8, 0.25, 1);
}

.lyric-word.sung {
  opacity: 1;
}

.lyric-word.current {
  transform: scale(1.06);
}

.lyrics-mobile {
  position: relative;
  display: flex;
  flex-direction: column;
  max-height: 30vh;
  margin-top: -0.5em;
  padding-top: 0;
}

.audio-player-container--lyrics-open .lyrics-mobile {
  flex: 1 1 0%;
  min-height: 0;
  max-height: none;
  margin-top: 0;
  display: flex;
  flex-direction: column;
}

.lyrics-mobile-scrollable {
  flex: 1;
  overflow-y: auto;
  padding: 0 1em;
  text-align: center;
  color: var(--textPrimary);
}

/* Hide scrollbars in lyrics */
.lyrics-scrollable,
.lyrics-mobile-scrollable,
.lyrics-panel {
  scrollbar-width: none;
}

.lyrics-scrollable::-webkit-scrollbar,
.lyrics-mobile-scrollable::-webkit-scrollbar,
.lyrics-panel::-webkit-scrollbar {
  display: none;
}

.audio-player-container--lyrics-open .lyrics-mobile-scrollable {
  flex: 1;
  min-height: 0;
}

.lyrics-mobile-scrollable .lyric-line:first-child {
  padding-top: 0;
}

.lyrics-meta-header {
  padding: 0.2em 0 0.6em;
  margin: 0;
  opacity: 0.55;
  font-size: var(--text-sm);
  font-weight: var(--weight-bold);
  letter-spacing: 0.02em;
  text-transform: uppercase;
  user-select: none;
}

.album-art-container {
  flex-shrink: 0;
  border-radius: var(--radius-lg);
  overflow: hidden;
  box-shadow: var(--shadow-lg);
  transition: width 0.3s ease;
  will-change: transform;
}

.audio-player-container--lyrics-open .album-art-container {
  width: 5em;
  height: 5em;
}

.album-art {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.album-art-fallback {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 100%;
  height: 100%;
  border-radius: var(--radius-lg);
  background: linear-gradient(115deg, var(--primaryColor), rgb(2 0 36 / 90%));
  filter: brightness(0.85);
}

.album-art-fallback i.material-symbols {
  font-size: var(--symbol-3xl);
  color: var(--onColor);
  opacity: 0.8;
  user-select: none;
}

.album-art-container.no-artwork {
  height: auto;
  aspect-ratio: 1 / 1;
}

/* Metadata */
.audio-title {
  font-size: var(--text-2xl);
  font-weight: var(--weight-bold);
  margin-bottom: var(--space-2);
  overflow-wrap: break-word;
}

.audio-metadata {
   text-align: center;
   color: var(--textPrimary);
   box-sizing: border-box;
   padding-bottom: 0;
   margin-bottom: 0;
   padding-top: var(--space-6);
   overflow-wrap: break-word;
}

.audio-artist,
.audio-album,
.audio-year {
  font-size: var(--text-lg);
  opacity: 0.8;
  margin-bottom: 5px;
  overflow-wrap: break-word;
}

.filetype-badge {
  display: inline-block;
  background: var(--primaryColor);
  color: var(--onPrimary);
  padding: 2px 8px;
  border-radius: var(--radius-md);
  font-size: 0.8em;
  margin-left: 0.5em;
  vertical-align: middle;
}

.audio-controls-container {
  width: 100%;
  border-radius: var(--radius-md);
  margin: -2px;
}

/* For small tablets and phones with big screen */
@media (width <= 740px) {
  .audio-player-container {
    padding: 0;
    padding-top: 1em;
  }
  .plyr.plyr--audio {
    padding: 1em;
    border-radius: 0;
  }
  .plyr--audio .plyr__controls {
    padding: 0;
    gap: 5px;
  }
  .album-art-container {
    margin-top: 1em;
    max-width: min(71vw);
    box-shadow: var(--shadow-lg);
  }
  .audio-player-container--lyrics-open .album-art-container {
    transition: none !important;
  }
}

@media (width <= 550px) {
  /* Hide volume buttons to made more space */
  .plyr__volume {
    display: none;
  }

  /* Time playing */
  .plyr--audio .plyr__time {
    font-size: var(--text-sm);
    margin: 0 5px;
  }
  .audio-left-column {
    padding: 0;
    margin: 0;
  }
}

/* For small screens in landscape orientation (Like a phone) */
@media (height <= 600px) and (orientation: landscape) {
  .album-art-container {
    width: min(100px, 30vh);
    height: min(100px, 30vh);
    margin: 0;
    flex-shrink: 0;
    box-shadow: var(--shadow-lg);
  }
}

/*********************
*** PLAYBACK TOAST ***
**********************/

.playback-toast {
  position: fixed;
  bottom: 50px;
  left: 50%;
  transform: translateX(-50%);
  background: var(--mediaControl);
  color: var(--onColor);
  padding: 15px 25px;
  border-radius: var(--radius-md);
  font-size: var(--text-lg);
  display: flex;
  align-items: center;
  gap: 10px;
  z-index: 10000;
  pointer-events: none;
  user-select: none;
  opacity: 0;
  transition: opacity 0.3s ease;
  box-shadow: var(--shadow-md);
}

.playback-toast.visible {
  opacity: 1;
}

.playback-toast .material-symbols {
  font-size: var(--symbol-lg);
  color: var(--onColor);
  width: 24px;
  height: 24px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.status-indicator {
  display: inline-block;
  width: 12px;
  height: 12px;
  border-radius: 50%;
  margin-left: 10px;
}

.status-on {
  background: var(--success);
}

.status-off {
  background: var(--danger);
}
</style>
