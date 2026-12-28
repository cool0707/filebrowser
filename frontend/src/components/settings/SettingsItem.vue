<template>
    <div class="settings-group">
        <div v-if="!hidden" class="settings-group-title button" :class="{ 'unclickable': !collapsable }"
            @click="collapsable ? toggleCollapse() : null">
            <h3>{{ title }}</h3>
            <i v-if="collapsable" class="material-symbols-outlined collapse-icon" :class="{ 'rotated': !actuallyCollapsed }">
                expand_more
            </i>
        </div>

        <transition :css="false" @enter="collapseEnter" @leave="collapseLeave">
            <div v-show="!actuallyCollapsed" class="settings-content">
                <slot></slot>
            </div>
        </transition>
    </div>
</template>

<script setup vapor>
import { computed, inject, ref, watch } from "vue";
import { SETTINGS_ACCORDION_KEY } from "./settingsAccordion.js";
import { collapseEnter, collapseLeave } from "@/utils/transitions.ts";

const props = defineProps({
  title: {
    type: String,
    required: true
  },
  collapsable: {
    type: Boolean,
    default: false
  },
  hidden: {
    type: Boolean,
    default: false
  },
  startCollapsed: {
    type: Boolean,
    default: false
  },
  /** When true, only one section in a parent SettingsAccordion may be open at a time. */
  accordion: {
    type: Boolean,
    default: false,
  },
  /** Section id within a SettingsAccordion; required when accordion is true. */
  name: {
    type: String,
    default: null,
  },
});

const emit = defineEmits({
  toggled: (state) => typeof state === 'string' || typeof state === 'boolean',
});

const settingsAccordion = inject(SETTINGS_ACCORDION_KEY, null);

const isCollapsed = ref(props.startCollapsed);

const inAccordion = computed(() => props.accordion && settingsAccordion && props.name);

const actuallyCollapsed = computed(() => {
  if (inAccordion.value) {
    return settingsAccordion.expanded() !== props.name;
  }
  return isCollapsed.value;
});

function toggleCollapse() {
  if (inAccordion.value) {
    settingsAccordion.toggle(props.name);
    emit('toggled', props.name);
    return;
  }
  isCollapsed.value = !isCollapsed.value;
  emit('toggled', !isCollapsed.value);
}

watch(() => props.startCollapsed, (newVal) => {
  if (!inAccordion.value) {
    isCollapsed.value = newVal;
  }
});
</script>

<style scoped>

.settings-group-title {
    display: flex;
    align-items: center;
    justify-content: space-between;
    background: var(--alt-background) !important;
    color: var(--textPrimary) !important;
    padding: var(--space-2);
    margin-top: var(--space-3);
}

.settings-group-title h3 {
    margin: 0;
    flex: 1;
}

.collapse-icon {
    transition: transform 0.3s cubic-bezier(0.4, 0, 0.2, 1);
    color: var(--textSecondary);
}

.collapse-icon.rotated {
    transform: rotate(180deg);
}

.settings-content {
  overflow: hidden;
  margin-top: var(--space-2);
  padding: 0 var(--space-2) var(--space-4);
}

.settings-group-title.unclickable {
    cursor: default;
    user-select: none;
    transition: opacity 0.2s ease;
}
</style>
