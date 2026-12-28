<template>
  <div class="card-content">
    <div v-if="username" class="entity-picker-user">
      <i class="material-symbols-outlined">person</i>
      <span class="entity-picker-username">{{ username }}</span>
    </div>
    <EntityPickerList
      ref="entityList"
      :kind="kind"
      :multiple="multiple"
      :exclude="exclude"
      v-model="picked"
      @enter="confirmSelection"
    />
  </div>

  <DialogActions no-cancel :confirm-disabled="picked.length === 0 && !username" @confirm="confirmSelection">
    <button
      v-if="kind === 'group'"
      type="button"
      class="button button--outline entity-picker-create"
      :aria-label="t('access.newGroup')"
      :title="t('access.newGroup')"
      @click="startCreate"
    >
      <i class="material-symbols">add</i>
    </button>
  </DialogActions>
</template>

<script setup vapor>
import { onBeforeUnmount, ref, useTemplateRef } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { mutations } from "@/store/index.ts";
import { eventBus } from "@/store/eventBus.ts";
import EntityPickerList from "./EntityPickerList.vue";
import DialogActions from "@/components/DialogActions.vue";

const props = defineProps({
  promptId: {
    type: [String, Number],
    default: null,
  },
  /** What to list and pick. */
  kind: {
    type: String,
    default: "user",
    validator: (v) => v === "user" || v === "group",
  },
  /** Already selected names; shown pre-checked and excluded from the list. */
  exclude: {
    type: Array,
    default: () => [],
  },
  multiple: {
    type: Boolean,
    default: false,
  },
  /** User context mode: shows the username and its current memberships on top. */
  username: {
    type: String,
    default: "",
  },
  /** Names pre-checked on open (e.g. the user's existing groups). */
  initialSelected: {
    type: Array,
    default: () => [],
  },
  /** When set, included on entitiesSelected so listeners can tell this pick apart from others. */
  selectionContextId: {
    type: String,
    default: null,
  },
});

const { t } = useI18n();
const entityListRef = useTemplateRef("entityList");

const picked = ref([...props.initialSelected]);
const selectionFinished = ref(false);

function startCreate() {
  entityListRef.value?.startCreate();
}

function confirmSelection() {
  if (picked.value.length === 0 && !props.username) {
    return;
  }
  selectionFinished.value = true;
  const payload = { names: [...picked.value], kind: props.kind };
  if (props.selectionContextId) {
    payload.selectionContextId = props.selectionContextId;
  }
  eventBus.emit("entitiesSelected", payload);
  mutations.closeTopPrompt(props.promptId ?? undefined);
}

onBeforeUnmount(() => {
  if (props.selectionContextId && !selectionFinished.value) {
    eventBus.emit("entityPickerCancelled", {
      selectionContextId: props.selectionContextId,
    });
  }
});
</script>

<style scoped>
.entity-picker-create {
  margin-right: auto;
}

.entity-picker-user {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  margin-bottom: var(--space-2);
  font-weight: var(--weight-normal);
}

.entity-picker-username {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>
