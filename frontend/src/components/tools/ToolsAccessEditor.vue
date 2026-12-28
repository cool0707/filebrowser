<template>
  <div :class="rootClass">
    <p v-if="description">{{ description }}</p>
    <div class="settings-items tools-access-list">
      <div v-for="entry in displayEntries" :key="entry.toolId" class="tool-access-item">
        <i class="material-symbols tool-access-icon" aria-hidden="true">{{ entry.icon }}</i>
        <ToggleSwitch
          class="item tool-access-toggle"
          :enforceable="isDefaultsMode"
          :model-value="entry.enabled"
          :enforced="entry.enforced"
          :disabled="disabled || entry.toggleDisabled"
          :value-tooltip="entry.toggleTooltip"
          :name="entry.name"
          :description="entry.description || entry.toggleDescription"
          @update:model-value="(value) => onEnabledChange(entry.toolId, value)"
          @update:enforced="(value) => onEnforcedChange(entry.toolId, value)"
        />
      </div>
    </div>
  </div>
  <DialogActions
    v-if="showPromptActions"
    :cancel-disabled="disabled"
    @cancel="emit('cancel')"
    :confirm-disabled="disabled"
    @confirm="emit('save')"
  />
</template>

<script setup vapor>
import { computed } from "vue";
import { useI18n } from "@/i18n/index.ts";
import ToggleSwitch from "@/components/settings/ToggleSwitch.vue";
import { tools } from "@/utils/constants.ts";
import { normalizeUserToolAccess } from "@/utils/toolAccess.js";
import DialogActions from "@/components/DialogActions.vue";

const props = defineProps({
  mode: {
    type: String,
    default: "defaults",
  },
  modelValue: {
    type: Array,
    default: () => [],
  },
  userToolAccess: {
    type: Object,
    default: () => ({}),
  },
  description: {
    type: String,
    default: "",
  },
  disabled: {
    type: Boolean,
    default: false,
  },
  showPromptActions: {
    type: Boolean,
    default: true,
  },
  embedded: {
    type: Boolean,
    default: false,
  },
  promptShell: {
    type: Boolean,
    default: null,
  },
});

const emit = defineEmits({
  "update:modelValue": (items) => typeof items === "object" && items !== null,
  "update:userToolAccess": (access) => typeof access === "object" && access !== null,
  save: () => true,
  cancel: () => true,
});

const { t } = useI18n();

const isDefaultsMode = computed(() => props.mode === "defaults");

const usesPromptShell = computed(() => {
  if (props.promptShell !== null) {
    return props.promptShell;
  }
  return props.embedded;
});

const rootClass = computed(() => {
  const classes = ["tools-access-editor"];
  if (usesPromptShell.value) {
    classes.push("card-content", "prompt-panel");
  }
  return classes;
});

const catalog = computed(() => tools());

const displayEntries = computed(() => {
  if (isDefaultsMode.value) {
    const byId = new Map(
      (Array.isArray(props.modelValue) ? props.modelValue : []).map((item) => [
        item.toolId,
        item,
      ])
    );
    return catalog.value.map((tool) => {
      const item = byId.get(tool.id) || { toolId: tool.id, enabled: true, enforced: false };
      return {
        toolId: tool.id,
        name: tool.name,
        description: tool.description,
        icon: tool.icon,
        enabled: !!item.enabled,
        enforced: !!item.enforced,
        toggleDisabled: false,
        toggleTooltip: "",
        toggleDescription: "",
      };
    });
  }
  return catalog.value.map((tool) => {
    const policyItem = (Array.isArray(props.modelValue) ? props.modelValue : []).find(
      (entry) => entry?.toolId === tool.id
    );
    const enforced = !!policyItem?.enforced;
    const userValue = props.userToolAccess?.[tool.id];
    const enabled = typeof userValue === "boolean" ? userValue : defaultEnabledFor(tool.id);
    return {
      toolId: tool.id,
      name: tool.name,
      description: tool.description,
      icon: tool.icon,
      enabled,
      enforced,
      toggleDisabled: enforced,
      toggleTooltip: enforced ? t("profileSettings.enforcedByAdmin") : "",
      toggleDescription: "",
    };
  });
});

function defaultEnabledFor(toolId) {
  const item = (Array.isArray(props.modelValue) ? props.modelValue : []).find(
    (entry) => entry?.toolId === toolId
  );
  return item ? !!item.enabled : true;
}

function onEnabledChange(toolId, enabled) {
  if (isDefaultsMode.value) {
    emitDefaultsUpdate(toolId, { enabled });
    return;
  }
  emit(
    "update:userToolAccess",
    normalizeUserToolAccess(
      {
        ...(props.userToolAccess || {}),
        [toolId]: enabled,
      },
      props.modelValue
    )
  );
}

function onEnforcedChange(toolId, enforced) {
  if (!isDefaultsMode.value) {
    return;
  }
  emitDefaultsUpdate(toolId, { enforced });
}

function emitDefaultsUpdate(toolId, patch) {
  const current = Array.isArray(props.modelValue) ? [...props.modelValue] : [];
  const index = current.findIndex((item) => item?.toolId === toolId);
  const existing = index >= 0 ? current.at(index) : undefined;
  const base = existing
    ? { ...existing }
    : { toolId, enabled: true, enforced: false };
  const nextItem = { ...base, ...patch, toolId };
  const next = index >= 0
    ? current.map((item, itemIndex) => (itemIndex === index ? nextItem : item))
    : [...current, nextItem];
  emit("update:modelValue", next);
}
</script>

<style scoped>
.tools-access-editor {
  display: flex;
  flex-direction: column;
  gap: var(--space-3);
}

.tools-access-list {
  display: flex;
  flex-direction: column;
  gap: var(--space-3);
}

.tool-access-item {
  display: flex;
  align-items: center;
  gap: var(--space-3);
  padding: var(--space-1);
  padding-left: var(--space-3);
  border-radius: var(--radius-md);
  transition: background-color 0.15s ease;
}

.tools-access-list > .tool-access-item:hover {
  background-color: var(--surfaceSecondary);
}

.tool-access-toggle :deep(.toggle-container--enforceable) {
  padding: 0;
}

.tool-access-item:hover :deep(.toggle-container--enforceable),
.tool-access-item:hover :deep(.toggle-container--enforceable:hover) {
  background-color: transparent;
}

.tool-access-icon {
  flex-shrink: 0;
  color: var(--primaryColor);
}

.tool-access-toggle {
  flex: 1 1 auto;
  min-width: 0;
}
</style>
