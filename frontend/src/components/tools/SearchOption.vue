<template>
  <div class="search-option">
    <span class="search-option__label">{{ label }}</span>
    <div class="search-option__field"><slot /></div>
  </div>
</template>

<script setup vapor lang="ts">
/** A row of the search options: the label, and beside it the fields (below it on phones) */
defineProps<{ label: string }>();
defineSlots<{ default(): unknown }>();
defineOptions({ name: "SearchOption" });
</script>

<style scoped>
.search-option {
  display: grid;
  grid-template-columns: 7rem minmax(0, 1fr);
  align-items: start;
  column-gap: var(--space-4);
}

.search-option__label {
  padding: var(--space-2) 0;
  font-size: var(--text-sm);
}

.search-option__field {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-2);
  min-width: 0;
}

.search-option__field :deep(.expand-dropdown) {
  flex: 1 1 10rem;
  width: auto;
  min-width: 0;
}

@media (width <= 768px) {
  .search-option {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
