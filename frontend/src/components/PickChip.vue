<template>
  <div class="pick-chip" :class="{ 'pick-chip--set': isSet }">
    <PickMenu :label="`${title}: ${label}`" :title="title" :groups="groups" @pick="$emit('pick', $event)">
      <span>{{ label }}</span>
      <i class="material-symbols" aria-hidden="true">arrow_drop_down</i>
    </PickMenu>
  </div>
</template>

<script setup vapor lang="ts">
import PickMenu, { type PickItem } from "@/components/PickMenu.vue";

defineProps<{
  title: string;
  label: string;
  groups: PickItem[][];
  /** Whether it filters anything */
  isSet?: boolean;
}>();
defineEmits<{ pick: [id: string] }>();

/** A filter as a pill: it shows its value and opens a menu with the others */
defineOptions({ name: "PickChip" });
</script>

<style scoped>
.pick-chip {
  flex-shrink: 0;
  max-width: 16rem;
}

.pick-chip :deep(.pick-trigger) {
  max-width: 100%;
  height: var(--control-height);
  padding: 0 var(--space-2) 0 var(--space-4);
  border: var(--borderWidth) solid var(--inputBorder);
  border-radius: var(--radius-control);
  font-size: var(--text-sm);
}

.pick-chip--set :deep(.pick-trigger) {
  border-color: transparent;
  background: var(--selectedBackground);
}

.pick-chip span {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.pick-chip i {
  font-size: var(--symbol-md);
}

@media (hover: hover) {
  .pick-chip:not(.pick-chip--set) :deep(.pick-trigger:hover) {
    background: var(--hoverOverlay);
  }
}
</style>
