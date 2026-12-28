<template>
  <div class="card-content">
    <p>{{ t('prompts.newFileTemplateMessage') }}</p>
    <div
      v-for="(item, index) in localItems"
      :key="index"
      :ref="el => dragReorder.itemRefs[index] = el"
      class="new-file-template-row"
      :class="{ 'is-dragging': dragReorder.draggingIndex === index }"
    >
      <i
        class="material-symbols drag-handle"
        aria-hidden="true"
        @pointerdown="dragReorder.onPointerDown(index, $event)"
        @pointermove="dragReorder.onPointerMove($event)"
        @pointerup="dragReorder.onPointerUp($event)"
        @pointercancel="dragReorder.onPointerCancel($event)"
        @lostpointercapture="dragReorder.onPointerCancel($event)"
      >drag_indicator</i>
      <i
        class="file-type-icon"
        :class="typeInfoFor(item).classes"
        aria-hidden="true"
      >{{ typeInfoFor(item).materialSymbol }}</i>
      <div class="form-flex-group form-grow">
        <input
          class="input form-form flat-right"
          type="text"
          v-model.trim="localItems[index]"
          :aria-label="`Template ${index + 1}`"
        />
        <button
          type="button"
          class="button button--outline form-button flat-left"
          :title="t('general.delete')"
          :aria-label="t('general.delete')"
          @click="removeItem(index)"
        >
          <i class="material-symbols-outlined">delete</i>
        </button>
      </div>
    </div>
    <div class="new-file-template-add">
      <i
        class="file-type-icon"
        :class="typeInfoFor(newItem).classes"
        aria-hidden="true"
      >{{ typeInfoFor(newItem).materialSymbol }}</i>
      <div class="form-flex-group form-grow">
        <input
          class="input form-form flat-right"
          type="text"
          v-model.trim="newItem"
          :placeholder="t('prompts.newFileTemplatePlaceholder')"
          @keydown.enter.prevent="addItem"
        />
        <button
          type="button"
          class="button button--outline form-button flat-left"
          :title="t('general.add')"
          :aria-label="t('general.add')"
          @click="addItem"
        >
          <i class="material-symbols-outlined">add</i>
        </button>
      </div>
    </div>
  </div>
  <DialogActions @confirm="save" />
</template>

<script setup vapor>
import { onBeforeUnmount, ref } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { getters, mutations } from "@/store/index.ts";
import { getTypeInfoFromExt } from "@/utils/mimetype.js";
import { createDragReorder } from "@/utils/dragAndDropReorder.js";
import DialogActions from "@/components/DialogActions.vue";

const props = defineProps({
  promptId: {
    type: [String, Number],
    default: null,
  },
  items: {
    type: Array,
    default: () => [],
  },
});

const { t } = useI18n();

const localItems = ref(Array.isArray(props.items) ? [...props.items] : []);
const newItem = ref("");
const dragReorder = ref(createDragReorder({
  getOrder: () => [...localItems.value],
  setOrder: (snapshot) => { localItems.value = snapshot; },
}));

function addItem() {
  const value = newItem.value.trim();
  if (!value) return;
  localItems.value.push(value);
  newItem.value = "";
}

function removeItem(index) {
  localItems.value.splice(index, 1);
}

function typeInfoFor(item) {
  return getTypeInfoFromExt(item);
}

function save() {
  const confirm = getters.currentPrompt()?.confirm;
  const cleaned = localItems.value.map((v) => v.trim()).filter(Boolean);
  if (typeof confirm === "function") {
    confirm(cleaned);
  }
  mutations.closeTopPrompt();
}

onBeforeUnmount(() => {
  dragReorder.value.cancel();
});
</script>

<style scoped>
.new-file-template-row,
.new-file-template-add {
  display: flex;
  align-items: center;
  gap: var(--space-1);
  margin-bottom: var(--space-2);
}

.new-file-template-row {
  border-top: 2px solid transparent;
  border-bottom: 2px solid transparent;
  transition: opacity 0.15s, border-color 0.15s;
}

.new-file-template-row.is-dragging {
  opacity: 0.4;
}

.drag-handle {
  cursor: grab;
  color: var(--textSecondary);
  flex-shrink: 0;
  touch-action: none;
}

.drag-handle:active {
  cursor: grabbing;
}

.new-file-template-row .material-symbols-outlined {
  transition: color 0.15s;
}

.new-file-template-row button:hover .material-symbols-outlined {
  font-variation-settings: 'FILL' 1;
}
</style>
