<template>
  <div v-if="!compact" class="settings-button item toggle-container" :class="{ disabled }">
    <div class="toggle-name-container">
      <span class="toggle-name">{{ resolvedLabel }}</span>
      <HelpTooltipIcon v-if="description" :text="description" />
      <slot />
    </div>
    <button
      type="button"
      class="button button--outline button--settings-control entity-picker-button"
      :disabled="disabled"
      :aria-label="resolvedAriaLabel"
      @click="openPicker"
    >
      <i class="material-symbols-outlined">{{ icon }}</i>
    </button>
  </div>
  <button
    v-else
    type="button"
    class="button button--outline clickable entity-picker-button entity-picker-button--compact"
    :disabled="disabled"
    :aria-label="resolvedAriaLabel"
    :title="resolvedAriaLabel"
    @click="openPicker"
  >
    <i class="material-symbols-outlined">{{ icon }}</i>
  </button>
</template>

<script setup vapor>
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { mutations } from "@/store/index.ts";
import { eventBus } from "@/store/eventBus.ts";
import HelpTooltipIcon from "@/components/HelpTooltipIcon.vue";

const props = defineProps({
  /** What to pick: "user" or "group". */
  kind: {
    type: String,
    default: "user",
    validator: (v) => v === "user" || v === "group",
  },
  multiple: {
    type: Boolean,
    default: false,
  },
  /** Names to exclude from the pickable list (e.g. already selected). */
  exclude: {
    type: Array,
    default: () => [],
  },
  /** User context mode: prompt shows this username and its memberships on top. */
  username: {
    type: String,
    default: "",
  },
  /** Names pre-checked on open (e.g. the user's existing groups). */
  initialSelected: {
    type: Array,
    default: () => [],
  },
  /** Row/button text; defaults to a translated label based on kind/multiple. */
  label: {
    type: String,
    default: "",
  },
  ariaLabel: {
    type: String,
    default: "",
  },
  /** Optional help tooltip next to the row label. */
  description: {
    type: String,
    default: "",
  },
  /** Icon inside the picker button. */
  icon: {
    type: String,
    default: "open_in_new",
  },
  /** Render only the icon button (for inline form rows). */
  compact: {
    type: Boolean,
    default: false,
  },
  disabled: {
    type: Boolean,
    default: false,
  },
});

const emit = defineEmits({
  selected: (names) => Array.isArray(names),
  cancel: () => true,
});

const { t } = useI18n();

const pendingContextId = ref(null);

const resolvedLabel = computed(() => {
  if (props.label) {
    return props.label;
  }
  if (props.multiple) {
    return props.kind === "group"
      ? t("access.selectGroups")
      : t("access.selectUsers");
  }
  return props.kind === "group"
    ? t("access.selectGroup")
    : t("access.selectUser");
});

const resolvedAriaLabel = computed(() => props.ariaLabel || resolvedLabel.value);

function openPicker() {
  pendingContextId.value = `entity-picker-${Date.now()}-${Math.random().toString(36).slice(2, 11)}`;
  mutations.showPrompt({
    name: "entityPicker",
    props: {
      kind: props.kind,
      multiple: props.multiple,
      exclude: props.exclude,
      username: props.username,
      initialSelected: props.initialSelected,
      selectionContextId: pendingContextId.value,
      title: resolvedLabel.value,
    },
  });
}

function onEntitiesSelected(data) {
  if (!pendingContextId.value || data?.selectionContextId !== pendingContextId.value) {
    return;
  }
  pendingContextId.value = null;
  emit("selected", data.names || []);
}

function onEntityPickerCancelled(data) {
  if (!pendingContextId.value || data?.selectionContextId !== pendingContextId.value) {
    return;
  }
  pendingContextId.value = null;
  emit("cancel");
}

onMounted(() => {
  eventBus.on("entitiesSelected", onEntitiesSelected);
  eventBus.on("entityPickerCancelled", onEntityPickerCancelled);
});

onBeforeUnmount(() => {
  eventBus.off("entitiesSelected", onEntitiesSelected);
  eventBus.off("entityPickerCancelled", onEntityPickerCancelled);
});
</script>

<style scoped>
.settings-button.toggle-container {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: var(--text-base);
  width: 100%;
}

.toggle-name-container {
  flex-wrap: wrap;
  gap: var(--space-1);
}

.entity-picker-button--compact {
  width: auto;
  min-width: 2.2em;
  padding: 0 var(--space-2);
  display: inline-flex;
  align-items: center;
  justify-content: center;
}
</style>
