<template>
  <div class="yaml-editor-panel" :class="{ 'yaml-editor-panel--fill': fill }">
    <div class="yaml-editor-host">
      <Editor
        ref="editor"
        :viewer-mode="true"
        :content="modelValue"
        editor-mode="yaml"
        :read-only="false"
      />
    </div>
    <p v-if="error" class="yaml-error">{{ error }}</p>
    <div v-if="!fill" class="yaml-actions">
      <button type="button" class="button button--flat button--grey" @click="emit('cancel')">
        {{ t("general.cancel") }}
      </button>
      <button type="button" class="button button--flat button--blue" @click="apply">
        {{ t("general.save") }}
      </button>
    </div>
  </div>
</template>

<script setup vapor>
import { ref, useTemplateRef } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { createAsyncComponent } from "@/utils/asyncComponent.js";

const props = defineProps({
  promptId: {
    type: [String, Number],
    default: null,
  },
  modelValue: {
    type: String,
    required: true,
  },
  fill: {
    type: Boolean,
    default: false,
  },
});

const emit = defineEmits({
  "update:modelValue": (text) => typeof text === "string",
  apply: (text) => typeof text === "string",
  cancel: () => true,
});

const Editor = createAsyncComponent(() => import('@/views/files/Editor.vue'));

const { t } = useI18n();
const editorRef = useTemplateRef("editor");

const error = ref("");

function getValue() {
  return editorRef.value?.getValue() ?? props.modelValue ?? "";
}

function apply() {
  error.value = "";
  const text = getValue();
  emit("update:modelValue", text);
  emit("apply", text);
}

defineExpose({ apply, getValue });
</script>

<style scoped>
.yaml-editor-panel--fill {
  display: flex;
  flex-direction: column;
  flex: 1 1 auto;
  overflow: hidden;
}

.yaml-editor-host {
  position: relative;
  width: 100%;
  height: 20rem;
  border: 1px solid var(--divider);
  border-radius: var(--radius-md);
  overflow: hidden;
}

.yaml-editor-panel--fill .yaml-editor-host {
  flex: 1 1 auto;
  min-height: 0;
}

.yaml-error {
  color: var(--dangerText);
  margin: var(--space-2) 0 0;
}

.yaml-actions {
  display: flex;
  justify-content: flex-end;
  gap: var(--space-2);
  margin-top: var(--space-3);
}
</style>
