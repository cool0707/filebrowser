<template>
  <div
    v-if="visible"
    class="profile-enforce-row toggle-row toggle-row--enforced border-radius"
    :class="{ disabled: disabled }"
  >
    <label class="enforced-label" :for="inputId">{{ enforcedLabelText }}</label>
    <label class="switch">
      <input
        :id="inputId"
        type="checkbox"
        :checked="enforced"
        :disabled="disabled"
        :aria-label="enforcedLabelText"
        @change="onChange"
      />
      <span class="slider"></span>
      <span class="hidden">{{ enforcedLabelText }}</span>
    </label>
  </div>
</template>

<script>
let idCounter = 0;

export default {
  name: "ProfileEnforceSwitch",
  props: {
    enforced: {
      type: Boolean,
      default: false,
    },
    disabled: {
      type: Boolean,
      default: false,
    },
    visible: {
      type: Boolean,
      default: true,
    },
    targetLabel: {
      type: String,
      default: "",
    },
  },
  emits: {
    "update:enforced": (enforced) => typeof enforced === "boolean",
  },
  data() {
    idCounter += 1;
    return {
      inputId: `profile-enforce-${idCounter}`,
    };
  },
  computed: {
    enforcedLabelText() {
      if (this.targetLabel) {
        return `${this.$t("general.enforce")}: ${this.targetLabel}`;
      }
      return this.$t("general.enforce");
    },
  },
  methods: {
    onChange(event) {
      this.$emit("update:enforced", event.target.checked);
    },
  },
};
</script>

<style scoped>
.profile-enforce-row {
  margin-top: 0;
}

.profile-enforce-row.disabled {
  opacity: 0.5;
}

.enforced-label {
  flex: 1;
  min-width: 0;
  padding-right: var(--space-3);
  cursor: pointer;
  user-select: none;
  font-size: var(--text-base);
}
</style>
