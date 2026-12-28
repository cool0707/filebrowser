<template>
  <div ref="root" class="audio-side-panel">
    <div class="panel-tabs">
      <SlidingTabs v-model="activeTab" :tabs="panelTabs" />
    </div>

    <div class="panel-content">
      <div v-if="activeTab === 'queue'" class="tab-queue">
        <PlaybackQueue embedded />
      </div>
      <div v-else-if="activeTab === 'lyrics'" class="tab-lyrics">
        <!-- Lock button -->
        <FloatingActionButton
          v-if="lyrics.length && syncedLyrics"
          icon="lock"
          :icon-outlined="lyricsScrollLocked"
          size="small"
          position-mode="absolute"
          :edge-offset="{ top: '0.5em', right: '0.5em' }"
          :auto-hide="false"
          @press="lyricsScrollLocked = !lyricsScrollLocked"
          :label="lyricsLockToggleLabel"
        />
        <!-- Scrollable area -->
        <div class="lyrics-scrollable" ref="lyricsScrollable">
          <div v-if="lyrics.length" class="lyrics-list">
            <p v-if="lyricsMeta" class="lyrics-meta-header" aria-hidden="true">{{ lyricsMeta }}</p>
            <p
              v-for="(line, index) in lyrics"
              :key="index"
              :class="{ active: syncedLyrics && lyrics[index].timestamp === lyrics[activeLyricIndex]?.timestamp, 'no-seek': !syncedLyrics }"
              class="lyric-line"
              @click.stop="syncedLyrics && emit('seek', line.timestamp)"
              @keydown.enter.stop.prevent="syncedLyrics && emit('seek', line.timestamp)"
              @keydown.space.stop.prevent="syncedLyrics && emit('seek', line.timestamp)"
              :role="syncedLyrics ? 'button' : undefined"
              :tabindex="syncedLyrics ? 0 : undefined"
              :aria-label="syncedLyrics ? `Seek to ${line.text}` : undefined"
            >
              <template v-if="index === activeLyricIndex && line.words && line.words.length">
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
          <div v-else class="no-lyrics">
            <i class="material-symbols">lyrics</i>
            <p>{{ t('player.noLyrics') }}</p>
          </div>
        </div>
      </div>
      <div v-else-if="activeTab === 'visualizer'" class="tab-visualizer">
        <FloatingActionButton
          icon="tune"
          size="small"
          position-mode="absolute"
          :edge-offset="{ top: '0.5em', right: '0.5em' }"
          :auto-hide="false"
          @press="showVisualizerSettings"
          :label="visualizerSettingsLabel"
        />
        <canvas ref="visualizerCanvas" class="visualizer-canvas"></canvas>
      </div>
    </div>
  </div>
</template>

<script>
const LAST_TAB_KEY = 'plyrSidePanelActiveTab';

const VIS_PAD_LEFT   = 34; // px reserved on the left for Y-axis (dB) labels

const VIS_PAD_BOTTOM = 18; // px reserved at the bottom for X-axis (Hz) labels

const VIS_PAD_TOP    = 10; // px top margin inside the canvas

const VIS_PAD_RIGHT  = 6; // px right margin inside the canvas

// frequency marks shown in the X-axis (in Hz)
// they are filtered at runtime to show only those inside minFrequency and maxFrequency in the config
const FREQ_LABELS = [
  { hz: 10,    label: '10'  },
  { hz: 20,    label: '20'  },
  { hz: 50,    label: '50'  },
  { hz: 100,   label: '100' },
  { hz: 200,   label: '200' },
  { hz: 500,   label: '500' },
  { hz: 1000,  label: '1k'  },
  { hz: 2000,  label: '2k'  },
  { hz: 5000,  label: '5k'  },
  { hz: 10000, label: '10k' },
  { hz: 20000, label: '20k' },
];
</script>

<script setup vapor>
import { computed, nextTick, onBeforeUnmount, onMounted, ref, useTemplateRef, watch } from "vue";
import { useI18n } from "@/i18n/index.ts";
import SlidingTabs from "@/components/settings/SlidingTabs.vue";
import PlaybackQueue from "@/components/prompts/PlaybackQueue.vue";
import FloatingActionButton from "@/components/settings/FloatingActionButton.vue";
import { mutations, state } from "@/store/index.ts";
import { visualizerConfig } from "@/utils/visualizerConfig.js";

const props = defineProps({
  lyrics: { type: Array, default: () => [] },
  lyricsMeta: { type: String, default: '' },
  activeLyricIndex: { type: Number, default: -1 },
  activeWordIndex: { type: Number, default: -1 },
  player: { type: Object, default: null },
  audioContext: { type: Object, default: null },
  audioSource: { type: Object, default: null }, // MediaElementAudioSourceNode, see https://developer.mozilla.org/en-US/docs/Web/API/MediaElementAudioSourceNode
});

const emit = defineEmits({
  seek: (timestamp) => typeof timestamp === "number",
  "needs-audio-graph": () => true,
});

const { t } = useI18n();
const rootRef = useTemplateRef("root");
const lyricsScrollableRef = useTemplateRef("lyricsScrollable");
const visualizerCanvasRef = useTemplateRef("visualizerCanvas");

const activeTab = ref((() => {
  const stored = localStorage.getItem(LAST_TAB_KEY);
  return stored && ['queue', 'lyrics', 'visualizer'].includes(stored) ? stored : 'queue';
})());
const lyricsScrollLocked = ref(false);
const resizeObserver = ref(null);
// Visualizer state
const visualizerAnalyserLeft = ref(null);
const visualizerAnalyserRight = ref(null);
const visualizerSplitter = ref(null);
const visualizerAnimationId = ref(null);
const visualizerRunId = ref(0);
const visualizerActive = ref(false);
const barFrequencyRanges = ref([]); // for each bar { start, end } indices into the FFT data
const barPositions = ref([]); // for each bar { x, width } in pixels for rendering
const drawArea = ref({ x: 0, y: 0, w: 0, h: 0 }); // pixel inside axis padding where bars are drawn
const fftDataLeft = ref(null);
const fftDataRight = ref(null);
const peaksLeft = ref([]);
const peaksRight = ref([]);
const primaryColor = ref("");
const lastAppliedConfig = ref(null);

const queueCount = computed(() => state.playbackQueue.queue.length);
const syncedLyrics = computed(() => props.lyrics.length > 0 && !props.lyrics.every(line => line.timestamp === 0));
const lyricsLockToggleLabel = computed(() => lyricsScrollLocked.value ? t('player.unlockLyrics') : t('player.lockLyrics'));
const visualizerSettingsLabel = computed(() => t('player.visualizer.settings'));

const panelTabs = computed(() => [
  {
    id: 'queue',
    icon: 'queue_music',
    label: t('player.queue'),
    title: t('player.QueuePlayback'),
    suffix: queueCount.value > 0 ? `(${queueCount.value})` : undefined,
  },
  { id: 'lyrics', icon: 'lyrics', label: t('player.lyrics') },
  { id: 'visualizer', icon: 'equalizer', label: t('player.visualizer.title') },
]);

function onWindowResize() {
  if (activeTab.value === 'visualizer' && visualizerAnalyserLeft.value) resizeVisualizer();
}

function onVisibilityChange() {
  if (activeTab.value !== 'visualizer') return;
  if (document.hidden) {
    stopVisualizer();
  } else {
    startVisualizer();
  }
}

function scrollToActiveLine() {
  if (lyricsScrollLocked.value) return;
  const el = lyricsScrollableRef.value;
  if (!el) return;
  const active = el.querySelector(".lyric-line.active");
  if (active) {
    active.scrollIntoView({ behavior: "smooth", block: "center" });
  }
}

function showVisualizerSettings() {
  mutations.showPrompt({ name: "VisualizerSettings" });
}

function applyVisualizerConfig(config) {
  const analyserL = visualizerAnalyserLeft.value;
  const analyserR = visualizerAnalyserRight.value;
  const prev = lastAppliedConfig.value;
  const audioRelevantChanged = !prev ||
    prev.fftSize !== config.fftSize ||
    prev.smoothing !== config.smoothing ||
    prev.minDecibels !== config.minDecibels ||
    prev.maxDecibels !== config.maxDecibels;
  if (analyserL && analyserR && audioRelevantChanged) {
    try {
      for (const analyser of [analyserL, analyserR]) {
        analyser.fftSize = config.fftSize;
        analyser.smoothingTimeConstant = config.smoothing;
        analyser.minDecibels = config.minDecibels;
        analyser.maxDecibels = config.maxDecibels;
      }
      const binCount = analyserL.frequencyBinCount;
      fftDataLeft.value = new Float32Array(binCount);
      fftDataRight.value = new Float32Array(binCount);
      lastAppliedConfig.value = {
        fftSize: config.fftSize,
        smoothing: config.smoothing,
        minDecibels: config.minDecibels,
        maxDecibels: config.maxDecibels,
      };
    } catch (err) {
      console.warn('Visualizer config update failed:', err);
    }
  }
  computeGeometry();
}

function onKeyDown(event) {
  // 'E' shortcut to switch between tabs more easily
  if (event.key.toLowerCase() !== 'e' || event.repeat) return;
  if (event.target.tagName === 'INPUT' || event.target.tagName === 'TEXTAREA') return;
  event.preventDefault();
  if (activeTab.value === 'queue') {
    activeTab.value = 'lyrics';
  } else if (activeTab.value === 'lyrics') {
    activeTab.value = 'visualizer';
  } else {
    activeTab.value = 'queue';
  }
}

function initVisualizer() {
  if (visualizerAnalyserLeft.value || visualizerAnalyserRight.value) return;
  if (!props.audioContext || !props.audioSource) {
    console.warn('AudioPanel: audioContext or audioSource not provided.');
    return;
  }
  let splitter = null;
  let analyserL = null;
  let analyserR = null;
  try {
    const ctx = props.audioContext;
    const source = props.audioSource;
    const { fftSize, smoothing, minDecibels, maxDecibels } = visualizerConfig;

    splitter = ctx.createChannelSplitter(2);
    source.connect(splitter);

    analyserL = ctx.createAnalyser();
    analyserL.fftSize = fftSize;
    analyserL.smoothingTimeConstant = smoothing;
    analyserL.minDecibels = minDecibels;
    analyserL.maxDecibels = maxDecibels;
    splitter.connect(analyserL, 0);

    analyserR = ctx.createAnalyser();
    analyserR.fftSize = fftSize;
    analyserR.smoothingTimeConstant = smoothing;
    analyserR.minDecibels = minDecibels;
    analyserR.maxDecibels = maxDecibels;
    splitter.connect(analyserR, 1);

    visualizerAnalyserLeft.value = analyserL;
    visualizerAnalyserRight.value = analyserR;
    visualizerSplitter.value = splitter;

    const binCount = analyserL.frequencyBinCount;
    fftDataLeft.value  = new Float32Array(binCount);
    fftDataRight.value = new Float32Array(binCount);
    lastAppliedConfig.value = { fftSize, smoothing, minDecibels, maxDecibels };

    // Read primary color once and store it
    const color = getComputedStyle(document.documentElement)
      .getPropertyValue('--primaryColor').trim();
    primaryColor.value = color;

    computeGeometry();

    if (props.audioContext.state === 'suspended') {
      props.audioContext.resume();
    }
  } catch (err) {
    // Clean up all in case it fails
    if (splitter) {
      try { props.audioSource?.disconnect(splitter); } catch (_) { /* ignore */ }
      try { splitter.disconnect(); } catch (_) { /* ignore */ }
    }
    if (analyserL) {
      try { splitter?.disconnect(analyserL); } catch (_) { /* ignore */ }
      try { analyserL.disconnect(); } catch (_) { /* ignore */ }
    }
    if (analyserR) {
      try { splitter?.disconnect(analyserR); } catch (_) { /* ignore */ }
      try { analyserR.disconnect(); } catch (_) { /* ignore */ }
    }
    visualizerAnalyserLeft.value = null;
    visualizerAnalyserRight.value = null;
    visualizerSplitter.value = null;
    fftDataLeft.value = null;
    fftDataRight.value = null;
    peaksLeft.value = [];
    peaksRight.value = [];
    console.warn('Visualizer init failed:', err);
  }
}

function startVisualizer() {
  initVisualizer();
  if (!visualizerAnalyserLeft.value || !visualizerAnalyserRight.value || visualizerActive.value) return;
  visualizerActive.value = true;
  visualizerRunId.value += 1;
  resizeVisualizer();
  drawVisualizer(visualizerRunId.value);
}

function stopVisualizer() {
  visualizerRunId.value += 1;
  if (visualizerAnimationId.value) {
    cancelAnimationFrame(visualizerAnimationId.value);
    visualizerAnimationId.value = null;
  }
  visualizerActive.value = false;
}

function fullCleanup() {
  stopVisualizer();
  const analysers = [visualizerAnalyserLeft.value, visualizerAnalyserRight.value];
  for (const analyser of analysers) {
    if (analyser) {
      try { props.audioSource?.disconnect(analyser); } catch (_) { /* ignore */ }
      try { analyser.disconnect(); } catch (_) { /* ignore */ }
    }
  }
  if (visualizerSplitter.value) {
    try { props.audioSource?.disconnect(visualizerSplitter.value); } catch (_) { /* ignore */ }
    try { visualizerSplitter.value.disconnect(); } catch (_) { /* ignore */ }
    visualizerSplitter.value = null;
  }
  visualizerAnalyserLeft.value = null;
  visualizerAnalyserRight.value = null;
  fftDataLeft.value = null;
  fftDataRight.value = null;
  peaksLeft.value = [];
  peaksRight.value = [];
}

function computeGeometry() {
  const analyser = visualizerAnalyserLeft.value || visualizerAnalyserRight.value;
  if (!analyser) return;
  const canvas = visualizerCanvasRef.value;
  if (!canvas) return;
  const width  = canvas.clientWidth;
  const height = canvas.clientHeight;
  if (width === 0 || height === 0) return;

  const { barCount, minFrequency, maxFrequency, showScales } = visualizerConfig;
  // compute padding based on showScales
  const padLeft   = showScales ? VIS_PAD_LEFT   : 0;
  const padRight  = showScales ? VIS_PAD_RIGHT  : 0;
  const padTop    = showScales ? VIS_PAD_TOP    : 0;
  const padBottom = showScales ? VIS_PAD_BOTTOM : 0;

  // drawable area inside the axis padding – this is where bars live
  const drawW = width  - padLeft - padRight;
  const drawH = height - padTop  - padBottom;
  if (drawW <= 0 || drawH <= 0) return;
  drawArea.value = { x: padLeft, y: padTop, w: drawW, h: drawH };

  const halfCount = Math.floor(barCount / 2);

  const gap       = 1.5;
  const centerGap = gap;
  const centerX   = padLeft + drawW / 2; // pixel x of the stereo axis
  const sideWidth = drawW / 2 - centerGap / 2;
  // Bar width
  const barWidth  = (sideWidth - (halfCount - 1) * gap) / halfCount;
  if (barWidth <= 0) return;

  barPositions.value = [];

  // left-channel bars: bar 0 is nearest to centre (lowest freq), the bar halfCount-1 is at the left edge (highest freq)
  for (let i = 0; i < halfCount; i++) {
    const x = (centerX - centerGap / 2 - barWidth) - i * (barWidth + gap);
    barPositions.value.push({ x, width: barWidth, side: 'left' });
  }
  // right-channel bars: same, but at the contrary sides
  for (let i = 0; i < halfCount; i++) {
    const x = (centerX + centerGap / 2) + i * (barWidth + gap);
    barPositions.value.push({ x, width: barWidth, side: 'right' });
  }

  // compute frequency bin ranges using a true logarithmic scale.
  const sampleRate  = props.audioContext?.sampleRate ?? 44100;
  const maxFreqLimit     = sampleRate / 2;
  const binHz       = sampleRate / analyser.fftSize; // Hz per FFT bin
  const bufferLength = analyser.frequencyBinCount;   // = fftSize / 2
  const logMin = Math.log10(Math.max(1, minFrequency));
  const logMax = Math.log10(Math.min(maxFreqLimit, maxFrequency));

  barFrequencyRanges.value = [];
  for (let i = 0; i < halfCount; i++) {
    const t0 = i / halfCount;
    const t1 = (i + 1) / halfCount;
    const fStart   = 10 ** (logMin + t0 * (logMax - logMin));
    const fEnd     = 10 ** (logMin + t1 * (logMax - logMin));
    const binStart = Math.max(1, Math.round(fStart / binHz));
    const binEnd   = Math.min(bufferLength - 1, Math.round(fEnd / binHz));
    const centerHz = Math.sqrt(fStart * fEnd);
    barFrequencyRanges.value.push({
      start:    binStart,
      end:      Math.max(binStart + 1, binEnd),
      centerHz,
    });
  }
  peaksLeft.value  = new Array(halfCount).fill(0);
  peaksRight.value = new Array(halfCount).fill(0);
}

function drawVisualizer(runId) {
  if (runId !== visualizerRunId.value) return;
  if (!visualizerActive.value || activeTab.value !== 'visualizer') return;
  if (!visualizerAnalyserLeft.value || !visualizerAnalyserRight.value) {
    visualizerAnimationId.value = requestAnimationFrame(() => drawVisualizer(runId));
    return;
  }

  const canvas = visualizerCanvasRef.value;
  if (!canvas) {
    visualizerAnimationId.value = requestAnimationFrame(() => drawVisualizer(runId));
    return;
  }
  const ctx    = canvas.getContext('2d');
  if (!ctx) {
    visualizerAnimationId.value = requestAnimationFrame(() => drawVisualizer(runId));
    return;
  }
  const width  = canvas.clientWidth;
  const height = canvas.clientHeight;
  if (width === 0 || height === 0) {
    visualizerAnimationId.value = requestAnimationFrame(() => drawVisualizer(runId));
    return;
  }

  const { barCount, minDecibels, maxDecibels } = visualizerConfig;
  const halfCount = Math.floor(barCount / 2);

  // ensure geometry is ready before using arrays
  if (
    barFrequencyRanges.value.length !== halfCount ||
    barPositions.value.length !== halfCount * 2
  ) {
    computeGeometry();
    visualizerAnimationId.value = requestAnimationFrame(() => drawVisualizer(runId));
    return;
  }

  // values are real decibel numbers (negative, e.g. -45.3 dBFS)
  // -Infinity is returned for bins with no signal
  const dataL = fftDataLeft.value;
  const dataR = fftDataRight.value;
  visualizerAnalyserLeft.value.getFloatFrequencyData(dataL);
  visualizerAnalyserRight.value.getFloatFrequencyData(dataR);

  ctx.clearRect(0, 0, width, height);
  drawAxes(ctx);

  ctx.shadowBlur  = 4;
  ctx.shadowColor = 'rgba(255,255,255,0.06)';

  const { y: drawY, h: drawH } = drawArea.value;
  const dbRange = maxDecibels - minDecibels;

  // low‑frequency boost
  for (let i = 0; i < halfCount; i++) {
    const { start, end } = barFrequencyRanges.value.at(i);

    // average dBFS values across all FFT bins that fall in this bar's frequency range
    let sumL = 0, sumR = 0, count = 0;
    for (let f = start; f < end; f++) {
      const dbL = dataL.at(f);
      const dbR = dataR.at(f);
      sumL += Number.isFinite(dbL) ? 10 ** (dbL / 10) : 0;
      sumR += Number.isFinite(dbR) ? 10 ** (dbR / 10) : 0;
      count++;
    }
    const avgDbL = count > 0 && sumL > 0 ? 10 * Math.log10(sumL / count) : minDecibels;
    const avgDbR = count > 0 && sumR > 0 ? 10 * Math.log10(sumR / count) : minDecibels;

    // normalise dBFS, so the bars directly reflect the audio level
    const normL = Math.max(0, Math.min(1, (avgDbL - minDecibels) / dbRange));
    const normR = Math.max(0, Math.min(1, (avgDbR - minDecibels) / dbRange));

    const barHeightL = Math.max(2, normL * drawH);
    const barHeightR = Math.max(2, normR * drawH);
    const leftBar  = barPositions.value.at(i);
    const rightBar = barPositions.value.at(halfCount + i);

    drawBar(ctx, leftBar.x,  drawY + drawH - barHeightL, leftBar.width,  barHeightL);
    drawBar(ctx, rightBar.x, drawY + drawH - barHeightR, rightBar.width, barHeightR);
    updatePeak(i, normL, 'left');
    updatePeak(i, normR, 'right');
  }
  drawPeaks(ctx);
  ctx.shadowBlur = 0;
  visualizerAnimationId.value = requestAnimationFrame(() => drawVisualizer(runId));
}

// Draw the Y-axis (dB) grid lines & labels on the left and the X-axis (Hz) in the bottom.
function drawAxes(ctx) {
  const { showScales } = visualizerConfig;
  if (!showScales) return;

  const { x: drawX, y: drawY, w: drawW, h: drawH } = drawArea.value;
  const { minDecibels, maxDecibels, minFrequency, maxFrequency } = visualizerConfig;
  const halfCount = Math.floor(visualizerConfig.barCount / 2);
  const dbRange   = maxDecibels - minDecibels;

  ctx.save();
  ctx.font = '10px system-ui, -apple-system, sans-serif';

  const labelColor = 'rgba(255,255,255,0.45)';
  const gridColor  = 'rgba(255,255,255,0.07)';

  const dbStep  = 20; // dB between each grid line (gives 0, -20, -40, -60, -80, -100 for the default range)
  const dbStart = Math.ceil(minDecibels / dbStep) * dbStep;
  for (let db = dbStart; db <= maxDecibels; db += dbStep) {
    const norm = (db - minDecibels) / dbRange;
    const y    = drawY + drawH - norm * drawH;

    ctx.strokeStyle = gridColor;
    ctx.lineWidth   = 1;
    ctx.beginPath();
    ctx.moveTo(drawX,         y);
    ctx.lineTo(drawX + drawW, y);
    ctx.stroke();
    ctx.fillStyle    = labelColor;
    ctx.textAlign    = 'right';
    ctx.textBaseline = 'middle';
    ctx.fillText(`${db}`, drawX - 4, y);
  }

  // convert a target frequency (Hz) to a pixel in x by interpolating between the bar positions
  const sampleRate = props.audioContext?.sampleRate ?? 44100;
  const maxFreqLimit    = sampleRate / 2;
  const effectiveMaxFrequency = Math.min(maxFreqLimit, maxFrequency);
  const logMin  = Math.log10(Math.max(1, minFrequency));
  const logMax  = Math.log10(effectiveMaxFrequency);
  const logRange = logMax - logMin;
  const xAxisY   = drawY + drawH + 13;
  const hzToBarX = (hz, offset) => {
    const clamped = Math.max(minFrequency, Math.min(effectiveMaxFrequency, hz));
    const t       = (Math.log10(clamped) - logMin) / logRange; // 0 = low, 1 = high
    const barIdx  = t * (halfCount - 1);
    const i0 = Math.max(0, Math.min(halfCount - 2, Math.floor(barIdx)));
    const i1 = i0 + 1;
    const frac = barIdx - i0;
    const p0 = barPositions.value.at(offset + i0);
    const p1 = barPositions.value.at(offset + i1);
    if (!p0 || !p1) return null;
    const x0 = p0.x + p0.width / 2;
    const x1 = p1.x + p1.width / 2;
    return x0 + frac * (x1 - x0);
  };

  const visibleTicks = FREQ_LABELS.filter(t => t.hz >= minFrequency && t.hz <= effectiveMaxFrequency);

  ctx.fillStyle    = labelColor;
  ctx.textBaseline = 'alphabetic';
  ctx.textAlign    = 'center';

  const drawnPositions = [];

  const shouldDraw = (x) => {
    const MIN_DIST = 22; // px – if two labels are closer than this skip the second
    for (const pos of drawnPositions) {
      if (Math.abs(pos - x) < MIN_DIST) return false;
    }
    return true;
  };

  // right half - ascending hz means x increases (center to right edge)
  let lastXRight = Number.NEGATIVE_INFINITY;
  for (const { hz, label } of visibleTicks) {
    const x = hzToBarX(hz, halfCount);
    if (x === null || x - lastXRight < 20) continue; // if too near on this side, skip
    if (!shouldDraw(x)) continue; // also skip if is too close to a label from the other side
    drawnPositions.push(x);
    lastXRight = x;
    ctx.fillText(label, x, xAxisY);
  }

  // left half - ascending hz means x decreases (center to left edge)
  let lastXLeft = Number.POSITIVE_INFINITY;
  for (const { hz, label } of visibleTicks) {
    const x = hzToBarX(hz, 0);
    if (x === null || lastXLeft - x < 20) continue;
    if (!shouldDraw(x)) continue;
    drawnPositions.push(x);
    lastXLeft = x;
    ctx.fillText(label, x, xAxisY);
  }

  ctx.restore();
}

function drawBar(ctx, x, y, width, height) {
  if (height <= 1) return;
  // Use primary color directly
  ctx.fillStyle = primaryColor.value;
  const radius = Math.min(3, width / 2);
  if (ctx.roundRect) {
    ctx.beginPath();
    ctx.roundRect(x, y, width, height, radius);
    ctx.fill();
  } else {
    ctx.fillRect(x, y, width, height);
  }
}

function updatePeak(index, currentNorm, side) {
  const peaks = side === 'left' ? peaksLeft.value : peaksRight.value;
  const decay = 0.98;
  const prev = peaks.at(index) ?? 0;
  const newValue = Math.max(currentNorm, prev * decay);
  peaks[index] = newValue;
}

function drawPeaks(ctx) {
  const { showPeaks } = visualizerConfig;
  if (!showPeaks) return;

  const { y: drawY, h: drawH } = drawArea.value;
  const halfCount = peaksLeft.value.length;
  for (let i = 0; i < halfCount; i++) {
    const peakL = peaksLeft.value.at(i);
    const peakR = peaksRight.value.at(i);
    if (peakL > 0.01) {
      const leftBar = barPositions.value.at(i);
      const peakY = drawY + drawH - peakL * drawH;
      ctx.fillStyle = 'rgba(255,255,255,0.85)'; // white peak indicators
      ctx.fillRect(leftBar.x, peakY - 1, leftBar.width, 2);
    }
    if (peakR > 0.01) {
      const rightBar = barPositions.value.at(halfCount + i);
      const peakY = drawY + drawH - peakR * drawH;
      ctx.fillStyle = 'rgba(255,255,255,0.85)'; // white peak indicators
      ctx.fillRect(rightBar.x, peakY - 1, rightBar.width, 2);
    }
  }
}

function resizeVisualizer() {
  const canvas = visualizerCanvasRef.value;
  if (!canvas) return;
  const container = canvas.parentElement;
  if (!container) return;
  const rect = container.getBoundingClientRect();
  const dpr = window.devicePixelRatio || 1;
  const w = rect.width;
  const h = rect.height;
  if (w > 0 && h > 0) {
    canvas.width = w * dpr;
    canvas.height = h * dpr;
    canvas.style.width = `${w}px`;
    canvas.style.height = `${h}px`;
    const ctx = canvas.getContext('2d');
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    computeGeometry();
  }
}

watch(activeTab, async (val) => {
  // Persist to localStorage
  localStorage.setItem(LAST_TAB_KEY, val);
  if (val === "visualizer") {
    if (!props.audioContext || !props.audioSource) {
      emit("needs-audio-graph");
    }
    nextTick(startVisualizer);
    return;
  }
  stopVisualizer();
  // Scroll to active line when switching to lyrics
  if (val === 'lyrics') {
    await nextTick();
    scrollToActiveLine();
  }
});

watch(() => props.activeLyricIndex, async () => {
  if (activeTab.value === "lyrics") {
    await nextTick();
    scrollToActiveLine();
  }
});

watch(() => props.lyrics, async () => {
  if (activeTab.value === 'lyrics' && props.lyrics.length) {
    await nextTick();
    scrollToActiveLine();
  }
}, { immediate: true });

watch(lyricsScrollLocked, async (val) => {
  if (!val && activeTab.value === 'lyrics' && props.lyrics.length) {
    await nextTick();
    scrollToActiveLine();
  }
});

watch(() => visualizerConfig, (config) => {
  applyVisualizerConfig(config);
}, { deep: true });

watch(() => props.player, (newPlayer, oldPlayer) => {
  if (oldPlayer) {
    fullCleanup();
  }
  if (newPlayer && activeTab.value === 'visualizer') {
    if (!props.audioContext || !props.audioSource) {
      emit("needs-audio-graph");
    }
    nextTick(startVisualizer);
  }
}, { immediate: true });

onMounted(async () => {
  document.addEventListener('keydown', onKeyDown);
  resizeObserver.value = new ResizeObserver(() => {
    if (activeTab.value === 'visualizer' && visualizerAnalyserLeft.value) resizeVisualizer();
  });
  window.addEventListener('resize', onWindowResize);
  document.addEventListener('visibilitychange', onVisibilityChange);
  await nextTick();
  const container = rootRef.value?.querySelector('.tab-visualizer');
  if (container) resizeObserver.value.observe(container);
});

onBeforeUnmount(() => {
  document.removeEventListener('keydown', onKeyDown);
  resizeObserver.value?.disconnect();
  window.removeEventListener('resize', onWindowResize);
  document.removeEventListener('visibilitychange', onVisibilityChange);
  stopVisualizer();
  fullCleanup();
});
</script>

<style scoped>
.audio-side-panel {
  display: flex;
  flex-direction: column;
  max-height: 65vh;
  background: color-mix(in srgb, var(--alt-background) 20%, var(--background) 20%);
  border-radius: var(--radius-md);
  overflow: hidden;
  box-shadow: var(--shadow-md);
}

.panel-tabs {
  padding: 0.5em;
  border-bottom: 1px solid var(--divider);
}

.panel-content {
  flex: 1;
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

.tab-queue,
.tab-lyrics,
.tab-visualizer {
  height: 100%;
}

.tab-queue {
  display: flex;
  flex-direction: column;
}

.tab-lyrics {
  position: relative;
  display: flex;
  flex-direction: column;
}

/* Scrollable wrapper */
.lyrics-scrollable {
  flex: 1;
  overflow-y: auto;
  min-height: 0;
}

.tab-queue :deep(.card-content) {
  flex: 1;
  overflow-y: auto;
  padding: 0.5em;
  margin: 0;
}

.tab-queue :deep(.card-actions) {
  flex-shrink: 0;
  display: flex;
  justify-content: flex-end;
  padding: 0.25em;
}

.tab-queue :deep(.card-actions .button--flat) {
  background: transparent;
}

.lyrics-list {
  padding-top: 1em;
  padding-bottom: 1em;
  text-align: center;
  color: var(--textPrimary);
}

.lyrics-meta-header {
  padding: 0 0 0.6em;
  margin: 0;
  opacity: 0.55;
  font-size: var(--text-xs);
  font-weight: var(--weight-bold);
  letter-spacing: 0.02em;
  text-transform: uppercase;
  cursor: default;
  user-select: none;
}

.lyric-line {
  padding: 0.5em 0;
  opacity: 0.6;
  cursor: pointer;
  transition: opacity 0.25s ease, color 0.25s ease, font-size 0.25s ease, transform 0.25s ease;
  transform: scale(1);
  transform-origin: center;
  font-size: var(--text-lg);
}

.lyric-line:hover {
  opacity: 1;
}

.lyric-line.active {
  opacity: 1;
  font-weight: var(--weight-normal);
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
  opacity: 1;
  transform: scale(1.05);
}

.no-lyrics {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 100%;
  color: var(--textSecondary);
  gap: 0.5em;
}

.no-lyrics i {
  font-size: var(--symbol-2xl);
  opacity: 0.5;
}

.lyric-line.no-seek {
  cursor: default;
}

.tab-visualizer {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
  height: 100%;
  padding: 0.5em;
  box-sizing: border-box;
}

.visualizer-canvas {
  width: 100%;
  height: 100%;
  border-radius: var(--radius-md);
  background: var(--hoverOverlay);
  display: block;
}
</style>
