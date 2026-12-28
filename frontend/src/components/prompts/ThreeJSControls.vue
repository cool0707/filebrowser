<template>
  <div class="card-content no-buttons">
    <div v-if="!isMobile" class="shortcut-section">
      <h3 class="section-title">⌨️ {{ $t("threejs.keyboard") }}</h3>
      <div class="shortcut-item">
        <kbd>{{ $t("general.space") }}</kbd>
        <span>{{ spaceText }}</span>
      </div>
      <div class="shortcut-item">
        <kbd>R</kbd>
        <span>{{ $t("general.reset") }}</span>
      </div>
      <div class="shortcut-item">
        <kbd>Q / E</kbd>
        <span>{{ $t("threejs.rotateY") }}</span>
      </div>
      <div class="shortcut-item">
        <kbd>W / S</kbd>
        <span>{{ $t("threejs.rotateX") }}</span>
      </div>
      <div class="shortcut-item">
        <kbd>+ / -</kbd>
        <span>{{ $t("general.zoom") }}</span>
      </div>
    </div>
    <div class="shortcut-section">
      <h3 class="section-title">🎨 {{ $t("general.background") }}</h3>
      <div class="color-control">
        <input
          type="color"
          :value="backgroundColor"
          @input="handleBackgroundChange"
          class="color-picker-input"
          :title="$t('threejs.changeBackground')"
        />
        <span class="color-label">{{ $t("threejs.changeBackground") }}</span>
      </div>
    </div>
  </div>
</template>

<script>
export default {
  name: "threeJSControls",
  props: {
    promptId: {
      type: [String, Number],
      default: null,
    },
    backgroundColor: {
      type: String,
      required: true,
    },
    isMobile: {
      type: Boolean,
      default: false,
    },
    hasAnimations: {
      type: Boolean,
      default: false,
    },
  },
  emits: {
    "update:backgroundColor": (color) => typeof color === "string",
  },
  computed: {
    spaceText() {
      return this.hasAnimations
        ? this.$t("general.playPause")
        : this.$t("threejs.autoRotate");
    },
  },
  methods: {
    handleBackgroundChange(event) {
      this.$emit('update:backgroundColor', event.target.value);
    },
  },
};
</script>

<style scoped>
.card-content {
  min-width: 300px;
  overflow-y: auto;
}

.shortcut-section {
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
  margin-bottom: var(--space-6);
}

.shortcut-section:last-child {
  margin-bottom: 0;
}

.shortcut-item kbd {
  display: inline-block;
  min-width: 80px;
  padding: var(--space-1) var(--space-3);
  font-family: monospace;
  font-size: var(--text-sm);
  font-weight: var(--weight-normal);
  line-height: 1.2;
  color: var(--textPrimary);
  background-color: var(--surfaceSecondary);
  border: 1px solid var(--divider);
  border-radius: var(--radius-sm);
  text-align: center;
}

.color-control {
  display: flex;
  align-items: center;
  gap: var(--space-4);
  padding: var(--space-2);
}

.color-picker-input {
  width: 50px;
  height: 35px;
  border: 1px solid var(--divider);
  border-radius: var(--radius-sm);
  cursor: pointer;
  background: transparent;
}

.color-picker-input::-webkit-color-swatch-wrapper {
  padding: 0;
}

.color-picker-input::-webkit-color-swatch {
  border: none;
  border-radius: var(--radius-sm);
}

.color-label {
  font-size: var(--text-sm);
  color: var(--textSecondary);
}

/* Responsive adjustments */
@media (width <= 768px) {
  .shortcut-item kbd {
    min-width: 70px;
    font-size: var(--text-xs);
  }
}
</style>
