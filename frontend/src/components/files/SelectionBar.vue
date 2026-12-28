<template>
  <div class="selection-bar no-select" role="toolbar" :aria-label="countLabel" :inert="getters.currentPromptName() !== ''">
    <button type="button" class="bar-button" :aria-label="t('general.cancel')" @click="mutations.resetSelected()">
      <i class="material-symbols">close</i>
    </button>
    <span class="selection-count" aria-live="polite">{{ countLabel }}</span>
    <button
      v-for="action in barActions"
      :key="action.id"
      type="button"
      class="bar-button"
      :data-action="action.id"
      :aria-label="action.label"
      :title="action.label"
      @click.stop="action.run()"
    >
      <i class="material-symbols">{{ action.icon }}</i>
    </button>
    <button
      v-if="actions.length > barActions.length"
      type="button"
      class="bar-button"
      data-action="more"
      :aria-label="t('general.actions')"
      @click.stop="openMenu"
    >
      <i class="material-symbols">more_vert</i>
    </button>
  </div>
</template>

<script lang="ts">
export interface MenuAction {
  id: string;
  icon: string;
  label: string;
  run: () => void | Promise<void>;
}
</script>

<script setup vapor lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { getters, mutations, state } from "@/store/index.ts";

/** Tells the menu which actions are already here */
const barIds = defineModel<string[]>("barIds", { required: true });
const props = defineProps<{ actions: MenuAction[] }>();

defineOptions({ name: "SelectionBar" });

// The ones that get a button first when there is not enough room for all
const PRIORITY = ["move", "delete", "download", "select-all", "copy", "share", "rename", "archive"];
const BUTTON_PX = 48;
const COUNT_PX = 116;

const { t } = useI18n();
const width = ref(window.innerWidth);

const countLabel = computed(() => t("general.selectedCount", { count: state.selected.length }));

const barActions = computed(() => {
  // Room left after the count, the close button and the menu button
  const slots = Math.max(1, Math.floor((width.value - COUNT_PX) / BUTTON_PX) - 2);
  return PRIORITY.flatMap((id) => props.actions.find((action) => action.id === id) ?? []).slice(0, slots);
});

watch(barActions, (list) => {
  barIds.value = list.map((action) => action.id);
}, { immediate: true });

function openMenu() {
  mutations.showPrompt({ name: "ContextMenu", props: { showCentered: true } });
}

function onResize() {
  width.value = window.innerWidth;
}

onMounted(() => window.addEventListener("resize", onResize));
onBeforeUnmount(() => window.removeEventListener("resize", onResize));
</script>

<style scoped>
.selection-bar {
  position: fixed;
  inset: 0 0 auto;
  z-index: 3;
  box-sizing: border-box;
  display: flex;
  align-items: center;
  height: var(--header-height);
  padding: var(--safe-area-top) var(--safe-area-right) 0 var(--safe-area-left);
  background: color-mix(in srgb, var(--primaryColor) 18%, var(--background));
  color: var(--textPrimary);
}

.selection-count {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  font-weight: var(--weight-bold);
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: var(--text-lg);
}

.bar-button {
  display: flex;
  flex: 0 0 48px;
  align-items: center;
  justify-content: center;
  height: 48px;
  padding: 0;
  border: none;
  border-radius: 50%;
  background: none;
  color: inherit;
  cursor: pointer;
}

.bar-button:active {
  background: var(--hoverOverlay);
}

.bar-button i {
  font-size: var(--symbol-lg);
}
</style>
