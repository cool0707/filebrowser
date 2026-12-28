<template>
  <div class="card-content visualizer-settings-content settings-items">
    <div class="setting-row item">
      <div class="setting-label">
        <label for="vis-bar-count">{{ t("player.visualizer.barCount") }}</label>
        <HelpTooltipIcon :text="t('player.visualizer.barCountDescription')" />
      </div>
      <div class="setting-control">
        <input
          id="vis-bar-count"
          type="number"
          class="input"
          v-model.number="barCount"
          min="2"
          max="200"
          :aria-label="t('player.visualizer.barCount')"
        />
      </div>
    </div>
    <div class="setting-row item">
      <div class="setting-label">
        <span id="vis-fft-size-label">{{ t("player.visualizer.fftSize") }}</span>
        <HelpTooltipIcon :text="t('player.visualizer.fftSizeDescription')" />
      </div>
      <div class="setting-control">
        <ExpandDropdown
          :options="fftSizeOptions"
          v-model="fftSize"
          :aria-label="t('player.visualizer.fftSize')"
        />
      </div>
    </div>
    <div class="setting-row item">
      <div class="setting-label">
        <span id="vis-min-freq-label">{{ t("player.visualizer.minFrequency") }}</span>
        <HelpTooltipIcon :text="t('player.visualizer.minFrequencyDescription')" />
      </div>
      <div class="setting-control">
        <ExpandDropdown
          :options="minFrequencyOptions"
          v-model="minFrequency"
          :aria-label="t('player.visualizer.minFrequency')"
        />
      </div>
    </div>
    <div class="setting-row item">
      <div class="setting-label">
        <span id="vis-max-freq-label">{{ t("player.visualizer.maxFrequency") }}</span>
        <HelpTooltipIcon :text="t('player.visualizer.maxFrequencyDescription')" />
      </div>
      <div class="setting-control">
        <ExpandDropdown
          :options="maxFrequencyOptions"
          v-model="maxFrequency"
          :aria-label="t('player.visualizer.maxFrequency')"
        />
      </div>
    </div>
    <div class="setting-row slider-setting item">
      <div class="setting-label">
        <label for="vis-smoothing">{{ t("player.visualizer.smoothing") }}</label>
        <HelpTooltipIcon :text="t('player.visualizer.smoothingDescription')" />
      </div>
      <div class="setting-control slider-setting-value">
        <input id="vis-smoothing" type="range" min="0" max="1" step="0.01" v-model.number="smoothing" />
        <span class="slider-value">{{ smoothing.toFixed(2) }}</span>
      </div>
    </div>
    <div class="setting-row slider-setting item">
      <div class="setting-label">
        <label for="vis-min-db">{{ t("player.visualizer.minDecibels") }}</label>
        <HelpTooltipIcon :text="t('player.visualizer.minDecibelsDescription')" />
      </div>
      <div class="setting-control slider-setting-value">
        <input id="vis-min-db" type="range" min="-120" max="-60" step="1" v-model.number="minDecibels" />
        <span class="slider-value">{{ minDecibels }}</span>
      </div>
    </div>
    <div class="setting-row slider-setting item">
      <div class="setting-label">
        <label for="vis-max-db">{{ t("player.visualizer.maxDecibels") }}</label>
        <HelpTooltipIcon :text="t('player.visualizer.maxDecibelsDescription')" />
      </div>
      <div class="setting-control slider-setting-value">
        <input id="vis-max-db" type="range" min="-40" max="20" step="1" v-model.number="maxDecibels" />
        <span class="slider-value">{{ maxDecibels }}</span>
      </div>
    </div>
    <ToggleSwitch
      class="item"
      :name="t('player.visualizer.showScales')"
      :description="t('player.visualizer.showScalesDescription')"
      v-model="showScales"
    />
    <ToggleSwitch
      class="item"
      :name="t('player.visualizer.showPeaks')"
      :description="t('player.visualizer.showPeaksDescription')"
      v-model="showPeaks"
    />
  </div>
  <DialogActions
    :cancel-label="t('player.visualizer.resetDefaults')"
    @cancel="resetVisualizerConfig"
    :confirm-label="t('general.ok')"
    @confirm="closeTopPrompt"
  />
</template>

<script setup vapor>
import { computed, ref } from "vue";
import { useI18n } from "@/i18n/index.ts";
import HelpTooltipIcon from "@/components/HelpTooltipIcon.vue";
import { mutations } from "@/store/index.ts";
import { visualizerConfig, saveVisualizerConfig, resetVisualizerConfig as resetVisualizerConfigUtil } from "@/utils/visualizerConfig.js";
import ExpandDropdown from "@/components/settings/ExpandDropdown.vue";
import ToggleSwitch from "@/components/settings/ToggleSwitch.vue";
import DialogActions from "@/components/DialogActions.vue";

defineProps({
  promptId: { type: [String, Number], default: null },
});

function freqOptions(values) {
  return values.map((value) => ({ value, label: `${value} Hz` }));
}

const { t } = useI18n();

const fftSizeOptions = ref([1024, 2048, 4096, 8192, 16384, 32768].map((value) => ({ value, label: `${value}` })));
const minFrequencyOptions = ref(freqOptions([20, 30, 40, 50]));
const maxFrequencyOptions = ref(freqOptions([8000, 10000, 15000, 20000, 22050]));

const barCount = computed({
  get: () => { return visualizerConfig.barCount; },
  set: (value) => {
    const clamped = Math.min(200, Math.max(2, Math.round(value) || 0));
    saveVisualizerConfig({ barCount: clamped });
  },
});

const fftSize = computed({
  get: () => { return visualizerConfig.fftSize; },
  set: (value) => { saveVisualizerConfig({ fftSize: Number(value) }); },
});

const minFrequency = computed({
  get: () => { return visualizerConfig.minFrequency; },
  set: (value) => { saveVisualizerConfig({ minFrequency: Number(value) }); },
});

const maxFrequency = computed({
  get: () => { return visualizerConfig.maxFrequency; },
  set: (value) => { saveVisualizerConfig({ maxFrequency: Number(value) }); },
});

const smoothing = computed({
  get: () => { return visualizerConfig.smoothing; },
  set: (value) => { saveVisualizerConfig({ smoothing: value }); },
});

const minDecibels = computed({
  get: () => { return visualizerConfig.minDecibels; },
  set: (value) => { saveVisualizerConfig({ minDecibels: value }); },
});

const maxDecibels = computed({
  get: () => { return visualizerConfig.maxDecibels; },
  set: (value) => { saveVisualizerConfig({ maxDecibels: value }); },
});

const showScales = computed({
  get: () => { return visualizerConfig.showScales; },
  set: (value) => { saveVisualizerConfig({ showScales: value }); },
});

const showPeaks = computed({
  get: () => { return visualizerConfig.showPeaks; },
  set: (value) => { saveVisualizerConfig({ showPeaks: value }); },
});

function closeTopPrompt() {
  mutations.closeTopPrompt();
}

function resetVisualizerConfig() {
  resetVisualizerConfigUtil();
}
</script>

<style scoped>
.settings-items .item {
  padding-top: var(--space-3);
  padding-bottom: var(--space-3);
}

.visualizer-settings-content {
  display: flex;
  flex-direction: column;
  min-width: 0;
  padding: 0 var(--space-3);
}

.setting-row label,
.setting-row span[id$="-label"] {
  color: var(--textPrimary);
  font-size: var(--text-base);
  flex-shrink: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.slider-setting {
  align-items: center;
}

.slider-setting-value {
  align-items: center;
  gap: var(--space-2);
}

.slider-setting-value input[type="range"] {
  flex: 1;
}

.slider-value {
  flex-shrink: 0;
  min-width: 2.8em;
  text-align: right;
  font-variant-numeric: tabular-nums;
  color: var(--textSecondary);
  font-size: var(--text-sm);
}
</style>
